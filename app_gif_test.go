package main

import (
	"context"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalGIFPreview(t *testing.T) {
	for _, tool := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("FFmpeg not installed")
		}
	}
	path := filepath.Join(t.TempDir(), "alpha.gif")
	frame := image.NewPaletted(image.Rect(0, 0, 8, 8), color.Palette{color.NRGBA{}, color.White})
	frame.SetColorIndex(3, 3, 1)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := gif.Encode(f, frame, nil); err != nil {
		f.Close()
		t.Fatal(err)
	}
	f.Close()
	expected, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	app := NewApp()
	app.ctx = context.Background()
	app.previewOrigin = "http://127.0.0.1:32123"
	source, err := app.importGIF(path)
	if err != nil {
		t.Fatal(err)
	}
	defer app.ClearGIF()
	if source.Width != 8 || source.Height != 8 || len(source.FrameEnds) != 1 || !strings.HasPrefix(source.URL, app.previewOrigin+"/gif-preview/") {
		t.Fatalf("invalid source: %+v", source)
	}
	get := func(url string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		app.serveGIFPreview(response, httptest.NewRequest(http.MethodGet, url, nil))
		return response
	}
	response := get(source.URL + "1")
	if response.Code != 200 || response.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("preview returned %d", response.Code)
	}
	decoded, err := png.Decode(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, a := decoded.At(0, 0).RGBA(); a != 0 {
		t.Fatal("GIF preview is not transparent")
	}
	for _, url := range []string{source.URL + "2", source.URL + "source.gif", app.previewOrigin + "/gif-preview/wrong-token/1"} {
		if res := get(url); res.Code != 404 {
			t.Fatalf("unexpected preview response %d", res.Code)
		}
	}
	app.ClearGIF()
	if get(source.URL+"1").Code != 404 {
		t.Fatal("cleared GIF still served")
	}
	actual, err := os.ReadFile(path)
	if err != nil || string(expected) != string(actual) {
		t.Fatal("source file was changed")
	}
}
