package firstcut

import (
	"slices"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

func TestHesitationProtectsBothEdgesAndOtherVoices(t *testing.T) {
	quiet := slices.Repeat([]float64{-100}, 300)
	for _, tc := range []string{"isolated", "quiet reply", "sync shift", "breath", "late onset", "missing timing", "short track"} {
		t.Run(tc, func(t *testing.T) {
			voice, other := slices.Clone(quiet), slices.Clone(quiet)
			for i := 101; i < 153; i++ {
				voice[i] = -20
			}
			s := &review.Session{CueFrames: []*int{new(0), new(33)}, Episode: review.Episode{
				OriginFrame: 33,
				Tracks: []review.Track{
					{
						PaddingFrames: 33, OffsetMS: 1, Sound: review.Sound{DurationMS: 3000, Levels: voice},
						Words: []transcription.Word{{Text: "Um,", StartMS: new(int64(1000)), EndMS: new(int64(1510))}},
					},
					{Sound: review.Sound{DurationMS: 3000, Levels: other}},
				},
			}}
			switch tc {
			case "quiet reply":
				other[130] = -68
			case "sync shift":
				other[173] = -25
			case "breath":
				voice[98] = -52
			case "late onset":
				s.Tracks[0].Words[0].StartMS = new(int64(950))
			case "missing timing":
				s.Tracks[1].Words = []transcription.Word{{Text: "yes"}}
			case "short track":
				s.Tracks[1].Sound = review.Sound{DurationMS: 1700, Levels: other[:170]}
			}
			s.Markers = review.SpeakerMarkers(s.Tracks)
			trials := Compare(s)
			draft, decisions := Draft(s, trials)
			if len(trials) != 2 || len(decisions) != 1 || decisions[0].Method != "isolated" || decisions[0].Reason == "" {
				t.Fatalf("expected marker and isolated decisions: %+v", trials)
			}
			if tc != "isolated" {
				if len(draft.Cuts) != 0 {
					t.Fatalf("cut protected audio: %+v", trials)
				}
				return
			}
			want := review.Cut{StartFrame: 21609, EndFrame: 34398} // 980 to 1560 ms at 22,050 Hz.
			if len(draft.Cuts) != 1 || draft.Cuts[0] != want || trials[1].Method != "marker" ||
				trials[1].Start != 22050+33 || trials[1].End != 33296+33 {
				t.Fatalf("wrong isolated cut or marker control: %v, %+v", draft.Cuts, trials)
			}
		})
	}
}

func TestRepeatedSpeechKeepsEmphasisAndInterveningReply(t *testing.T) {
	voice, reply := slices.Repeat([]float64{-100}, 600), slices.Repeat([]float64{-100}, 600)
	var words []transcription.Word
	for _, attempt := range []int{50, 90, 150, 400} {
		phrase := []string{"very,"}
		if attempt >= 150 {
			phrase = []string{"I", "want", "to", "show", "you", "something"}
		}
		for i, word := range phrase {
			at := attempt + 20*i
			words = append(words, transcription.Word{Text: word, StartMS: new(int64(10 * at)), EndMS: new(int64(10*at + 200))})
			for j := at; j < at+20; j++ {
				voice[j] = -18
			}
		}
	}
	reply[330] = -40
	s := &review.Session{CueFrames: []*int{new(0), new(0)}, Episode: review.Episode{Tracks: []review.Track{
		{Sound: review.Sound{DurationMS: 6000, Levels: voice}, Words: words},
		{Sound: review.Sound{DurationMS: 6000, Levels: reply}},
	}}}
	s.Markers = review.SpeakerMarkers(s.Tracks)
	draft, all := Draft(s, Compare(s))
	var attempts []Decision
	for _, d := range all {
		if d.Kind != "Pause" {
			attempts = append(attempts, d)
		}
	}
	if len(draft.Cuts) != 0 || len(attempts) != 2 || attempts[0].Method != "immediate" ||
		attempts[0].Action != Keep || attempts[1].Method != "later" || attempts[1].End != review.Frame(2700) {
		t.Fatalf("emphasis or intervening reply exposed: %+v", all)
	}
}
