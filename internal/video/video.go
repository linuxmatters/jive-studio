package video

import (
	"context"
	"fmt"
	"image"
	"math"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/review"
	"golang.org/x/image/draw"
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
	bars, err := analyse(ctx, master, nil)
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
func (e Episode) Encode(ctx context.Context, master, output string, channels int, inputs, maps []string, report func(media.Progress)) error {
	progress := media.Progress{Stage: "Analysing", Started: time.Now(), Channels: channels}
	if report != nil {
		report(progress)
	}
	bars, err := analyse(ctx, master, func(frame, total, rate int) {
		progress.InputRate = rate
		progress.Frame, progress.TotalFrames = frame, total
		progress.Position, progress.Duration = media.ProgrammeTime(frame, FPS), media.ProgrammeTime(total, FPS)
		if report != nil {
			report(progress)
		}
	})
	if err != nil {
		return err
	}
	// Select the nearest AAC rate explicitly so even non-standard masters
	// display the rate that FFmpeg will encode.
	rate := 96000
	for _, hz := range []int{88200, 64000, 48000, 44100, 32000, 24000, 22050, 16000, 12000, 11025, 8000, 7350} {
		if math.Abs(float64(progress.InputRate-hz)) < math.Abs(float64(progress.InputRate-rate)) {
			rate = hz
		}
	}
	progress.Stage, progress.Started = "Rendering", time.Now()
	progress.Frame, progress.Position = 0, 0
	progress.VideoCodec, progress.Encoder, progress.Device = "H.264", "libx264", "CPU"
	progress.AudioCodec, progress.Rate, progress.Bitrate, progress.Mode = "AAC", rate, "192 kb/s", "CRF 24"
	if report != nil {
		report(progress)
	}
	img, err := e.picture(bars)
	if err != nil {
		return err
	}
	args := []string{
		"-nostdin", "-n", "-v", "error", "-xerror",
		"-f", "rawvideo", "-pixel_format", "rgba", "-video_size", fmt.Sprintf("%dx%d", width, height),
		"-framerate", strconv.Itoa(FPS), "-i", "pipe:0", "-i", "file:" + master,
	}
	args = append(args, inputs...)
	args = append(args, "-map", "0:v:0", "-map", "1:a:0", "-map_metadata:g", "-1")
	args = append(args, maps...)
	args = append(args,
		"-vf", "scale=out_range=full:out_color_matrix=bt601:flags=accurate_rnd,format=yuv420p",
		"-color_range", "pc", "-colorspace", "smpte170m", "-color_primaries", "smpte170m", "-color_trc", "smpte170m",
		"-c:v", "libx264", "-preset", "veryfast", "-crf", "24", "-tune", "animation", "-profile:v", "main",
		"-g", strconv.Itoa(2*FPS), "-refs", "1", "-bf", "1", "-subq", "4",
		"-c:a", "aac", "-b:a", "192k", "-ar", strconv.Itoa(rate),
		// Keep every AAC sample. Combining the subtitle and audio clocks
		// can overflow a QuickTime chapter duration in under five seconds.
		"-movie_timescale", strconv.Itoa(rate), "-metadata", "title="+e.Title, "-f", "mp4", "file:"+output)
	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	var mu sync.Mutex
	if report != nil {
		media.WatchFFmpeg(cmd, func(frame int, _ time.Duration) {
			mu.Lock()
			progress.Frame = frame
			progress.Position = media.ProgrammeTime(frame, FPS)
			progress.Report(output, report)
			mu.Unlock()
		})
	}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	pipe, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	var lastBands, lastPicture time.Time
	var spare chan *image.RGBA
	if report != nil {
		spare = make(chan *image.RGBA, 1)
		spare <- image.NewRGBA(img.frame.Bounds())
	}
	for n := range bars {
		frame := img.draw(n)
		if _, err = pipe.Write(frame.Pix); err != nil {
			break
		}
		if report == nil {
			continue
		}
		if time.Since(lastBands) >= 60*time.Millisecond && mu.TryLock() {
			for i, h := range bars[n] {
				// animate allows the bars to overshoot by at most 1/e.
				progress.Bands[i] = float64(h) / (maxHeight / 2 * (1 + 1/math.E))
			}
			report(progress)
			mu.Unlock()
			lastBands = time.Now()
		}
		// Hand the scaler the actual submitted frame. If it is still busy
		// with the previous one, leave the encoder running.
		if time.Since(lastPicture) >= 100*time.Millisecond {
			select {
			case img.frame = <-spare:
				lastPicture = time.Now()
				go func() {
					sample := image.NewRGBA(image.Rect(0, 0, width/2, height/2))
					draw.ApproxBiLinear.Scale(sample, sample.Bounds(), frame, frame.Bounds(), draw.Src, nil)
					mu.Lock()
					progress.Picture = sample
					report(progress)
					mu.Unlock()
					spare <- frame
				}()
			default:
			}
		}
	}
	closeErr := pipe.Close()
	waitErr := cmd.Wait()
	if spare != nil {
		<-spare
	}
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
	return nil
}
