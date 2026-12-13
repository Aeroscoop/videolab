package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/Aeroscoop/videolab/internal/project"
)

type savedSourceLink struct {
	Kind     string
	Path     string
	Resolved string
	Name     string
	Size     int64
}

func (a *App) sourceLinkFile() (string, error) {
	if a.linkFile != "" {
		return a.linkFile, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "VideoLab", "source-links.json"), nil
}

func readSourceLinks(path string) (map[string]savedSourceLink, error) {
	links := make(map[string]savedSourceLink)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return links, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &links); err != nil {
		return nil, err
	}
	if links == nil {
		links = make(map[string]savedSourceLink)
	}
	return links, nil
}

// Only files selected in the native file chooser receive a reusable local ID.
func (a *App) rememberSourceLink(kind, path, name string, size int64) (string, error) {
	a.linkMu.Lock()
	defer a.linkMu.Unlock()
	path, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	// Keep the chosen filename, but do not follow a link to a new target later.
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	config, err := a.sourceLinkFile()
	if err != nil {
		return "", err
	}
	links, err := readSourceLinks(config)
	if err != nil {
		return "", err
	}
	entry := savedSourceLink{Kind: kind, Path: path, Resolved: resolved, Name: name, Size: size}
	for id, existing := range links {
		if existing == entry {
			return id, nil
		}
	}
	id := rand.Text()
	links[id] = entry
	data, err := json.Marshal(links)
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(config)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, ".source-links-")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	_, writeErr := tmp.Write(data)
	closeErr := tmp.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return "", err
	}
	if err := os.Rename(tmp.Name(), config); err != nil {
		return "", err
	}
	return id, nil
}

func (a *App) resolveSourceLink(kind string, media project.Media) (string, error) {
	if media.LinkID == "" {
		return "", nil
	}
	a.linkMu.Lock()
	defer a.linkMu.Unlock()
	config, err := a.sourceLinkFile()
	if err != nil {
		return "", err
	}
	links, err := readSourceLinks(config)
	if err != nil {
		return "", err
	}
	entry, ok := links[media.LinkID]
	if !ok || entry.Kind != kind || entry.Name != media.Name || entry.Size != media.Size || !filepath.IsAbs(entry.Path) {
		return "", nil
	}
	resolved, err := filepath.EvalSymlinks(entry.Path)
	if err != nil || resolved != entry.Resolved {
		return "", nil
	}
	info, err := os.Stat(entry.Path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != media.Size || info.Name() != media.Name {
		return "", nil
	}
	return entry.Path, nil
}

func (a *App) RelinkVideo(media project.Media) (*VideoSource, error) {
	path, err := a.resolveSourceLink("video", media)
	if path == "" || err != nil {
		return nil, err
	}
	result, err := a.importVideo(path)
	if result != nil {
		result.LinkID = media.LinkID
	}
	return result, err
}

func (a *App) RelinkGIF(media project.Media) (*GIFSource, error) {
	path, err := a.resolveSourceLink("gif", media)
	if path == "" || err != nil {
		return nil, err
	}
	result, err := a.importGIF(path)
	if result != nil {
		result.LinkID = media.LinkID
	}
	return result, err
}
