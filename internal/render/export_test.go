package render_test

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
)

func recordings(t *testing.T, dir string, rateA, rateB int, a, b []int32) *review.Session {
	t.Helper()
	s := &review.Session{CueFrames: []*int{new(int), new(int)}}
	for i, name := range []string{"first.wav", "second.flac"} {
		path := filepath.Join(dir, name)
		x := [][]int32{a, b}[i]
		rate := []int{rateA, rateB}[i]
		if err := media.Encode(t.Context(), path, x, rate); err != nil {
			t.Fatal(err)
		}
		s.Tracks = append(s.Tracks, review.Track{
			Name: name, File: path,
			Sound: review.Sound{DurationMS: int64(len(x) * 1000 / rate), Levels: make([]float64, (len(x)*100+rate-1)/rate)},
		})
	}
	return s
}

func checkExport(t *testing.T, s *review.Session, base string, rate int, want []int32) {
	t.Helper()
	if err := render.Export(t.Context(), s, base); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{base + ".flac", base + ".wav"} {
		if info, err := os.Stat(path); err != nil || info.Mode().Perm()&0o077 != 0 {
			t.Fatalf("expected a private file at %s: %v", path, err)
		}
		got, hz, err := media.Decode(t.Context(), path)
		if err != nil {
			t.Fatal(err)
		}
		if hz != rate || len(got) != len(want) {
			t.Fatalf("%s: got %d samples at %d Hz, want %d at %d Hz", path, len(got), hz, len(want), rate)
		}
		for i, v := range got {
			if v != float32(want[i])/(1<<23) {
				t.Fatalf("%s: sample %d is %v, want %d", path, i, v*(1<<23), want[i])
			}
		}
	}
}

func TestExportKeepsAbsoluteBoundariesAcrossReopenAndRestore(t *testing.T) {
	dir := t.TempDir()
	a, b := make([]int32, 487000), make([]int32, 487000)
	for i := 900; i < 485000; i++ {
		a[i] = int32(i%8191*191-500000) << 8
		b[i] = int32(i%127*311+300000) << 8
	}
	s := recordings(t, dir, 48000, 48000, a, b)
	s.CueFrames, s.OriginFrame = []*int{new(551), new(304)}, 551
	s.StartFrame, s.EndFrame = new(177), new(223337)
	s.Cuts = []review.Cut{
		{StartFrame: 49000 - 551, EndFrame: 49003 - 551},
		{StartFrame: 49003 - 551, EndFrame: 49006 - 551},
		{StartFrame: 221328 - 551, EndFrame: 221334 - 551},
		{StartFrame: 49007 - 551, EndFrame: 68267 - 551, MuteTrack: 2},
	}
	// At 48 kHz the cues fall at 1199 and 662, not 538 samples apart.
	// Splice the known retained slices, then attenuate beside each splice.
	expected := func(muted bool) []int32 {
		sum := make([]int32, len(a))
		for i := range a {
			sum[i] = a[i] >> 8
			if i >= 537 && (!muted || i < 106682 || i >= 148608) {
				sum[i] += b[i-537] >> 8
			}
		}
		want := slices.Concat(sum[385:106667], sum[106680:481802], sum[481816:486176])
		for _, join := range []int{106667 - 385, 481802 - 385 - 13} {
			for d := 1; d <= 24; d++ {
				for _, i := range []int{join - d, join + d - 1} {
					want[i] = int32(math.Round(float64(want[i]) * float64(d) / 25))
				}
			}
		}
		return want
	}
	want := expected(true)
	checkExport(t, s, filepath.Join(dir, "edited"), 48000, want)
	project := filepath.Join(dir, "trial.jive")
	if err := s.SaveProject(t.Context(), project); err != nil {
		t.Fatal(err)
	}
	s, err := review.OpenProject(t.Context(), project)
	if err != nil {
		t.Fatal(err)
	}
	checkExport(t, s, filepath.Join(dir, "reopened"), 48000, want)
	s.Cuts = s.Cuts[:3]
	checkExport(t, s, filepath.Join(dir, "restored"), 48000, expected(false))
}

func TestExportMapsVisibleEndToLastDecodedSample(t *testing.T) {
	dir := t.TempDir()
	a := make([]int32, 1000)
	a[999] = 1234 << 8
	s := recordings(t, dir, 48000, 48000, a, make([]int32, 900))
	// Playback has 459 frames. Converting that count back gives only 999.
	s.EndFrame = new(459)
	want := make([]int32, 1000)
	want[999] = 1234
	checkExport(t, s, filepath.Join(dir, "end"), 48000, want)
	s.EndFrame = nil
	s.Cuts = []review.Cut{{StartFrame: 147, EndFrame: 459}}
	checkExport(t, s, filepath.Join(dir, "cut"), 48000, want[:320])

	// The same microphone now ends before its resampled neighbour.
	s = recordings(t, t.TempDir(), 48000, 44100, a, make([]int32, 1470))
	s.Cuts = []review.Cut{{StartFrame: 147, EndFrame: 459, MuteTrack: 1}}
	checkExport(t, s, filepath.Join(dir, "mute"), 48000, make([]int32, 1600))
}

func TestExportScalesWholeMixWithoutClippingOrPaddingTheTail(t *testing.T) {
	dir := t.TempDir()
	a, b := make([]int32, 44237), make([]int32, 44100)
	a[0], b[0] = -1<<31, -1<<31
	a[1], b[1] = (1<<23-1)<<8, (1<<23-1)<<8
	a[44236] = 2468 << 8
	s := recordings(t, dir, 44100, 44100, a, b)
	want := make([]int32, 44237)
	want[0], want[1], want[44236] = -1<<23, 1<<23-1, 1234
	checkExport(t, s, filepath.Join(dir, "mix"), 44100, want)
}

func TestExportNeverReplacesARecordingOrLeavesItsPartner(t *testing.T) {
	dir := t.TempDir()
	s := recordings(t, dir, 44100, 44100, make([]int32, 4410), make([]int32, 4410))
	if err := s.SaveProject(t.Context(), filepath.Join(dir, "trial.jive")); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(dir, "first")
	if err := render.Export(t.Context(), s, base); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected a destination conflict, got %v", err)
	}
	if err := s.CheckRecordings(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(base + ".flac"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a failed export left a FLAC behind")
	}
}
