package firstcut

import (
	"testing"

	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

func pauseFixture() *review.Session {
	s := &review.Session{CueFrames: []*int{new(int), new(int), new(int)}}
	for range 3 {
		l := make([]float64, 2500)
		for i := range l {
			l[i] = -120
		}
		s.Tracks = append(s.Tracks, review.Track{Sound: review.Sound{Levels: l, DurationMS: 25000}})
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
	return s
}

func TestPausesRetainSeparateTurnAndHandoverRhythms(t *testing.T) {
	got := Compare(pauseFixture())
	if len(got) != 6 {
		t.Fatalf("expected two decisions per long gap, got %v", got)
	}
	for _, d := range got {
		left, right, margin := int64(6600), int64(8600), int64(300)
		if d.Start >= review.Frame(19000) {
			if d.Action != Review {
				t.Errorf("changed or ignored a long wait: %+v", d)
			}
			continue
		}
		if d.Start >= review.Frame(16800) {
			left, right, margin = 16800, 18800, 400
		}
		if d.Method == "fixed" {
			margin = 500
		}
		if d.Action != Apply || d.Start != review.Frame(left+margin) || d.End != review.Frame(right-margin) {
			t.Errorf("wrong middle of known quiet gap: %+v", d)
		}
	}
}

func TestPausesProtectUntimedSoundAndUncertainEdges(t *testing.T) {
	s := pauseFixture()
	// No timed words on the third microphone. The second sound starts
	// 90 ms before the fixed cut, inside the contextual one.
	l := s.Tracks[2].Sound.Levels
	l[760], l[1721], l[2100] = -65, -62, -25
	for _, d := range Compare(s) {
		if d.Action != Keep {
			t.Errorf("unlabelled sound treated as silence: %+v", d)
		}
	}
}

func TestPausesExcludePreambleAndRefuseMissingSync(t *testing.T) {
	s := pauseFixture()
	s.StartFrame, s.EndFrame = new(review.Frame(6000)), new(review.Frame(9000))
	got := Compare(s)
	if len(got) != 2 || got[0].Method != "context" || got[0].Action != Keep {
		t.Fatalf("used out-of-programme evidence: %v", got)
	}
	s.CueFrames[2] = nil
	if got := Compare(s); len(got) != 0 {
		t.Fatalf("offered shared edits without sync: %v", got)
	}
}
