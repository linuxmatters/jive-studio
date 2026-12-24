package video

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"math"
	"os"
	"runtime"
	"strings"
	"time"
	"unsafe"

	ff "github.com/linuxmatters/ffmpeg-statigo"
	"github.com/linuxmatters/ffmpeg-statigo/av"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/review"
	"golang.org/x/image/draw"
)

// A Span is a range of pictures of the full video.
type Span struct{ From, To int }

// Preview contains the spans one after the other, as interleaved stereo PCM
// (signed 16-bit little-endian at review.PlaybackRate) and their pictures.
type Preview struct {
	Audio   []byte
	Frames  int
	picture *picture
}

// Frame reuses the same image for every call.
func (p *Preview) Frame(n int) *image.RGBA {
	return p.picture.draw(n)
}

// Preview analyses the whole master, as Encode does, because the height of each
// bar depends on the sound before it and on the loudest one.
func (e Episode) Preview(ctx context.Context, master string, spans []Span) (*Preview, error) {
	audio, rate, err := media.DecodeChannels(ctx, media.File(master))
	if err != nil {
		return nil, err
	}
	bars, err := analyse(ctx, audio, rate, nil)
	if err != nil {
		return nil, err
	}
	var kept []heights
	var pcm []byte
	for _, span := range spans {
		span.To = min(span.To, len(bars))
		if span.From >= span.To {
			return nil, errors.New("preview outside the programme")
		}
		kept = append(kept, bars[span.From:span.To]...)
		start := media.Frames(span.From, FPS, rate)
		end := min(len(audio[0]), media.Frames(span.To, FPS, rate))
		// Whole pictures keep the sound of the next span in time.
		length := (span.To - span.From) * review.PlaybackRate / FPS
		part := make([]byte, 4*length)
		for ch := range 2 {
			samples, err := media.Resample(ctx, audio[ch%len(audio)][start:end], rate, review.PlaybackRate)
			if err != nil {
				return nil, err
			}
			samples = samples[:min(length, len(samples))]
			for i, sample := range samples {
				// A short fade stops a click between two spans, which
				// sounds like a fault in the edit.
				const fade = review.PlaybackRate / 100
				gain := min(1, float64(i)/fade, float64(len(samples)-1-i)/fade)
				value := max(-32768, min(32767, math.Round(float64(sample)*gain*32768)))
				binary.LittleEndian.PutUint16(part[4*i+2*ch:], uint16(int(value)&0xffff))
			}
		}
		pcm = append(pcm, part...)
	}
	img, err := e.picture(kept)
	if err != nil {
		return nil, err
	}
	return &Preview{Audio: pcm, Frames: len(kept), picture: img}, nil
}

// Encode uses the first working H.264 encoder. Only analyse mixes channels.
// The caller provides a fresh staging path and publishes it on success.
func (e Episode) Encode(ctx context.Context, master, output string, channels int, timeline media.Timeline, report func(media.Progress)) error {
	progress := media.Progress{Stage: media.Analysing, Started: time.Now(), Channels: channels}
	if report != nil {
		report(progress)
	}
	audio, rate, err := media.DecodeChannels(ctx, media.File(master))
	if err != nil {
		return err
	}
	if len(audio) != channels {
		return fmt.Errorf("master has %d channels, expected %d", len(audio), channels)
	}
	progress.InputRate = rate
	progress.Duration = media.ProgrammeTime(len(audio[0]), rate)
	bars, err := analyse(ctx, audio, rate, func(frame, total int) {
		progress.Frame, progress.TotalFrames = frame, total
		progress.Position = min(progress.Duration, media.ProgrammeTime(frame, FPS))
		if report != nil {
			report(progress)
		}
	})
	if err != nil {
		return err
	}
	img, err := e.picture(bars)
	if err != nil {
		return err
	}
	// Use the nearest AAC rate for non-standard masters.
	progress.Rate = 96000
	for _, hz := range []int{88200, 64000, 48000, 44100, 32000, 24000, 22050, 16000, 12000, 11025, 8000, 7350} {
		if math.Abs(float64(rate-hz)) < math.Abs(float64(rate-progress.Rate)) {
			progress.Rate = hz
		}
	}
	for ch, samples := range audio {
		audio[ch], err = media.Resample(ctx, samples, rate, progress.Rate)
		if err != nil {
			return err
		}
	}
	progress.Stage = media.Rendering
	progress.Frame, progress.Position = 0, 0
	progress.VideoCodec, progress.AudioCodec, progress.Bitrate = "H.264", "AAC", "192 kb/s"
	var hardware []string
	switch runtime.GOOS {
	case "linux":
		hardware = []string{"h264_nvenc", "h264_qsv", "h264_vaapi", "h264_vulkan"}
	case "darwin":
		if runtime.GOARCH == "arm64" {
			hardware = []string{"h264_videotoolbox"}
		}
	}
	if strings.IndexByte(output, 0) >= 0 {
		return errors.New("invalid output path")
	}
	if _, err := os.Lstat(output); !errors.Is(err, os.ErrNotExist) {
		if err == nil {
			return fmt.Errorf("%s: %w", output, os.ErrExist)
		}
		return err
	}
	if report != nil {
		report(media.Progress{Stage: media.CheckingEncoders, Started: time.Now()})
	}
	for _, name := range append(hardware, "libx264") {
		if err := ctx.Err(); err != nil {
			return err
		}
		progress.Encoder = name
		progress.Fallback = name == "libx264" && len(hardware) > 0
		err := img.render(ctx, output, e.Title, audio, timeline, progress, report)
		if !errors.Is(err, errH264) || name == "libx264" {
			return err
		}
	}
	return errH264
}

func (img *picture) render(ctx context.Context, path, title string, audio [][]float32, timeline media.Timeline, p media.Progress, report func(media.Progress)) (err error) {
	out, err := av.CreateOutput("file:" + path)
	if err != nil {
		return err
	}
	defer func() {
		// A close error must stop even a hardware retry.
		if closeErr := out.Close(); closeErr != nil {
			err = closeErr
		}
	}()
	var video, sound track
	defer video.close()
	defer sound.close()
	if err := video.openVideo(out.Raw(), &p); err != nil {
		return fmt.Errorf("%w: %s: %w", errH264, p.Encoder, err)
	}
	if err := sound.openAudio(out.Raw(), p.Rate, p.Channels); err != nil {
		return fmt.Errorf("open AAC: %w", err)
	}
	tags := out.Raw().Metadata()
	if err := media.SetTag(&tags, "title", title); err != nil {
		return err
	}
	out.Raw().SetMetadata(tags)
	if err := timeline.Apply(out.Raw()); err != nil {
		return err
	}
	// Keep the MP4 clock precise to one sample, even with a subtitle stream.
	scale := ff.ToCStr("movie_timescale")
	defer scale.Free()
	if _, err := ff.AVOptSetInt(out.Raw().PrivData(), scale, int64(p.Rate), 0); err != nil {
		return err
	}
	if err := out.WriteHeader(); err != nil {
		return err
	}
	pkt := ff.AVPacketAlloc()
	if pkt == nil {
		return errors.New("allocate MP4 packet")
	}
	defer ff.AVPacketFree(&pkt)
	p.Started = time.Now()
	type scaled struct{ spare, picture *image.RGBA }
	var ready chan scaled
	if report != nil {
		report(p)
		ready = make(chan scaled, 1)
		ready <- scaled{spare: image.NewRGBA(img.frame.Bounds())}
		defer func() {
			p.Picture = (<-ready).picture
			if err == nil {
				p.Frame, p.Position = video.packets, p.Duration
				p.Report(path, report)
			}
		}()
	}
	var lastBands, lastPicture time.Time
	next := 0
	for n := range img.bars {
		if err := ctx.Err(); err != nil {
			return err
		}
		frame := img.draw(n)
		if err := video.writeRGBA(out, pkt, frame, n); err != nil {
			return err
		}
		// Bridge video and AAC frames by absolute sample position. The final
		// AAC frame carries exactly the remaining samples, without padding.
		until := media.Frames(n+1, FPS, p.Rate)
		if n == len(img.bars)-1 {
			until = len(audio[0])
		}
		for next < min(until, len(audio[0])) {
			if _, err := ff.AVFrameMakeWritable(sound.frame); err != nil {
				return err
			}
			count := min(sound.codec.FrameSize(), len(audio[0])-next)
			sound.frame.SetNbSamples(count)
			sound.frame.SetPts(int64(next))
			for ch, samples := range audio {
				dst := unsafe.Slice((*float32)(sound.frame.Data().Get(uintptr(ch))), count)
				copy(dst, samples[next:next+count])
			}
			if err := sound.write(out, pkt, sound.frame); err != nil {
				return err
			}
			next += count
		}
		if err := timeline.WriteCaptions(out.Raw(), (n+1)*1000/FPS); err != nil {
			return err
		}
		// Give the scaler the submitted drawing only when its spare is free.
		if report != nil && time.Since(lastPicture) >= 100*time.Millisecond {
			select {
			case result := <-ready:
				img.frame = result.spare
				p.Picture = result.picture
				lastPicture = time.Now()
				go func() {
					sample := image.NewRGBA(image.Rect(0, 0, width/2, height/2))
					draw.ApproxBiLinear.Scale(sample, sample.Bounds(), frame, frame.Bounds(), draw.Src, nil)
					ready <- scaled{spare: frame, picture: sample}
				}()
			default:
			}
		}
		if report != nil && time.Since(lastBands) >= 60*time.Millisecond {
			p.Frame = video.packets
			p.Position = min(p.Duration, media.ProgrammeTime(p.Frame, FPS))
			for i, h := range img.bars[n] {
				// animate allows the bars to overshoot by at most 1/e.
				p.Bands[i] = float64(h) / (maxHeight / 2 * (1 + 1/math.E))
			}
			p.Report(path, report)
			lastBands = time.Now()
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := sound.write(out, pkt, nil); err != nil {
		return err
	}
	if err := video.write(out, pkt, nil); err != nil {
		return err
	}
	if video.packets != len(img.bars) {
		return fmt.Errorf("%w: encoded %d of %d frames", errH264, video.packets, len(img.bars))
	}
	if err := timeline.WriteCaptions(out.Raw(), math.MaxInt); err != nil {
		return err
	}
	if err := out.WriteTrailer(); err != nil {
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return ctx.Err()
}
