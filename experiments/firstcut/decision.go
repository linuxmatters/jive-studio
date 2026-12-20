// Package firstcut compares reversible edits without changing the manual editor.
package firstcut

import (
	"cmp"
	"slices"

	"github.com/linuxmatters/jive-studio/internal/review"
)

// Decision uses absolute 22,050 Hz frames on the aligned source clock.
// Speaker identifies the event (-1 for a shared pause). MuteTrack is
// one-based for a mute, zero for a shared cut.
type Decision struct {
	Kind, Method, Action, Reason   string
	Start, End, Speaker, MuteTrack int
}

const (
	Apply  = "apply"
	Review = "review"
	Keep   = "keep"
)

// Compare returns independent trials, including controls that must not be
// applied together. Without a common clock no edit is safe to propose.
func Compare(s *review.Session) []Decision {
	if !s.Synced() {
		return nil
	}
	all := append(pauses(s), speech(s)...)
	slices.SortStableFunc(all, func(a, b Decision) int { return cmp.Compare(a.Start, b.Start) })
	return all
}

// Draft leaves the source session alone. A project contains only ordinary
// edit decisions, so reopening or restoring one never runs the policy.
func Draft(s *review.Session, trials []Decision) (review.Session, []Decision) {
	out := *s
	out.Cuts = slices.Clone(s.Cuts)
	if !s.Synced() {
		return out, nil
	}
	lo, hi := bounds(s)
	var decisions []Decision
	for _, d := range trials {
		if d.Method == "fixed" || d.Method == "marker" {
			continue
		}
		if d.Action == Apply {
			switch {
			case d.Method != "context" && d.Method != "isolated":
				d.Action, d.Reason = Keep, "comparison only"
			case d.Start < lo || d.End > hi || d.Start >= d.End:
				d.Action, d.Reason = Keep, "outside programme"
			case conflicts(&out, d):
				d.Action, d.Reason = Keep, "near an edit or a corrected word"
			default:
				out.Cuts = append(out.Cuts, review.Cut{
					StartFrame: d.Start - s.OriginFrame, EndFrame: d.End - s.OriginFrame,
					MuteTrack: d.MuteTrack,
				})
			}
		}
		decisions = append(decisions, d)
	}
	return out, decisions
}

func conflicts(s *review.Session, d Decision) bool {
	// Leave 100 ms around existing decisions. Two individually safe cuts
	// must not consume the same quiet margin or override a manual choice.
	const margin = review.PlaybackRate / 10
	near := func(a, b int) bool { return a < d.End+margin && b > d.Start-margin }
	for _, c := range s.Cuts {
		if near(c.StartFrame+s.OriginFrame, c.EndFrame+s.OriginFrame) {
			return true
		}
	}
	for _, c := range s.Corrections {
		t := s.Tracks[c.Track]
		w := t.Words[c.Word]
		if near(t.PaddingFrames+review.Frame(*w.StartMS), t.PaddingFrames+review.Frame(*w.EndMS)) {
			return true
		}
	}
	return false
}

func bounds(s *review.Session) (int, int) {
	lo, hi := 0, 0
	for _, t := range s.Tracks {
		hi = max(hi, t.PaddingFrames+review.Frame(t.Sound.DurationMS))
	}
	if s.StartFrame != nil {
		lo = *s.StartFrame
	}
	if s.EndFrame != nil {
		hi = *s.EndFrame
	}
	return lo, hi
}
