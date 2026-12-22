package export

import (
	"context"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPNGSequence(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg ontbreekt")
	}
	dir := t.TempDir()
	var frames []PNGSequenceFrame
	for i, c := range []color.RGBA{{255, 0, 0, 255}, {0, 0, 255, 255}, {0, 255, 0, 255}} {
		img := image.NewRGBA(image.Rect(0, 0, 64, 32))
		draw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
		path := filepath.Join(dir, string(rune('a'+i))+".png")
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err = png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		f.Close()
		duration := 50
		if i == 2 {
			duration = 150
		}
		frames = append(frames, PNGSequenceFrame{Path: path, Duration: duration, Fade: i == 1})
	}
	// Reorder red/blue, then crossfade red -> green.
	frames[0], frames[1] = frames[1], frames[0]
	frames[0].Fade = false
	frames[1].Fade = true
	for _, loop := range []bool{false, true} {
		output := filepath.Join(dir, "output.gif")
		if err := ExportPNGSequence(context.Background(), frames, 1080, loop, output); err != nil {
			t.Fatal(err)
		}
		file, err := os.Open(output)
		if err != nil {
			t.Fatal(err)
		}
		result, err := gif.DecodeAll(file)
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
		if want := []int{50, 50, 5, 5, 5, 5, 5, 5, 150}; !reflect.DeepEqual(result.Delay, want) {
			t.Fatalf("durations %v, want %v", result.Delay, want)
		}
		expectedLoop := -1
		if loop {
			expectedLoop = 0
		}
		if result.LoopCount != expectedLoop {
			t.Fatalf("loop %d, want %d", result.LoopCount, expectedLoop)
		}
		canvas := image.NewRGBA(image.Rect(0, 0, 64, 32))
		for i, frame := range result.Image {
			draw.Draw(canvas, frame.Bounds(), frame, frame.Bounds().Min, draw.Over)
			r, g, b, _ := canvas.At(32, 16).RGBA()
			switch i {
			case 0:
				if b < 60000 || r > 5000 {
					t.Fatal("first should be blue")
				}
			case 1:
				if r < 60000 || b > 5000 {
					t.Fatal("second should be red")
				}
			case 4:
				if r < 10000 || g < 10000 || b > 5000 {
					t.Fatal("intermediate fade should mix red/green")
				}
			case 8:
				if g < 60000 || r > 5000 {
					t.Fatal("last should be green")
				}
			}
		}
	}
	if err := ExportPNGSequence(context.Background(), frames, 1080, true, frames[0].Path); err == nil {
		t.Fatal("accepted source as destination")
	}
}

func TestPNGCanvas(t *testing.T) {
	for _, c := range []struct{ w, h, limit, outW, outH int }{{1920, 1080, 1080, 1080, 608}, {1080, 1350, 1080, 864, 1080}, {64, 32, 1440, 64, 32}} {
		w, h := PNGCanvas(c.w, c.h, c.limit)
		if w != c.outW || h != c.outH {
			t.Fatalf("size %dx%d", w, h)
		}
	}
}

func TestPNGSequenceFitAndSingle(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "transparent.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	img.SetNRGBA(1, 0, color.NRGBA{255, 0, 0, 255})
	if err = png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	f.Close()
	fitted, err := fitPNG(path, 4, 4)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []image.Point{{0, 0}, {0, 1}, {0, 3}} {
		if fitted.RGBAAt(p.X, p.Y) != (color.RGBA{255, 255, 255, 255}) {
			t.Fatalf("expected white at %v", p)
		}
	}
	if fitted.RGBAAt(3, 1) != (color.RGBA{255, 0, 0, 255}) {
		t.Fatal("expected red")
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg ontbreekt")
	}
	output := filepath.Join(dir, "single.gif")
	if err := ExportPNGSequence(context.Background(), []PNGSequenceFrame{{Path: path, Duration: 150}}, 1080, true, output); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(output)
	if err != nil {
		t.Fatal(err)
	}
	result, err := gif.DecodeAll(file)
	file.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(result.Delay, []int{150}) || result.LoopCount != 0 {
		t.Fatalf("single frame: %v loop %d", result.Delay, result.LoopCount)
	}
}
