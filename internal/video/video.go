package video

import (
	"context"
	"fmt"
	"image"
	"os/exec"
	"slices"
	"strconv"
	"strings"

	"github.com/linuxmatters/jive-studio/internal/review"
)

// Preview contains interleaved stereo PCM (signed 16-bit little-endian at
// review.PlaybackRate) and the corresponding section of the animation.
type Preview struct {
	Audio   []byte
	Frames  int
	picture *picture
}

// Frame reuses the same image for every call.
func (p *Preview) Frame(n int) *image.RGBA {
	return p.picture.draw(n)
}

// Preview skips long lead-in silence without resetting the spectrum's gain.
func (e Episode) Preview(ctx context.Context, master string) (*Preview, error) {
	bars, err := analyse(ctx, master)
	if err != nil {
		return nil, err
	}
	first := 0
	for n, frame := range bars {
		if slices.Max(frame[:]) >= 30 {
			first = max(0, n-FPS/2)
			break
		}
	}
	count := min(len(bars), 8*FPS)
	first = min(first, len(bars)-count)
	img, err := e.picture(bars[first : first+count])
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-v", "error", "-xerror", //nolint:gosec // Local master from the private staging directory.
		"-ss", fmt.Sprintf("%.9f", float64(first)/FPS), "-i", "file:"+master,
		"-t", fmt.Sprintf("%.9f", float64(count)/FPS), "-ar", strconv.Itoa(review.PlaybackRate),
		"-ac", "2", "-f", "s16le", "pipe:1")
	audio, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("decode video preview: %w", err)
	}
	return &Preview{Audio: audio, Frames: count, picture: img}, nil
}

// Encode streams raw frames to the software encoder. Only analyse uses mono.
// The caller provides a fresh staging path and publishes it on success.
func (e Episode) Encode(ctx context.Context, master, output string, progress func(float64)) error {
	bars, err := analyse(ctx, master)
	if err != nil {
		return err
	}
	img, err := e.picture(bars)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-n", "-v", "error", "-xerror", //nolint:gosec // Local staging paths and literal title metadata, no shell.
		"-f", "rawvideo", "-pixel_format", "rgba", "-video_size", fmt.Sprintf("%dx%d", width, height),
		"-framerate", strconv.Itoa(FPS), "-i", "pipe:0", "-i", "file:"+master,
		"-map", "0:v:0", "-map", "1:a:0",
		"-vf", "scale=out_range=full:out_color_matrix=bt601:flags=accurate_rnd,format=yuv420p",
		"-color_range", "pc", "-colorspace", "smpte170m", "-color_primaries", "smpte170m", "-color_trc", "smpte170m",
		"-c:v", "libx264", "-preset", "veryfast", "-crf", "24", "-tune", "animation", "-profile:v", "main",
		"-g", strconv.Itoa(2*FPS), "-refs", "1", "-bf", "1", "-subq", "4",
		"-c:a", "aac", "-b:a", "192k", "-metadata", "title="+e.Title, "-f", "mp4", "file:"+output)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	pipe, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	for n := range bars {
		if _, err = pipe.Write(img.draw(n).Pix); err != nil {
			break
		}
		if progress != nil && n%3 == 0 {
			progress(float64(n) / float64(len(bars)))
		}
	}
	closeErr := pipe.Close()
	waitErr := cmd.Wait()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if waitErr != nil {
		return fmt.Errorf("encode MP4: %w: %s", waitErr, strings.TrimSpace(stderr.String()))
	}
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if progress != nil {
		progress(1)
	}
	return nil
}
