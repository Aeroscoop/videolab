package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Aeroscoop/videolab/internal/export"
	"github.com/Aeroscoop/videolab/internal/project"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx                         context.Context
	mu                          sync.RWMutex
	sourcePath                  string
	sourceName                  string
	sourceTempDir               string
	sourceURL                   string
	previewOrigin               string
	previewServer               *http.Server
	previewError                error
	gifDir, gifURL, gifOriginal string
	gifFrames                   int
	pngPaths                    map[string]string
	linkMu                      sync.Mutex
	linkFile                    string // optional override for isolated tests
}

type VideoSource struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	Type   string `json:"type"`
	URL    string `json:"url"`
	LinkID string `json:"linkId,omitempty"`
}

type GIFSource struct {
	VideoSource
	export.GIFInfo
}

type ExportSettings struct {
	GIFURL    string          `json:"gifURL"`
	SourceURL string          `json:"sourceURL"`
	Project   project.Project `json:"project"`
}

func NewApp() *App { return &App{} }
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	// WebKit's custom asset scheme does not handle media seeking. Serve only
	// the current file at an unguessable URL on the local loopback interface.
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		a.previewError = err
		return
	}
	a.previewOrigin = "http://" + listener.Addr().String()
	capture, err := fs.Sub(assets, "frontend/capture")
	if err != nil {
		listener.Close()
		a.previewError = err
		return
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/preview/", a.servePreview)
	mux.HandleFunc("/gif-preview/", a.serveGIFPreview)
	mux.HandleFunc("/png-preview/", a.servePNGPreview)
	captureFiles := http.StripPrefix("/capture/", http.FileServerFS(capture))
	mux.HandleFunc("/capture/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; media-src 'self' blob:; frame-ancestors 'none'")
		w.Header().Set("Permissions-Policy", "display-capture=(self)")
		captureFiles.ServeHTTP(w, r)
	})
	a.previewServer = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	go a.previewServer.Serve(listener)
}

func (a *App) shutdown(context.Context) {
	a.ClearVideo()
	a.ClearGIF()
	if a.previewServer != nil {
		a.previewServer.Close()
	}
}
func (a *App) Version() string { return "phase-5-dev" }

func (a *App) OpenCapturePage() error {
	if a.previewError != nil {
		return fmt.Errorf("opnamepagina starten: %w", a.previewError)
	}
	runtime.BrowserOpenURL(a.ctx, a.previewOrigin+"/capture/")
	return nil
}

func (a *App) OpenVideo() (*VideoSource, error) {
	if a.previewError != nil {
		return nil, fmt.Errorf("preview starten: %w", a.previewError)
	}
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Video importeren",
		Filters: []runtime.FileFilter{
			{DisplayName: "Videobestanden", Pattern: "*.mp4;*.mov;*.m4v;*.webm;*.mkv;*.avi;*.MP4;*.MOV;*.M4V;*.WEBM;*.MKV;*.AVI"},
			{DisplayName: "Alle bestanden", Pattern: "*"},
		},
	})
	if err != nil || path == "" {
		return nil, err
	}
	result, err := a.importVideo(path)
	if result != nil {
		result.LinkID, _ = a.rememberSourceLink("video", path, result.Name, result.Size)
	}
	return result, err
}

func (a *App) importVideo(path string) (*VideoSource, error) {
	if a.previewError != nil {
		return nil, fmt.Errorf("preview starten: %w", a.previewError)
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("video openen: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("kies een videobestand")
	}
	source, scratch, err := a.prepareVideo(path)
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.sourceTempDir != "" {
		os.RemoveAll(a.sourceTempDir)
	}
	a.sourcePath, a.sourceName, a.sourceTempDir = source, info.Name(), scratch
	a.sourceURL = a.previewOrigin + "/preview/" + rand.Text()
	return &VideoSource{
		Name: info.Name(),
		Size: info.Size(),
		Type: mime.TypeByExtension(strings.ToLower(filepath.Ext(path))),
		URL:  a.sourceURL,
	}, nil
}

// Normalize browser recordings for the Linux WebKit media backend. The
// browser file stays intact and both preview and export use the same copy.
func (a *App) prepareVideo(path string) (source, scratch string, err error) {
	if !strings.EqualFold(filepath.Ext(path), ".webm") {
		return path, "", nil
	}
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		return "", "", errors.New("installeer FFmpeg om deze WebM-opname te importeren")
	}
	dir, err := os.MkdirTemp("", "videolab-webm-")
	if err != nil {
		return "", "", err
	}
	source = filepath.Join(dir, "recording.mp4")
	cmd := exec.CommandContext(a.ctx, ffmpeg, "-v", "error", "-protocol_whitelist", "file,pipe",
		"-i", path, "-map", "0:v:0", "-map", "0:a:0?",
		"-vf", "fps=30,pad=ceil(iw/2)*2:ceil(ih/2)*2", "-c:v", "libx264", "-preset", "veryfast",
		"-crf", "18", "-pix_fmt", "yuv420p", "-c:a", "aac", "-shortest", "-movflags", "+faststart", source)
	if output, err := cmd.CombinedOutput(); err != nil {
		os.RemoveAll(dir)
		return "", "", fmt.Errorf("WebM voorbereiden voor de preview: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return source, dir, nil
}

func (a *App) ClearVideo() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.sourceTempDir != "" {
		os.RemoveAll(a.sourceTempDir)
	}
	a.sourcePath, a.sourceName, a.sourceURL, a.sourceTempDir = "", "", "", ""
}

func (a *App) sourceFor(url string) (path, name string) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if url == a.sourceURL {
		return a.sourcePath, a.sourceName
	}
	return "", ""
}

func (a *App) servePreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	path, _ := a.sourceFor(a.previewOrigin + r.URL.Path)
	if path == "" {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
}

func (a *App) OpenGIF() (*GIFSource, error) {
	if a.previewError != nil {
		return nil, fmt.Errorf("preview starten: %w", a.previewError)
	}
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: "GIF importeren", Filters: []runtime.FileFilter{{DisplayName: "GIF-bestanden", Pattern: "*.gif;*.GIF"}}})
	if err != nil || path == "" {
		return nil, err
	}
	result, err := a.importGIF(path)
	if result != nil {
		result.LinkID, _ = a.rememberSourceLink("gif", path, result.Name, result.Size)
	}
	return result, err
}

func (a *App) importGIF(path string) (*GIFSource, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > export.GIFMaxBytes {
		return nil, errors.New("kies een GIF-bestand van maximaal 20 MB")
	}
	original, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer original.Close()
	dir, err := os.MkdirTemp("", "videolab-gif-")
	if err != nil {
		return nil, err
	}
	success := false
	defer func() {
		if !success {
			os.RemoveAll(dir)
		}
	}()
	copyFile, err := os.Create(filepath.Join(dir, "source.gif"))
	if err != nil {
		return nil, err
	}
	size, err := io.Copy(copyFile, io.LimitReader(original, export.GIFMaxBytes+1))
	closeErr := copyFile.Close()
	if err != nil {
		return nil, err
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if size > export.GIFMaxBytes {
		return nil, errors.New("GIF is groter dan 20 MB")
	}
	prepared, err := export.PrepareGIFPreview(a.ctx, filepath.Join(dir, "source.gif"), dir)
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.gifDir != "" {
		os.RemoveAll(a.gifDir)
	}
	a.gifDir, a.gifURL, a.gifFrames, a.gifOriginal = dir, a.previewOrigin+"/gif-preview/"+rand.Text()+"/", len(prepared.FrameEnds), path
	success = true
	return &GIFSource{VideoSource: VideoSource{Name: info.Name(), Size: size, Type: "image/gif", URL: a.gifURL}, GIFInfo: prepared}, nil
}

func (a *App) ClearGIF() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.gifDir != "" {
		os.RemoveAll(a.gifDir)
	}
	a.gifDir, a.gifURL, a.gifFrames, a.gifOriginal = "", "", 0, ""
}

func (a *App) serveGIFPreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	url := a.previewOrigin + r.URL.Path
	a.mu.RLock()
	frameText, ok := strings.CutPrefix(url, a.gifURL)
	n, err := strconv.Atoi(frameText)
	if !ok || err != nil || n < 1 || n > a.gifFrames || a.gifURL == "" {
		a.mu.RUnlock()
		http.NotFound(w, r)
		return
	}
	file, err := os.Open(filepath.Join(a.gifDir, fmt.Sprintf("frame-%03d.png", n)))
	a.mu.RUnlock()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "private, max-age=3600")
	http.ServeContent(w, r, info.Name(), info.ModTime(), file)
}

func (a *App) ExportMP4(settings ExportSettings) (string, error) {
	return a.exportComposition(settings, false, false)
}

func (a *App) ExportGIF(settings ExportSettings, loop bool) (string, error) {
	return a.exportComposition(settings, true, loop)
}

func (a *App) exportComposition(settings ExportSettings, asGIF, loop bool) (string, error) {
	options, err := settings.Project.ExportOptions()
	if err != nil {
		return "", err
	}
	var source, name string
	// A restored project with an unlinked video is not a GIF-only project.
	if settings.SourceURL != "" || settings.Project.Media != nil || options.GIF == nil {
		source, name = a.sourceFor(settings.SourceURL)
		if source == "" {
			return "", errors.New("importeer of koppel eerst een video")
		}
	}
	if options.GIF != nil {
		// Keep the prepared input alive until ffmpeg is finished.
		a.mu.RLock()
		defer a.mu.RUnlock()
		if settings.GIFURL == "" || settings.GIFURL != a.gifURL {
			return "", errors.New("koppel het GIF-bestand opnieuw")
		}
		options.GIFInput = filepath.Join(a.gifDir, "source.gif")
		if source == "" {
			name = filepath.Base(a.gifOriginal)
		}
	}
	for _, tool := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(tool); err != nil {
			return "", fmt.Errorf("%s ontbreekt. Installeer FFmpeg om te exporteren", tool)
		}
	}
	ext, title, displayName := ".mp4", "MP4 exporteren", "MP4-video"
	if asGIF {
		ext, title, displayName = ".gif", "GIF exporteren", "GIF-animatie"
	}
	output, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:                title,
		DefaultFilename:      strings.TrimSuffix(name, filepath.Ext(name)) + "-export" + ext,
		CanCreateDirectories: true,
		Filters:              []runtime.FileFilter{{DisplayName: displayName, Pattern: "*" + ext + ";*" + strings.ToUpper(ext)}},
	})
	if err != nil || output == "" {
		return "", err
	}
	if !strings.EqualFold(filepath.Ext(output), ext) {
		return "", fmt.Errorf("gebruik een bestandsnaam die eindigt op %s", ext)
	}
	if options.GIF != nil {
		if info, err := os.Stat(a.gifOriginal); err == nil {
			if out, err := os.Stat(output); err == nil && os.SameFile(info, out) {
				return "", errors.New("uitvoer mag niet gelijk zijn aan de oorspronkelijke GIF")
			}
		}
	}
	options.Input, options.Output = source, output
	if asGIF {
		_, err = export.ExportGIF(a.ctx, options, loop)
	} else {
		_, err = export.Export(a.ctx, options)
	}
	if err != nil {
		return "", err
	}
	return filepath.Base(output), nil
}
