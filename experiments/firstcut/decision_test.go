package firstcut

import (
	"slices"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

func TestDraftProtectsEarlierChoicesOnTheSourceClock(t *testing.T) {
	s := &review.Session{
		Episode: review.Episode{
			OriginFrame: review.Frame(1000),
			Tracks: []review.Track{
				{PaddingFrames: review.Frame(500), Words: []transcription.Word{
					{Text: "Um", StartMS: new(int64(4500)), EndMS: new(int64(5000))},
				}},
				{},
			},
		},
		CueFrames:   []*int{new(review.Frame(500)), new(review.Frame(1000))},
		EndFrame:    new(review.Frame(9000)),
		Corrections: []review.Correction{{Track: 0, Word: 0, Text: "Mum"}},
	}
	mute := review.Cut{StartFrame: review.Frame(2000), EndFrame: review.Frame(2500), MuteTrack: 2}
	s.Cuts = []review.Cut{mute}
	var trials []Decision
	for _, at := range []int64{3000, 5000, 7000, 7400} {
		trials = append(trials, Decision{
			Method: "isolated", Kind: "Hesitation", Action: Apply,
			Start: review.Frame(at), End: review.Frame(at + 500),
		})
	}
	draft, _ := Draft(s, trials)
	want := []review.Cut{mute, {StartFrame: review.Frame(6000), EndFrame: review.Frame(6500)}}
	if !slices.Equal(draft.Cuts, want) || len(s.Cuts) != 1 || s.Cuts[0] != mute ||
		!slices.Equal(draft.Corrections, s.Corrections) {
		t.Fatalf("an automatic decision conflicted with an earlier choice: %v", draft.Cuts)
	}
}
