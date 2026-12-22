package export

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const PNGSequenceMax = 32
const PNGSequenceMaxBytes = 20 << 20
const PNGFadeFrames = 6
const PNGFadeDelay = 5 // centiseconds

type PNGSequenceFrame struct {
	Path     string
	Duration int // centiseconds, full hold before an optional fade
	Fade     bool
}

func PNGInfo(path string) (image.Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return image.Config{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return image.Config{}, err
	}
	if !info.Mode().IsRegular() || info.Size() > PNGSequenceMaxBytes {
		return image.Config{}, errors.New("kies een PNG-bestand van maximaal 20 MB")
	}
	cfg, err := png.DecodeConfig(f)
	if err != nil {
		return cfg, fmt.Errorf("PNG lezen: %w", err)
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 4096 || cfg.Height > 4096 {
		return cfg, errors.New("PNG mag maximaal 4096 × 4096 pixels zijn")
	}
	return cfg, nil
}

func PNGCanvas(w, h, limit int) (int, int) {
	scale := math.Min(1, float64(limit)/float64(max(w, h)))
	return max(1, int(math.Round(float64(w)*scale))), max(1, int(math.Round(float64(h)*scale)))
}

// Fit complete images to the first image's aspect ratio, without cropping.
// Flatten transparency on white. Nearest-neighbor scaling preserves pixel art.
func fitPNG(path string, w, h int) (*image.RGBA, error) {
	if _, err := PNGInfo(path); err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	src, err := png.Decode(f)
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	scale := math.Min(float64(w)/float64(b.Dx()), float64(h)/float64(b.Dy()))
	sw, sh := max(1, int(math.Round(float64(b.Dx())*scale))), max(1, int(math.Round(float64(b.Dy())*scale)))
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	ox, oy := (w-sw)/2, (h-sh)/2
	for y := 0; y < sh; y++ {
		for x := 0; x < sw; x++ {
			r, g, bv, a := src.At(b.Min.X+(2*x+1)*b.Dx()/(2*sw), b.Min.Y+(2*y+1)*b.Dy()/(2*sh)).RGBA()
			dst.SetRGBA(ox+x, oy+y, color.RGBA{uint8((r + 65535 - a) >> 8), uint8((g + 65535 - a) >> 8), uint8((bv + 65535 - a) >> 8), 255})
		}
	}
	return dst, nil
}

func blendPNG(a, b *image.RGBA, step int) *image.RGBA {
	out := image.NewRGBA(a.Bounds())
	// Match the preview: six 50 ms samples, between the two full holds.
	for i := range out.Pix {
		out.Pix[i] = uint8((int(a.Pix[i])*(PNGFadeFrames+1-step) + int(b.Pix[i])*step + 3) / (PNGFadeFrames + 1))
	}
	return out
}

func ExportPNGSequence(ctx context.Context, frames []PNGSequenceFrame, limit int, loop bool, output string) error {
	if len(frames) < 1 || len(frames) > PNGSequenceMax || (limit != 640 && limit != 1080 && limit != 1440) {
		return errors.New("kies 1–32 PNG’s en een geldige exportmaat")
	}
	if !strings.EqualFold(filepath.Ext(output), ".gif") {
		return errors.New("gebruik een bestandsnaam die eindigt op .gif")
	}
	for _, frame := range frames {
		if frame.Duration < 10 || frame.Duration > 3000 || frame.Duration%10 != 0 {
			return errors.New("beeldduur moet 0,1–30 s zijn, in stappen van 0,1 s")
		}
		info, err := os.Stat(frame.Path)
		if err != nil {
			return err
		}
		if target, err := os.Stat(output); err == nil && os.SameFile(info, target) {
			return errors.New("uitvoer mag geen PNG-bron overschrijven")
		}
	}
	cfg, err := PNGInfo(frames[0].Path)
	if err != nil {
		return err
	}
	w, h := PNGCanvas(cfg.Width, cfg.Height, limit)
	// FFmpeg's global palette pass buffers frames. Cap its workload.
	count := len(frames)
	for i, f := range frames {
		if f.Fade && i < len(frames)-1 {
			count += PNGFadeFrames
		}
	}
	if int64(w)*int64(h)*int64(count) > 100_000_000 {
		return errors.New("animatie te groot; kies minder beelden, fades of een kleinere exportmaat")
	}
	dir, err := os.MkdirTemp("", "videolab-png-sequence-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	var list strings.Builder
	list.WriteString("ffconcat version 1.0\n")
	index, lastDelay := 0, 0
	write := func(img image.Image, delay int) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		name := fmt.Sprintf("frame-%04d.png", index)
		file, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		err = png.Encode(file, img)
		closeErr := file.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
		fmt.Fprintf(&list, "file '%s'\noption framerate 100\nduration %.2f\n", name, float64(delay)/100)
		index++
		lastDelay = delay
		return nil
	}
	current, err := fitPNG(frames[0].Path, w, h)
	if err != nil {
		return err
	}
	for i, frame := range frames {
		if err = write(current, frame.Duration); err != nil {
			return err
		}
		if i == len(frames)-1 {
			break
		}
		next, err := fitPNG(frames[i+1].Path, w, h)
		if err != nil {
			return err
		}
		if frame.Fade {
			for step := 1; step <= PNGFadeFrames; step++ {
				if err = write(blendPNG(current, next, step), PNGFadeDelay); err != nil {
					return err
				}
			}
		}
		current = next
	}
	if err = os.WriteFile(filepath.Join(dir, "frames.txt"), []byte(list.String()), 0600); err != nil {
		return err
	}
	// Place the temporary output beside the destination so the final rename
	// cannot leave an incomplete GIF or cross filesystem boundaries.
	out, err := os.CreateTemp(filepath.Dir(output), ".videolab-*.gif")
	if err != nil {
		return err
	}
	scratch := out.Name()
	out.Close()
	defer os.Remove(scratch)
	loopArg := "-1"
	if loop {
		loopArg = "0"
	}
	cmd := exec.CommandContext(ctx, "ffmpeg", "-v", "error", "-y", "-f", "concat", "-safe", "0", "-i", filepath.Join(dir, "frames.txt"),
		"-filter_complex_threads", "1", "-filter_complex", "[0:v]split[a][b];[a]palettegen[p];[b][p]paletteuse",
		"-fps_mode", "vfr", "-loop", loopArg, "-final_delay", fmt.Sprint(lastDelay), scratch)
	if data, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("GIF maken: %w: %s", err, strings.TrimSpace(string(data)))
	}
	return os.Rename(scratch, output)
}
