package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/Aeroscoop/videolab/internal/export"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type PNGSource struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type PNGFrameSettings struct {
	URL      string `json:"url"`
	Duration int    `json:"duration"`
	Fade     bool   `json:"fade"`
}

type PNGExportResult struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

func (a *App) OpenPNGs() ([]PNGSource, error) {
	paths, err := runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{Title: "PNG-beelden toevoegen", Filters: []runtime.FileFilter{{DisplayName: "PNG", Pattern: "*.png;*.PNG"}}})
	if err != nil || len(paths) == 0 {
		return nil, err
	}
	return a.ImportPNGs(paths)
}
func (a *App) ImportPNGs(paths []string) ([]PNGSource, error) {
	if a.previewError != nil {
		return nil, a.previewError
	}
	if len(paths) == 0 || len(paths) > export.PNGSequenceMax {
		return nil, errors.New("kies maximaal 32 PNG-beelden")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.pngPaths)+len(paths) > export.PNGSequenceMax {
		return nil, errors.New("maximaal 32 PNG-beelden")
	}
	sources := make([]PNGSource, 0, len(paths))
	for _, path := range paths {
		if !strings.EqualFold(filepath.Ext(path), ".png") {
			return nil, errors.New("kies alleen PNG-bestanden")
		}
		cfg, err := export.PNGInfo(path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
		}
		sources = append(sources, PNGSource{filepath.Base(path), a.previewOrigin + "/png-preview/" + rand.Text(), cfg.Width, cfg.Height})
	}
	if a.pngPaths == nil {
		a.pngPaths = make(map[string]string)
	}
	for i, s := range sources {
		a.pngPaths[s.URL] = paths[i]
	}
	return sources, nil
}
func (a *App) RemovePNG(url string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.pngPaths, url)
}
func (a *App) ClearPNGs() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.pngPaths = nil
}
func (a *App) servePNGPreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	a.mu.RLock()
	path := a.pngPaths[a.previewOrigin+r.URL.Path]
	a.mu.RUnlock()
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
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
}
func (a *App) ExportPNGAnimation(settings []PNGFrameSettings, limit int, loop bool) (*PNGExportResult, error) {
	if len(settings) == 0 || len(settings) > export.PNGSequenceMax {
		return nil, errors.New("kies 1–32 PNG-beelden")
	}
	a.mu.RLock()
	frames := make([]export.PNGSequenceFrame, len(settings))
	for i, s := range settings {
		path := a.pngPaths[s.URL]
		if path == "" {
			a.mu.RUnlock()
			return nil, errors.New("PNG-bron niet gekoppeld")
		}
		frames[i] = export.PNGSequenceFrame{Path: path, Duration: s.Duration, Fade: s.Fade}
	}
	a.mu.RUnlock()
	if !strings.EqualFold(filepath.Ext(frames[0].Path), ".png") {
		return nil, errors.New("ongeldige PNG-bron")
	}
	output, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{Title: "PNG-animatie exporteren", DefaultFilename: "animatie.gif", CanCreateDirectories: true, Filters: []runtime.FileFilter{{DisplayName: "GIF", Pattern: "*.gif;*.GIF"}}})
	if err != nil || output == "" {
		return nil, err
	}
	if err = export.ExportPNGSequence(a.ctx, frames, limit, loop, output); err != nil {
		return nil, err
	}
	info, err := os.Stat(output)
	if err != nil {
		return nil, err
	}
	return &PNGExportResult{Name: info.Name(), Size: info.Size()}, nil
}
