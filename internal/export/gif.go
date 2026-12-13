package export

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const maxGIFKeyframes = 64
const GIFMaxBytes = 20 << 20

type GIFTransform struct {
	Scale float64 `json:"scale"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
}
type GIFKeyframe struct {
	Time float64 `json:"time"`
	Ease string  `json:"ease,omitempty"`
	GIFTransform
}
type GIFLayer struct {
	GIFTransform
	Keyframes []GIFKeyframe `json:"keyframes"`
}

func (l *GIFLayer) validate() error {
	if l == nil {
		return nil
	}
	valid := func(s GIFTransform) bool {
		return finite(s.Scale) && s.Scale >= 5 && s.Scale <= 500 &&
			finite(s.X) && s.X >= -100 && s.X <= 100 && finite(s.Y) && s.Y >= -100 && s.Y <= 100
	}
	if !valid(l.GIFTransform) || len(l.Keyframes) > maxGIFKeyframes {
		return errors.New("ongeldige GIF-laag")
	}
	previous := -1.0
	for _, k := range l.Keyframes {
		if !finite(k.Time) || k.Time < 0 || k.Time > 86400 || k.Time <= previous || !valid(k.GIFTransform) {
			return errors.New("ongeldig GIF-keyframe")
		}
		switch k.Ease {
		case "", "linear", "ease-in", "ease-out", "ease-in-out":
		default:
			return errors.New("ongeldige GIF-keyframeovergang")
		}
		previous = k.Time
	}
	return nil
}

// animationExpr mirrors gifTransformAt in frontend/js/gif.js. FFmpeg has two
// time origins (GIF scale and output overlay); both start at montage time zero.
func (l GIFLayer) animationExpr(value func(GIFTransform) float64) string {
	keys := l.Keyframes
	if len(keys) == 0 {
		return f(value(l.GIFTransform))
	}
	expr := f(value(keys[len(keys)-1].GIFTransform))
	for i := len(keys) - 2; i >= 0; i-- {
		a, b := keys[i], keys[i+1]
		va, vb := value(a.GIFTransform), value(b.GIFTransform)
		u := fmt.Sprintf("(t-%s)/%s", f(a.Time), f(b.Time-a.Time))
		factor := u
		switch a.Ease {
		case "ease-in":
			factor = fmt.Sprintf("pow(%s,2)", u)
		case "ease-out":
			factor = fmt.Sprintf("1-pow(1-(%s),2)", u)
		case "ease-in-out":
			factor = fmt.Sprintf("pow(%s,2)*(3-2*(%s))", u, u)
		}
		expr = fmt.Sprintf("if(lt(t,%s),%s+(%s-%s)*(%s),%s)", f(b.Time), f(va), f(vb), f(va), factor, expr)
	}
	return fmt.Sprintf("if(lte(t,%s),%s,%s)", f(keys[0].Time), f(value(keys[0].GIFTransform)), expr)
}
func (o Options) gifGraph(fps float64, input string) string {
	W, H := canvases[o.Format][0], canvases[o.Format][1]
	l := o.GIF
	s := l.animationExpr(func(v GIFTransform) float64 { return v.Scale })
	x := l.animationExpr(func(v GIFTransform) float64 { return v.X })
	y := l.animationExpr(func(v GIFTransform) float64 { return v.Y })
	return fmt.Sprintf("%ssetpts=PTS-STARTPTS,fps=%s:round=up,format=rgba,scale=w='max(1,trunc(iw*min(%d/iw,%d/ih)*(%s)/100+0.5))':h='max(1,trunc(ih*min(%d/iw,%d/ih)*(%s)/100+0.5))':eval=frame:flags=neighbor[gif];[base][gif]overlay=x='(main_w-overlay_w)/2+main_w*(%s)/100':y='(main_h-overlay_h)/2+main_h*(%s)/100':format=rgb:shortest=1,format=yuv420p[out]", input, f(fps), W, H, s, W, H, s, x, y)
}

type GIFInfo struct {
	Width  int `json:"width"`
	Height int `json:"height"`
	// Each entry is the end of one frame, in montage seconds within a loop.
	FrameEnds []float64 `json:"frameEnds"`
}

func ProbeGIF(ctx context.Context, ffprobe, path string) (GIFInfo, error) {
	if ffprobe == "" {
		ffprobe = "ffprobe"
	}
	info, err := os.Stat(path)
	if err != nil {
		return GIFInfo{}, fmt.Errorf("GIF openen: %w", err)
	}
	if !info.Mode().IsRegular() || info.Size() > GIFMaxBytes {
		return GIFInfo{}, errors.New("kies een GIF-bestand van maximaal 20 MB")
	}
	cmd := exec.CommandContext(ctx, ffprobe, "-v", "error", "-f", "gif", "-ignore_loop", "1", "-protocol_whitelist", "file,pipe", "-show_entries", "stream=width,height:packet=duration_time", "-of", "json", path)
	data, err := cmd.Output()
	if err != nil {
		return GIFInfo{}, fmt.Errorf("GIF lezen met ffprobe: %w", err)
	}
	var probe struct {
		Streams []struct{ Width, Height int }
		Packets []struct {
			Duration string `json:"duration_time"`
		}
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return GIFInfo{}, err
	}
	if len(probe.Streams) != 1 || len(probe.Packets) == 0 || len(probe.Packets) > 600 {
		return GIFInfo{}, errors.New("GIF bevat geen bruikbare frames of meer dan 600 frames")
	}
	w, h := probe.Streams[0].Width, probe.Streams[0].Height
	if w <= 0 || h <= 0 || w > 2048 || h > 2048 || int64(w)*int64(h)*int64(len(probe.Packets)) > 80_000_000 {
		return GIFInfo{}, errors.New("GIF is te groot voor de preview (maximaal 2048 × 2048 en 80 miljoen pixels over alle frames)")
	}
	result := GIFInfo{Width: w, Height: h, FrameEnds: make([]float64, 0, len(probe.Packets))}
	total := 0.0
	for _, packet := range probe.Packets {
		duration, err := strconv.ParseFloat(packet.Duration, 64)
		if err != nil || !finite(duration) || duration <= 0 {
			return GIFInfo{}, errors.New("ongeldige GIF-frameduur")
		}
		total += duration
		result.FrameEnds = append(result.FrameEnds, total)
	}
	return result, nil
}

// PrepareGIFPreview decodes the same GIF input used by export with the same
// FFmpeg decoder. PNG frames preserve alpha and don't run on a browser clock.
func PrepareGIFPreview(ctx context.Context, path, dir string) (GIFInfo, error) {
	info, err := ProbeGIF(ctx, "", path)
	if err != nil {
		return GIFInfo{}, err
	}
	command := exec.CommandContext(ctx, "ffmpeg", "-v", "error", "-xerror", "-f", "gif", "-ignore_loop", "1", "-protocol_whitelist", "file,pipe", "-i", path, "-map", "0:v:0", "-fps_mode", "passthrough", "-pix_fmt", "rgba", "-frames:v", strconv.Itoa(len(info.FrameEnds)), filepath.Join(dir, "frame-%03d.png"))
	if output, err := command.CombinedOutput(); err != nil {
		return GIFInfo{}, fmt.Errorf("GIF-preview maken: %w: %s", err, strings.TrimSpace(string(output)))
	}
	if _, err := os.Stat(filepath.Join(dir, fmt.Sprintf("frame-%03d.png", len(info.FrameEnds)))); err != nil {
		return GIFInfo{}, errors.New("GIF bevat een onvolledig frame")
	}
	return info, nil
}
