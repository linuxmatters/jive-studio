package render_test

import (
	"path/filepath"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

func TestBreakNeedsAnAudibleAnchorAndAClearSplit(t *testing.T) {
	const rate = review.PlaybackRate
	const anchor = 4 * rate
	var s review.Session
	s.Tracks = make([]review.Track, 2)
	for i := range s.Tracks {
		levels := make([]float64, 600)
		for j := range levels {
			levels[j] = -90
		}
		s.Tracks[i].Sound.Levels = levels
	}
	s.Tracks[0].Words = []transcription.Word{{StartMS: new(int64(4000)), EndMS: new(int64(4800))}}
	s.Tracks[1].Sound.Levels[349] = -30
	s.Music.Sting = &review.Clip{Rate: rate, Frames: 5 * rate, Cue: 7 * rate / 2}
	s.Music.Breaks = []review.Break{{Anchor: anchor, Track: 1}}
	arrange := func(edits ...render.Edit) (render.Arrangement, error) {
		parts, _ := render.Plan(6*rate, 2, rate, edits)
		return render.Arrange(&s, parts, rate)
	}
	s.Tracks[0].PaddingFrames = rate / 4
	if _, err := arrange(); err == nil {
		t.Error("sync moved the incoming word but the sting stayed at its old position")
	}
	s.Tracks[0].PaddingFrames = 0
	for _, speaker := range []int{-1, 0} {
		if _, err := arrange(render.Edit{Start: anchor, End: anchor + rate, Speaker: speaker}); err == nil {
			t.Errorf("break survived removal of its incoming word (speaker %d)", speaker)
		}
	}
	// A quiet reply on the other microphone has no transcript.
	levels := s.Tracks[1].Sound.Levels
	levels[399], levels[400] = -45, -45
	if _, err := arrange(); err == nil {
		t.Error("break split an untranscribed reply")
	}
	levels[399], levels[400] = -90, -90
	// Restore the word. Half a second of quiet leaves three seconds to add.
	a, err := arrange()
	if err != nil || a.Frames != 9*rate || len(a.Clips) != 1 || a.Clips[0].Output != 7*rate/2 {
		t.Fatalf("restored break: %+v, %v", a, err)
	}
}

func TestExportFoldsOrLinksStereoAtTheNativeVoiceCue(t *testing.T) {
	dir := t.TempDir()
	const peak = 1<<23 - 1
	voice := make([]int32, 2000)
	voice[0], voice[1], voice[1999] = -peak<<8, 680<<8, 144<<8
	s := recordings(t, dir, 48000, 44100, voice, make([]int32, 1837))
	s.Cuts = []review.Cut{{StartFrame: 147, EndFrame: 294}}

	clip := func(name string, channels int, samples []int32) *review.Clip {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := media.EncodeChannels(t.Context(), path, samples, 48000, channels); err != nil {
			t.Fatal(err)
		}
		c, err := review.OpenClip(t.Context(), path)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	intro := [2000]int32{
		1234 << 8, 0, 0, -2346 << 8, 3456 << 8, 3456 << 8, 4568 << 8, -4568 << 8,
		1 << 8, 0, -peak << 8, peak << 8,
		324 * 2: 680 << 8, 0, 0, 880 << 8,
	}
	s.Music.Intro = clip("intro.flac", 2, intro[:])
	s.Music.Intro.Cue = 5
	s.Music.Outro = clip("outro.wav", 1, []int32{999: 2468 << 8})

	// The 320-frame cut starts at output 325, after five native lead-in
	// frames. Only the voices ramp. The 1000-frame outro starts at 1685.
	// The voice and left music peak together. Mono cancels the music,
	// while stereo needs a gain of 8388608 / (2 * peak) on both sides.
	const frames = 2685
	mono := [frames]int32{617, -1173, 3456, 0, 1, -peak, 680, 324: 340, 440, 1684: 144, 2684: 2468}
	left := [frames]int32{617, 0, 1728, 2284, 1, -1 << 23, 340, 324: 340, 1684: 72, 2684: 1234}
	right := [frames]int32{0, -1173, 1728, -2284, 0, 0, 340, 325: 440, 1684: 72, 2684: 1234}
	for _, want := range [][][]int32{{left[:], right[:]}, {mono[:]}} {
		s.Music.Channels = len(want)
		base := filepath.Join(t.TempDir(), "master")
		if err := render.Export(t.Context(), s, base); err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{base + ".flac", base + ".wav"} {
			got, rate, err := media.DecodeChannels(t.Context(), path)
			if err != nil {
				t.Fatal(err)
			}
			if rate != 48000 || len(got) != len(want) || len(got[0]) != frames {
				t.Fatalf("%s: got %d Hz, %d channels, %d frames", path, rate, len(got), len(got[0]))
			}
			for ch, samples := range got {
				for i, sample := range samples {
					if sample*(1<<23) != float32(want[ch][i]) {
						t.Fatalf("%s channel %d frame %d: got %v, want %d", path, ch, i, sample*(1<<23), want[ch][i])
					}
				}
			}
		}
	}
}

func TestExportFinishesPaddedSpeechBeforeTheOutro(t *testing.T) {
	dir := t.TempDir()
	voice := make([]int32, 1000)
	voice[999] = 2468 << 8
	s := recordings(t, dir, 48000, 48000, make([]int32, 900), voice)
	// The padded end is 3 + 459 playback frames or 7 + 1000 native
	// frames. Converting 462 back gives 1006, one frame too early.
	s.CueFrames[0], s.OriginFrame, s.EndFrame = new(3), 3, new(462)
	outro, err := review.OpenClip(t.Context(), s.Tracks[1].File)
	if err != nil {
		t.Fatal(err)
	}
	s.Music.Outro = outro
	want := make([]int32, 2007)
	want[1006], want[2006] = 2468, 2468
	checkExport(t, s, filepath.Join(dir, "end"), 48000, want)
}
