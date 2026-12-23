package media_test

import (
	"bytes"
	"encoding/binary"
	"image"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/video"
)

// A chapter jump between keyframes must keep the audio and picture on the
// checked file and discard both the decoder preroll and final AAC padding.
func TestMovieSeekThroughOutro(t *testing.T) {
	dir := t.TempDir()
	master, movie := filepath.Join(dir, "mix.wav"), filepath.Join(dir, "show.mp4")
	const hz, rate = 48000, review.PlaybackRate
	const at = 64 * time.Second / video.FPS
	pcm := make([]int32, 9*hz/4+137)
	pcm[22*hz/10] = 1 << 30
	if err := media.Encode(t.Context(), master, pcm, hz); err != nil {
		t.Fatal(err)
	}
	if err := (video.Episode{Title: "Outro"}).Encode(t.Context(), master, movie, 1, media.Timeline{}, nil); err != nil {
		t.Fatal(err)
	}
	sound, err := os.Open(movie)
	if err != nil {
		t.Fatal(err)
	}
	defer sound.Close()
	picture, err := os.Open(movie)
	if err != nil {
		t.Fatal(err)
	}
	defer picture.Close()
	if err := os.Rename(movie, movie+".moved"); err != nil {
		t.Fatal(err)
	}
	var audio bytes.Buffer
	if err := media.DecodeMovieAudio(t.Context(), sound, at, rate, &audio); err != nil {
		t.Fatal(err)
	}
	if got, want := audio.Len()/8, media.Frames(len(pcm), hz, rate)-64*rate/video.FPS; got != want {
		t.Fatalf("got %d samples after seek, want %d", got, want)
	}
	var peak float64
	var index int
	for i := 0; i < audio.Len(); i += 8 {
		v := math.Abs(float64(math.Float32frombits(binary.LittleEndian.Uint32(audio.Bytes()[i:]))))
		if v > peak {
			peak, index = v, i/8
		}
	}
	if peak == 0 || index != rate/15 {
		t.Fatalf("outro impulse at sample %d, want %d", index, rate/15)
	}
	// The conversion to 44,100 Hz and AAC soften an impulse of 0.5 slightly.
	// A 3 dB cut for playing mono on two speakers would leave 0.31.
	if peak < 0.4 {
		t.Fatalf("mono plays at a peak of %.2f, want about 0.44", peak)
	}
	spare, frames := make(chan *image.RGBA, 1), make(chan *image.RGBA)
	spare <- image.NewRGBA(image.Rect(0, 0, 768, 432))
	done := make(chan error, 1)
	go func() {
		done <- media.DecodeMovieVideo(t.Context(), picture, at, spare, frames)
		close(frames)
	}()
	count := 0
	for frame := range frames {
		count++
		spare <- frame
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if count != 4 {
		t.Fatalf("got %d pictures, want 4 including the partial final frame", count)
	}
}
