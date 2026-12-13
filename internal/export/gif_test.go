package export

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func sampleGIF(t *testing.T, path string) {
	t.Helper()
	palette := color.Palette{color.NRGBA{}, color.NRGBA{R: 245, G: 25, B: 20, A: 255}, color.NRGBA{R: 20, G: 225, B: 30, A: 255}}
	frames := make([]*image.Paletted, 2)
	for i := range frames {
		frames[i] = image.NewPaletted(image.Rect(0, 0, 20, 20), palette)
		for y := 6; y < 14; y++ {
			for x := 6; x < 14; x++ {
				frames[i].SetColorIndex(x, y, uint8(i+1))
			}
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := gif.EncodeAll(f, &gif.GIF{Image: frames, Delay: []int{20, 40}, LoopCount: 1,
		Disposal: []byte{gif.DisposalBackground, gif.DisposalBackground},
		Config:   image.Config{ColorModel: palette, Width: 20, Height: 20}}); err != nil {
		t.Fatal(err)
	}
}

func TestGIFValidation(t *testing.T) {
	v := GIFTransform{Scale: 500}
	layer := GIFLayer{GIFTransform: v, Keyframes: []GIFKeyframe{{Time: 1, GIFTransform: v}, {Time: 2, GIFTransform: v}}}
	if err := layer.validate(); err != nil {
		t.Fatal(err)
	}
	layer.Scale = 501
	if layer.validate() == nil {
		t.Fatal("out-of-range GIF scale accepted")
	}
	layer.Scale = v.Scale
	layer.Keyframes[0].Ease = "unknown"
	if layer.validate() == nil {
		t.Fatal("unknown easing accepted")
	}
	layer.Keyframes[0].Ease = ""
	layer.Keyframes[1].Time = 1
	if layer.validate() == nil {
		t.Fatal("duplicate keyframe accepted")
	}
	layer.Keyframes = nil
	layer.X = 200
	if layer.validate() == nil {
		t.Fatal("off-range GIF accepted")
	}
}

func TestGIFPreviewAndExport(t *testing.T) {
	for _, tool := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("FFmpeg not installed")
		}
	}
	dir := t.TempDir()
	input, layer, out := filepath.Join(dir, "base.mp4"), filepath.Join(dir, "overlay.gif"), filepath.Join(dir, "out.mp4")
	sampleGIF(t, layer)
	ctx := context.Background()
	g, err := PrepareGIFPreview(ctx, layer, dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("frame ends %v", g.FrameEnds)
	if len(g.FrameEnds) != 2 || g.FrameEnds[0] != .2 || g.FrameEnds[1] < .599 || g.FrameEnds[1] > .601 {
		t.Fatalf("incorrect GIF timing: %+v", g)
	}
	f1, err := os.Open(filepath.Join(dir, "frame-001.png"))
	if err != nil {
		t.Fatal(err)
	}
	frame, err := png.Decode(f1)
	f1.Close()
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, a := frame.At(0, 0).RGBA(); a != 0 {
		t.Fatal("GIF preview lost transparency")
	}
	if result, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "color=c=blue:s=96x96:r=10:d=3",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=3", "-c:v", "libx264", "-c:a", "aac", "-shortest", input).CombinedOutput(); err != nil {
		t.Fatalf("make source: %v %s", err, result)
	}
	// Keep two discontinuous source ranges at 2×: the GIF clock must still start at 0.
	gifLayer := &GIFLayer{GIFTransform: GIFTransform{Scale: 20}, Keyframes: []GIFKeyframe{
		{Time: 0, Ease: "ease-in-out", GIFTransform: GIFTransform{Scale: 15, X: -20}}, {Time: 1, GIFTransform: GIFTransform{Scale: 35, X: 20}},
	}}
	_, err = Export(ctx, Options{Input: input, Output: out, Format: "1:1", Background: "#FFFFFF", Scale: 100,
		Clips: []Clip{{Start: .2, End: 1.2}, {Start: 1.8, End: 2.8}}, Speed: 2, GIF: gifLayer, GIFInput: layer})
	if err != nil {
		t.Fatal(err)
	}
	info, err := Probe(ctx, "", out)
	if err != nil || !info.HasAudio || info.Duration < .89 || info.Duration > 1.16 {
		t.Fatalf("unexpected output: %+v %v", info, err)
	}
	for _, sample := range []struct {
		time string
		x, y int
		rgb  int
	}{
		{"0.0", 324, 540, 0}, // red at the first keyframe
		{"0.0", 280, 440, 2}, // transparent area still shows the blue video
		{"0.3", 390, 540, 1}, // eased start: the green overlay is still farther left than linear
		{"0.7", 710, 540, 0}, // eased end: farther right, and the GIF has looped after 0.6s
	} {
		data, err := exec.Command("ffmpeg", "-v", "error", "-ss", sample.time, "-i", out, "-frames:v", "1", "-f", "rawvideo", "-pix_fmt", "rgb24", "pipe:1").Output()
		if err != nil || len(data) != 1080*1080*3 {
			t.Fatalf("frame %s: %v bytes=%v", sample.time, err, len(data))
		}
		offset := (sample.y*1080 + sample.x) * 3
		p := data[offset : offset+3]
		if p[sample.rgb] < 140 || p[(sample.rgb+1)%3] > 85 || p[(sample.rgb+2)%3] > 85 {
			t.Fatalf("frame %s at (%d,%d): got %v, want primary %d", sample.time, sample.x, sample.y, p, sample.rgb)
		}
	}
	// At 275%, the opaque center of the sprite reaches near the canvas edge.
	big := filepath.Join(dir, "big.mp4")
	_, err = Export(ctx, Options{Input: input, Output: big, Format: "1:1", Background: "#FFFFFF", Scale: 100,
		Clips: []Clip{{Start: 0, End: .3}}, GIF: &GIFLayer{GIFTransform: GIFTransform{Scale: 275}}, GIFInput: layer})
	if err != nil {
		t.Fatal(err)
	}
	data, err := exec.Command("ffmpeg", "-v", "error", "-i", big, "-frames:v", "1", "-f", "rawvideo", "-pix_fmt", "rgb24", "pipe:1").Output()
	if err != nil || len(data) != 1080*1080*3 {
		t.Fatalf("zoomed overlay: %v bytes=%v", err, len(data))
	}
	offset := (540*1080 + 40) * 3
	pixel := data[offset : offset+3]
	if pixel[0] < 140 || pixel[1] > 85 || pixel[2] > 85 {
		t.Fatalf("zoomed overlay did not cover the expected area: %v", pixel)
	}
}

func TestGIFOnlyExportUsesOneLoop(t *testing.T) {
	for _, tool := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("FFmpeg not installed")
		}
	}
	dir := t.TempDir()
	layer, out := filepath.Join(dir, "overlay.gif"), filepath.Join(dir, "out.mp4")
	sampleGIF(t, layer)
	ctx := context.Background()
	_, err := Export(ctx, Options{Output: out, Format: "1:1", Background: "#0000FF", Scale: 80, Speed: 2,
		GIF: &GIFLayer{GIFTransform: GIFTransform{Scale: 30}, Keyframes: []GIFKeyframe{
			{Time: 0, Ease: "ease-in-out", GIFTransform: GIFTransform{Scale: 30, X: -20}},
			{Time: .5, GIFTransform: GIFTransform{Scale: 30, X: 20}},
		}}, GIFInput: layer})
	if err != nil {
		t.Fatal(err)
	}
	info, err := Probe(ctx, "", out)
	if err != nil || info.HasAudio || info.Duration < .59 || info.Duration > .64 {
		t.Fatalf("want one silent GIF loop (0.6 sec), got %+v: %v", info, err)
	}
	for _, sample := range []struct {
		time   string
		x, rgb int
	}{
		{"0", 324, 0},   // red sprite at the first keyframe
		{"0", 756, 2},   // transparent area shows background, not the sprite
		{"0.5", 756, 1}, // green sprite reaches the second keyframe
	} {
		data, err := exec.Command("ffmpeg", "-v", "error", "-ss", sample.time, "-i", out, "-frames:v", "1",
			"-vf", fmt.Sprintf("crop=2:2:%d:540", sample.x), "-f", "rawvideo", "-pix_fmt", "rgb24", "pipe:1").Output()
		if err != nil || len(data) != 12 {
			t.Fatalf("frame %s: %v bytes=%v", sample.time, err, len(data))
		}
		if data[sample.rgb] < 140 || data[(sample.rgb+1)%3] > 85 || data[(sample.rgb+2)%3] > 85 {
			t.Fatalf("frame %s at x=%d: got %v, want primary %d", sample.time, sample.x, data[:3], sample.rgb)
		}
	}
}

func TestExportAnimatedGIFLoopAndComposition(t *testing.T) {
	for _, tool := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("FFmpeg not installed")
		}
	}
	dir := t.TempDir()
	ctx := context.Background()
	layer, clip := filepath.Join(dir, "overlay.gif"), filepath.Join(dir, "video.mp4")
	sampleGIF(t, layer)
	if result, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "color=c=blue:s=96x96:r=10:d=2",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=2", "-c:v", "libx264", "-c:a", "aac", "-shortest", clip).CombinedOutput(); err != nil {
		t.Fatalf("make source: %v %s", err, result)
	}
	for _, tc := range []struct {
		name, input string
		loop        bool
		want        int
	}{
		{"standalone-loop", "", true, 0},
		{"video-with-overlay-once", clip, false, -1},
		{"video-only-loop", clip, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := Options{Input: tc.input, Output: filepath.Join(dir, tc.name+".gif"),
				Format: "1:1", Background: "#0000FF", Scale: 100}
			if tc.name != "video-only-loop" {
				o.GIF = &GIFLayer{GIFTransform: GIFTransform{Scale: 30}, Keyframes: []GIFKeyframe{
					{Time: 0, Ease: "ease-in-out", GIFTransform: GIFTransform{Scale: 30, X: -20}},
					{Time: .5, GIFTransform: GIFTransform{Scale: 30, X: 20}},
				}}
				o.GIFInput = layer
			}
			if tc.input != "" {
				o.Clips = []Clip{{Start: .1, End: .7}, {Start: 1.1, End: 1.7}}
				o.Speed = 2
			}
			if _, err := ExportGIF(ctx, o, tc.loop); err != nil {
				t.Fatal(err)
			}
			f, err := os.Open(o.Output)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			g, err := gif.DecodeAll(f)
			if err != nil {
				t.Fatal(err)
			}
			if g.LoopCount != tc.want || g.Config.Width != 640 || g.Config.Height != 640 || len(g.Image) < 2 {
				t.Fatalf("unexpected GIF: loop=%d canvas=%dx%d frames=%d", g.LoopCount, g.Config.Width, g.Config.Height, len(g.Image))
			}
			duration := 0
			for _, delay := range g.Delay {
				duration += delay
			}
			if duration < 49 || duration > 74 {
				t.Fatalf("want ~60 hundredths of a second, got %d", duration)
			}
			if o.GIF != nil {
				r, _, b, _ := g.Image[0].At(192, 320).RGBA()
				if r <= b {
					t.Fatal("first keyframe red overlay missing from GIF")
				}
			}
		})
	}
}
