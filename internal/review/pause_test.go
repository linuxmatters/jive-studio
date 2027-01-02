package review

import (
	"slices"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/transcription"
)

func pauseFixture() *Session {
	s := &Session{CueFrames: []*int{new(int), new(int), new(int)}}
	for range 3 {
		l := make([]float64, 2500)
		for i := range l {
			l[i] = -120
		}
		s.Tracks = append(s.Tracks, Track{Sound: Sound{Levels: l, DurationMS: 25000}})
	}
	word := func(speaker int, at int64) {
		tr := &s.Tracks[speaker]
		tr.Words = append(tr.Words, transcription.Word{Text: "test", StartMS: &at, EndMS: new(at + 200)})
		for i := at / 10; i < at/10+20; i++ {
			tr.Sound.Levels[i] = -20
		}
	}
	// Eight 600 ms same-speaker pauses, then a 2 s gap from 6600 to 8600.
	for i := range 9 {
		word(0, int64(i*800))
	}
	// Eight 800 ms handovers, then a 2 s gap from 16800 to 18800.
	for i := range 9 {
		word(i%2, int64(8600+i*1000))
	}
	word(1, 18800)
	word(1, 23000)
	s.Markers = sharedMarkers(s.Tracks)
	return s
}

func TestPausesRetainSeparateTurnAndHandoverRhythms(t *testing.T) {
	got := pauseFixture().PauseCuts()
	// Keep the long wait intact, leaving 600 ms in-turn and 800 ms at handover.
	want := []PauseCut{
		{Frame(6600 + 300), Frame(8600 - 300), false},
		{Frame(16800 + 400), Frame(18800 - 400), false},
		// This speaker has too few pauses to compare. Leave 400 ms.
		{Frame(19000 + 200), Frame(23000 - 200), false},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("wrong middle of known quiet gaps: got %v, want %v", got, want)
	}
}

func TestPausesProtectUntimedSoundAndUncertainEdges(t *testing.T) {
	s := pauseFixture()
	// The third microphone has no timed words. The first sound can be a breath,
	// the second is 10 ms inside the proposed cut, and the third is as loud as a word.
	l := s.Tracks[2].Sound.Levels
	l[760], l[1721], l[2100] = -40, -62, -25
	s.Markers = sharedMarkers(s.Tracks)
	if got := s.PauseCuts(); len(got) != 2 || !got[0].Faint || !got[1].Faint {
		t.Errorf("unlabelled sound treated as silence: %v", got)
	}
	// A timed reply can be too quiet to interrupt the marker.
	s.Tracks[2].Words = []transcription.Word{{Text: "no", StartMS: new(int64(7500)), EndMS: new(int64(7700))}}
	if got := s.PauseCuts(); len(got) != 1 || got[0].Start < Frame(9000) {
		t.Errorf("offered to cut a quiet reply: %v", got)
	}
	// A quiet sentence without words lasts longer than a breath.
	s = pauseFixture()
	for i := 740; i < 780; i++ {
		s.Tracks[2].Sound.Levels[i] = -40
	}
	s.Markers = sharedMarkers(s.Tracks)
	if got := s.PauseCuts(); len(got) != 2 || got[0].Start < Frame(9000) {
		t.Errorf("offered to cut a quiet sentence: %v", got)
	}
}

func TestPausesExcludePreambleAndRefuseMissingSync(t *testing.T) {
	s := pauseFixture()
	s.StartFrame, s.EndFrame = new(Frame(6000)), new(Frame(9000))
	// Too few pauses remain in the programme to know the usual one. Keep 400 ms.
	if got := s.PauseCuts(); !slices.Equal(got, []PauseCut{{Frame(6800), Frame(8400), false}}) {
		t.Fatalf("used out-of-programme evidence: %v", got)
	}
	s.StartFrame, s.EndFrame = nil, nil
	s.CueFrames[2] = nil
	if got := s.PauseCuts(); len(got) != 0 {
		t.Fatalf("offered shared edits without sync: %v", got)
	}
}

func TestOnePauseKeepsWordsAndVoices(t *testing.T) {
	s := pauseFixture()
	// "um" from 1600 to 1800, between words that end at 1000 and start at 2400.
	at := func(start, end int64) [2]int { return [2]int{Frame(start), Frame(end)} }
	for _, tc := range []struct {
		name    string
		prepare func()
		want    [2]int
	}{
		{"equal pauses", func() {}, at(1600, 2380)},
		{"a word on another microphone", func() {
			s.Tracks[2].Words = []transcription.Word{{Text: "Yes", StartMS: new(int64(2000)), EndMS: new(int64(2200))}}
		}, at(1600, 1980)},
		{"a voice without a word on another microphone", func() {
			s.Tracks[2].Words = nil
			for i := 190; i < 196; i++ {
				s.Tracks[2].Sound.Levels[i] = -30
			}
		}, at(1600, 1880)},
		{"a voice beside the cut", func() {
			for i := 181; i < 190; i++ {
				s.Tracks[2].Sound.Levels[i] = -30
			}
		}, at(1600, 1800)},
	} {
		tc.prepare()
		start, end := s.OnePause(Frame(1600), Frame(1800))
		if got := [2]int{start, end}; got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}
