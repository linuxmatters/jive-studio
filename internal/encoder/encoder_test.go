package encoder_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
	"unsafe"

	ff "github.com/linuxmatters/ffmpeg-statigo"
	"github.com/linuxmatters/ffmpeg-statigo/av"
	"github.com/linuxmatters/jive-studio/internal/encoder"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/mediatest"
)

func TestStereoDeliveryPreservesLeftOnlySignal(t *testing.T) {
	dir := t.TempDir()
	master := filepath.Join(dir, "master.wav")
	pcm := make([]int32, 2*48137)
	for i := range len(pcm) / 2 {
		pcm[2*i] = int32(1 << 30 * math.Sin(2*math.Pi*440*float64(i)/48000))
	}
	if err := media.EncodeChannels(t.Context(), master, pcm, 48000, 2); err != nil {
		t.Fatal(err)
	}
	var art bytes.Buffer
	if err := png.Encode(&art, image.NewRGBA(image.Rect(0, 0, 32, 32))); err != nil {
		t.Fatal(err)
	}
	metadata := encoder.Metadata{
		Show: "Garden Chat", Comment: "https://example.org", Artwork: art.Bytes(),
		Number: "67", Title: "Panache, for men", Date: "2025-10-21",
	}
	for _, ext := range []string{".mp3", ".m4a", ".opus"} {
		path := filepath.Join(dir, "episode"+ext)
		duration, err := encoder.Encode(t.Context(), master, path, 2, 48000, len(pcm)/2, metadata, media.Timeline{}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if ext == ".mp3" && (duration < time.Second || duration > 1100*time.Millisecond) {
			t.Fatalf("MP3 duration %v", duration)
		}
		audio, rate := mediatest.Decode(t, path)
		if len(audio) != 2 {
			t.Fatalf("%s: got %d channels, want stereo", ext, len(audio))
		}
		wantRate, padding := 44100, 1
		switch ext {
		case ".opus":
			wantRate = 48000
		case ".m4a":
			padding = 1023 // The last AAC packet can decode to a full 1024 samples.
		}
		want := media.Frames(len(pcm)/2, 48000, wantRate)
		checkDelivery(t, path, metadata.Artwork, want)
		if rate != wantRate || len(audio[0]) < want || len(audio[0]) > want+padding {
			t.Errorf("%s: decoded %d samples at %d Hz, want %d at %d Hz plus at most %d padding", ext, len(audio[0]), rate, want, wantRate, padding)
		}
		var left, right float64
		for i := range audio[0] {
			left += math.Abs(float64(audio[0][i]))
			right += math.Abs(float64(audio[1][i]))
		}
		if mean := left / float64(len(audio[0])); mean < 0.28 || mean > 0.35 || right > left/10 {
			t.Fatalf("%s: left-only signal lost, left %g right %g", ext, left, right)
		}
	}
}

func checkDelivery(t *testing.T, path string, cover []byte, frames int) {
	t.Helper()
	input, err := av.Open("file:" + path)
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	audio, err := input.BestStream(ff.AVMediaTypeAudio)
	if err != nil {
		t.Fatal(err)
	}
	ext := filepath.Ext(path)
	tags := input.Raw().Metadata()
	switch ext {
	case ".opus":
		tags = audio.Metadata()
		if input.NbStreams() != 1 || audio.Codecpar().CodecId() != ff.AVCodecIdOpus {
			t.Fatal("expected an audio-only Opus stream")
		}
	case ".m4a":
		if audio.Codecpar().CodecId() != ff.AVCodecIdAac || audio.Codecpar().Profile() != ff.AVProfileAacLow {
			t.Fatal("expected AAC-LC in M4A")
		}
		if got := ff.AVRescaleQ(audio.Duration(), audio.TimeBase(), ff.AVMakeQ(1, 44100)); got != int64(frames) {
			t.Errorf("M4A duration %d samples, want %d", got, frames)
		}
	case ".mp3":
		if audio.Codecpar().CodecId() != ff.AVCodecIdMp3 || audio.Codecpar().BitRate() != 192000 {
			t.Fatal("expected 192 kb/s stereo MP3")
		}
	}
	for key, value := range map[string]string{
		"title": "67: Panache, for men", "artist": "Garden Chat", "album": "Garden Chat",
		"date": "2025-10-21", "comment": "https://example.org", "track": "67",
	} {
		tag := ff.AVDictGet(tags, ff.GlobalCStr(key), nil, 0)
		if tag == nil || tag.Value().String() != value {
			t.Errorf("%s: expected %s = %q", ext, key, value)
		}
	}
	if ext != ".opus" {
		picture, err := input.BestStream(ff.AVMediaTypeVideo)
		if err != nil {
			t.Fatal(err)
		}
		packet := picture.AttachedPic()
		if picture.Disposition()&ff.AVDispositionAttachedPic == 0 || !bytes.Equal(unsafe.Slice((*byte)(packet.Data()), packet.Size()), cover) {
			t.Errorf("%s: attached cover does not match the profile", ext)
		}
	}
}

func TestCancelledEncodeRemovesOnlyItsOwnOutput(t *testing.T) {
	dir := t.TempDir()
	master, output := filepath.Join(dir, "master.wav"), filepath.Join(dir, "episode.mp3")
	if err := media.Encode(t.Context(), master, make([]int32, 44100), 44100); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	_, err := encoder.Encode(ctx, master, output, 1, 44100, 44100, encoder.Metadata{}, media.Timeline{}, func(media.Progress) { cancel() })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if _, err := os.Stat(output); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("cancelled encode left a partial file: %v", err)
	}
	if err := os.WriteFile(output, []byte("previous export"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = encoder.Encode(t.Context(), master, output, 1, 44100, 44100, encoder.Metadata{}, media.Timeline{}, nil)
	if !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected collision, got %v", err)
	}
	if data, err := os.ReadFile(output); err != nil || string(data) != "previous export" {
		t.Fatalf("overwrote existing export: %q, %v", data, err)
	}
}
