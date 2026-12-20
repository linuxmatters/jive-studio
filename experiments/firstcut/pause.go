package firstcut

import (
	"fmt"
	"slices"

	"github.com/linuxmatters/jive-studio/internal/review"
)

// Cover every 10 ms block touched, even with a fractional block of padding.
func levels(t review.Track, a, b int) []float64 {
	const rate = review.PlaybackRate
	a, b = a-t.PaddingFrames, b-t.PaddingFrames
	from, to := a*100/rate, (b*100+rate-1)/rate
	if a < 0 || a >= b || to > len(t.Sound.Levels) || b > review.Frame(t.Sound.DurationMS) {
		return nil
	}
	return t.Sound.Levels[from:to]
}

func pauses(s *review.Session) []Decision {
	type span struct{ start, end, speaker int }
	lo, hi := bounds(s)
	var words []span
	for i, t := range s.Tracks {
		for _, w := range t.Words {
			if w.StartMS == nil || w.EndMS == nil {
				continue
			}
			a := max(lo, t.PaddingFrames+review.Frame(*w.StartMS))
			b := min(hi, t.PaddingFrames+review.Frame(*w.EndMS))
			if a < b {
				words = append(words, span{a, b, i})
			}
		}
	}
	slices.SortStableFunc(words, func(a, b span) int { return a.start - b.start })

	audible := func(i, a, b int) bool {
		l := levels(s.Tracks[i], a, b)
		return len(l) > 0 && slices.Max(l) >= -35
	}
	quiet := func(a, b int, limit float64) bool {
		for _, t := range s.Tracks {
			l := levels(t, a, b)
			if len(l) == 0 || !(slices.Max(l) < limit) {
				return false
			}
		}
		return true
	}

	// Take the union before measuring gaps. A short interjection can finish
	// while a longer word is still in progress on another microphone.
	samples := make(map[int][]int)
	type candidate struct {
		span
		clear bool
	}
	var gaps []candidate
	var last span
	for _, w := range words {
		length := w.start - last.end
		if last.end != 0 && length >= review.Frame(200) {
			g := span{last.end, w.start, last.speaker}
			if last.speaker != w.speaker {
				g.speaker = -1
			}
			clear := audible(last.speaker, max(last.start, last.end-review.Frame(400)), last.end) &&
				audible(w.speaker, w.start, min(w.end, w.start+review.Frame(400))) &&
				quiet(g.start+review.Frame(50), g.end-review.Frame(50), -50)
			if clear && length <= review.Frame(3000) {
				samples[g.speaker] = append(samples[g.speaker], length)
			}
			if length > review.Frame(1000) {
				gaps = append(gaps, candidate{g, clear})
			}
		}
		if w.end > last.end {
			last = w
		}
	}
	for _, durations := range samples {
		slices.Sort(durations)
	}

	var decisions []Decision
	for _, g := range gaps {
		group := fmt.Sprintf("voice %d", g.speaker+1)
		if g.speaker == -1 {
			group = "handover"
		}
		durations := samples[g.speaker]
		for _, method := range []string{"fixed", "context"} {
			d := Decision{Kind: "Pause", Method: method, Action: Keep, Start: g.start, End: g.end, Speaker: -1}
			remain, threshold := review.Frame(1000), review.Frame(1000)
			if method == "context" && len(durations) >= 8 {
				q1, q3 := durations[len(durations)/4], durations[3*len(durations)/4]
				remain = max(review.Frame(400), q3)
				threshold = q3 + 3*(q3-q1)/2
			}
			switch {
			case !g.clear:
				d.Reason = "sound or missing evidence in word gap"
			case g.end-g.start > review.Frame(3000):
				d.Action, d.Reason = Review, "possible deliberate wait"
			case method == "context" && len(durations) < 8:
				d.Reason = "too few comparable pauses"
			case g.end-g.start <= threshold:
				d.Reason = "within usual range"
			default:
				d.Start += remain / 2
				d.End -= remain - remain/2
				// Leave 60 ms clear even if a microphone moves by 90 ms.
				if quiet(d.Start-review.Frame(150), d.End+review.Frame(150), -70) {
					d.Action, d.Reason = Apply, fmt.Sprintf("quiet middle, retain %d ms", review.Milliseconds(remain))
				} else {
					d.Reason = "sound in middle or edge margin"
				}
			}
			d.Reason = group + ": " + d.Reason
			decisions = append(decisions, d)
		}
	}
	return decisions
}
