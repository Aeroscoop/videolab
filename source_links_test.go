package main

import (
	"context"
	"image"
	"image/color"
	"image/gif"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/Aeroscoop/videolab/internal/project"
)

func TestVideoLinkSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "film.mp4")
	if err := os.WriteFile(path, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	first := &App{linkFile: filepath.Join(dir, "settings", "links.json"), ctx: context.Background()}
	imported, err := first.importVideo(path)
	if err != nil {
		t.Fatal(err)
	}
	id, err := first.rememberSourceLink("video", path, imported.Name, imported.Size)
	if err != nil || id == "" {
		t.Fatalf("remember: %s %v", id, err)
	}
	first.ClearVideo()
	next := &App{linkFile: first.linkFile, ctx: context.Background()}
	media := project.Media{Name: imported.Name, Size: imported.Size, LinkID: id}
	reopened, err := next.RelinkVideo(media)
	if err != nil || reopened == nil || reopened.Name != media.Name || reopened.LinkID != id || reopened.URL == imported.URL {
		t.Fatalf("reopened: %+v %v", reopened, err)
	}
	// Project files cannot choose arbitrary paths or reclassify another source.
	bogus := media
	bogus.LinkID = path
	if source, err := next.RelinkVideo(bogus); source != nil || err != nil {
		t.Fatalf("path from project was accepted: %+v %v", source, err)
	}
	if source, err := next.RelinkGIF(media); source != nil || err != nil {
		t.Fatalf("wrong source type was accepted: %+v %v", source, err)
	}
	if err := os.Rename(path, filepath.Join(dir, "moved.mp4")); err != nil {
		t.Fatal(err)
	}
	if source, err := next.RelinkVideo(media); source != nil || err != nil {
		t.Fatalf("moved file should require relinking: %+v %v", source, err)
	}
}

func TestGIFLinkSurvivesRestart(t *testing.T) {
	for _, tool := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("FFmpeg not installed")
		}
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "animation.gif")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	frame := image.NewPaletted(image.Rect(0, 0, 8, 8), color.Palette{color.Black, color.White})
	if err := gif.Encode(f, frame, nil); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	a := &App{linkFile: filepath.Join(dir, "links.json"), ctx: context.Background()}
	imported, err := a.importGIF(path)
	if err != nil {
		t.Fatal(err)
	}
	id, err := a.rememberSourceLink("gif", path, imported.Name, imported.Size)
	if err != nil {
		t.Fatal(err)
	}
	a.ClearGIF()
	next := &App{linkFile: a.linkFile, ctx: context.Background()}
	defer next.ClearGIF()
	s, err := next.RelinkGIF(project.Media{Name: imported.Name, Size: imported.Size, LinkID: id})
	if err != nil || s == nil || s.LinkID != id || len(s.FrameEnds) != 1 || s.URL == imported.URL {
		t.Fatalf("reopened GIF: %+v %v", s, err)
	}
}
