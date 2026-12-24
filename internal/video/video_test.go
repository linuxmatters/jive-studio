package video_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"

	ff "github.com/linuxmatters/ffmpeg-statigo"
	"github.com/linuxmatters/ffmpeg-statigo/av"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/mediatest"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/video"
)

func TestEncoderFallbackKeepsOutputErrors(t *testing.T) {
	dir := t.TempDir()
	master := filepath.Join(dir, "master.wav")
	if err := media.Encode(t.Context(), master, make([]int32, 4410), 44100); err != nil {
		t.Fatal(err)
	}
	episode := video.Episode{Title: "Test"}
	var last media.Progress
	output := filepath.Join(dir, "missing", "movie.mp4")
	err := episode.Encode(t.Context(), master, output, 1, media.Timeline{}, func(p media.Progress) { last = p })
	if !errors.Is(err, ff.WrapErr(-int(syscall.ENOENT))) || last.Fallback {
		t.Fatalf("masked output failure: %v, fallback: %v", err, last.Fallback)
	}
	output = filepath.Join(dir, "movie.mp4")
	if err := os.WriteFile(output, []byte("existing"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := episode.Encode(t.Context(), master, output, 1, media.Timeline{}, nil); !errors.Is(err, os.ErrExist) {
		t.Fatalf("did not refuse existing output: %v", err)
	}
}

func TestSoundtrackKeepsStereoThroughOutro(t *testing.T) {
	dir := t.TempDir()
	master := filepath.Join(dir, "master.wav")
	const rate, frames = 44100, 44100 + 701
	samples := make([]int32, 2*frames)
	for i := range frames {
		// Swap the active channel halfway through the programme.
		samples[2*i+i/(frames/2+1)] = int32(1 << 30 * math.Sin(2*math.Pi*440*float64(i)/rate))
	}
	if err := media.EncodeChannels(t.Context(), master, samples, rate, 2); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(dir, "episode.mp4")
	episode := video.Episode{Number: 7, Title: "Stereo check"}
	var last media.Progress
	if err := episode.Encode(t.Context(), master, output, 2, media.Timeline{}, func(p media.Progress) { last = p }); err != nil {
		t.Fatal(err)
	}
	if last.Device == "" || last.Encoder == "" || last.Frame != 31 || last.TotalFrames != 31 ||
		last.Position != media.ProgrammeTime(frames, rate) || last.Picture == nil || last.Bytes == 0 {
		t.Fatalf("incomplete progress: %+v", last)
	}
	if last.Device == "CPU" {
		hardware := runtime.GOOS == "linux" || runtime.GOOS == "darwin" && runtime.GOARCH == "arm64"
		if last.Encoder != "libx264" || last.Fallback != hardware {
			t.Fatalf("software fallback: %s, fallback: %v", last.Encoder, last.Fallback)
		}
	}
	t.Logf("%s on %s, fallback: %v, %d frames, %d bytes", last.Encoder, last.Device, last.Fallback, last.Frame, last.Bytes)
	audio, hz := mediatest.Decode(t, output)
	if len(audio) != 2 || hz != rate || len(audio[0]) < frames || len(audio[0]) >= frames+1024 {
		t.Fatalf("expected %d stereo samples plus AAC padding at %d Hz, got %d channels, %d samples at %d Hz", frames, rate, len(audio), len(audio[0]), hz)
	}
	for active := range 2 {
		end := (active + 1) * frames / 2
		var signal, leak float64
		for i := end - hz/4; i < end; i++ {
			signal += math.Abs(float64(audio[active][i]))
			leak += math.Abs(float64(audio[1-active][i]))
		}
		if signal == 0 || leak > signal/10 {
			t.Fatalf("channel %d: signal %g, leakage %g", active, signal, leak)
		}
	}
	in, err := av.Open("file:" + output)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	stream, err := in.BestStream(ff.AVMediaTypeAudio)
	if err != nil {
		t.Fatal(err)
	}
	if got := ff.AVRescaleQ(stream.Duration(), stream.TimeBase(), ff.AVMakeQ(1, rate)); got != frames {
		t.Fatalf("partial AAC frame changed duration: got %d samples, want %d", got, frames)
	}
}

func TestMovieDrawingsAndTimestamps(t *testing.T) {
	dir := t.TempDir()
	master := filepath.Join(dir, "master.wav")
	if err := media.Encode(t.Context(), master, make([]int32, 4801), 48000); err != nil {
		t.Fatal(err)
	}
	bg := image.NewRGBA(image.Rect(0, 0, 1, 1))
	bg.SetRGBA(0, 0, color.RGBA{R: 241, G: 88, B: 27, A: 255})
	var data bytes.Buffer
	if err := png.Encode(&data, bg); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(dir, "episode.mp4")
	episode := video.Episode{Title: "Colour check", Background: data.Bytes()}
	if err := episode.Encode(t.Context(), master, output, 1, media.Timeline{}, nil); err != nil {
		t.Fatal(err)
	}
	in, err := av.Open("file:" + output)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	stream, err := in.BestStream(ff.AVMediaTypeVideo)
	if err != nil {
		t.Fatal(err)
	}
	decoder, err := av.NewDecoder(stream)
	if err != nil {
		t.Fatal(err)
	}
	defer decoder.Close()
	packet := ff.AVPacketAlloc()
	if packet == nil {
		t.Fatal("allocate video packet")
	}
	defer ff.AVPacketFree(&packet)
	n := 0
	check := func(frame *ff.AVFrame) error {
		if frame.Width() != 1280 || frame.Height() != 720 || frame.ColorRange() != ff.AVColRangeJpeg || frame.Colorspace() != ff.AVColSpcSmpte170M {
			t.Fatalf("unexpected frame %dx%d, range %d, matrix %d", frame.Width(), frame.Height(), frame.ColorRange(), frame.Colorspace())
		}
		if frame.Pts() != ff.AVRescaleQ(int64(n), ff.AVMakeQ(1, video.FPS), stream.TimeBase()) {
			t.Fatalf("frame %d at timestamp %d", n, frame.Pts())
		}
		y, cb, cr := color.RGBToYCbCr(241, 88, 27)
		for plane, want := range []uint8{y, cb, cr} {
			got := *(*byte)(frame.Data().Get(uintptr(plane)))
			if math.Abs(float64(got)-float64(want)) > 4 {
				t.Fatalf("frame %d, plane %d: %d, want %d", n, plane, got, want)
			}
		}
		n++
		return nil
	}
	for {
		err := in.ReadPacket(packet)
		if errors.Is(err, ff.AVErrorEOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if packet.StreamIndex() == stream.Index() {
			if err := decoder.Decode(packet, check); err != nil {
				t.Fatal(err)
			}
		}
		ff.AVPacketUnref(packet)
	}
	if err := decoder.Flush(check); err != nil {
		t.Fatal(err)
	}
	if n != 4 {
		t.Fatalf("got %d pictures, want 4 including the partial final frame", n)
	}
}

func TestPreviewKeepsSpansAndStereo(t *testing.T) {
	const rate = 48000
	master := filepath.Join(t.TempDir(), "master.wav")
	samples := make([]int32, 2*rate*11)
	for i := 2 * rate; i < 11*rate; i++ {
		samples[2*i+1] = int32(1 << 30 * math.Sin(2*math.Pi*440*float64(i)/rate))
	}
	if err := media.EncodeChannels(t.Context(), master, samples, rate, 2); err != nil {
		t.Fatal(err)
	}
	clip, err := (video.Episode{Title: "Sample"}).Preview(t.Context(), master, []video.Span{{From: 45, To: 165}, {From: 210, To: 330}})
	if err != nil {
		t.Fatal(err)
	}
	if clip.Frames != 8*video.FPS || len(clip.Audio) != 8*review.PlaybackRate*4 {
		t.Fatalf("%d frames with %d PCM bytes", clip.Frames, len(clip.Audio))
	}
	for i := 0; i < len(clip.Audio); i += 4 {
		if binary.LittleEndian.Uint16(clip.Audio[i:]) != 0 {
			t.Fatal("audio leaked into silent channel")
		}
		if binary.LittleEndian.Uint16(clip.Audio[i+2:]) != 0 {
			if at := i / 4; at < review.PlaybackRate/2-100 || at > review.PlaybackRate/2+200 {
				t.Fatalf("unexpected lead-in: %d samples", i/4)
			}
			return
		}
	}
	t.Fatal("silent preview")
}
