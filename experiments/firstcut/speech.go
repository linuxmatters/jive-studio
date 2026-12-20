package firstcut

import (
	"fmt"
	"slices"

	"github.com/linuxmatters/jive-studio/internal/review"
)

func speech(s *review.Session) []Decision {
	lo, hi := bounds(s)
	var trials []Decision
	for _, m := range s.Markers {
		if m.Kind != "Hesitation" && m.Kind != "Repetition" && m.Kind != "Restart" {
			continue
		}
		t := s.Tracks[m.Speaker]
		d := Decision{
			Kind: m.Kind, Speaker: m.Speaker, Action: Keep,
			Start: t.PaddingFrames + review.Frame(m.StartMS-t.OffsetMS),
			End:   t.PaddingFrames + review.Frame(m.EndMS-t.OffsetMS),
		}
		if d.Start < lo || d.End > hi {
			continue
		}
		if m.Kind == "Hesitation" {
			control := d
			control.Method, control.Action, control.Reason = "marker", Apply, "exact marker without protection"
			trials = append(trials, control)
			d.Method = "isolated"
			isolate(s, m, &d)
		} else {
			compareAttempts(s, m, &d)
		}
		trials = append(trials, d)
	}
	return trials
}

// Check the entire passage, including both attempts for a repeated phrase.
func competingVoice(s *review.Session, speaker, start, end int) string {
	start -= review.Frame(90)
	end += review.Frame(90)
	for i, t := range s.Tracks {
		if i == speaker {
			continue
		}
		for _, w := range t.Words {
			if w.StartMS == nil || w.EndMS == nil ||
				t.PaddingFrames+review.Frame(*w.StartMS) < end && t.PaddingFrames+review.Frame(*w.EndMS) > start {
				return fmt.Sprintf("word or missing timing on microphone %d", i+1)
			}
		}
		l := levels(t, start, end)
		if len(l) == 0 {
			return fmt.Sprintf("missing sound evidence on microphone %d", i+1)
		}
		if peak := slices.Max(l); !(peak < -70) {
			return fmt.Sprintf("microphone %d reaches %.1f dBFS within the sync margin", i+1, peak)
		}
	}
	return ""
}

func isolate(s *review.Session, m review.Marker, d *Decision) {
	t := s.Tracks[m.Speaker]
	a, b := m.StartMS-t.OffsetMS, m.EndMS-t.OffsetMS
	lo, hi := bounds(s)
	const guard = 140 // 40 ms of timing uncertainty plus 100 ms of quiet.
	left, right := d.Start-review.Frame(guard), d.End+review.Frame(guard)
	if left < lo || right > hi || a < guard || b+guard > t.Sound.DurationMS {
		d.Reason = "incomplete edge evidence"
		return
	}
	if d.Reason = competingVoice(s, m.Speaker, left, right); d.Reason != "" {
		return
	}
	found := false
	for _, w := range t.Words {
		if w.StartMS == nil || w.EndMS == nil {
			d.Reason = "missing word timing"
			return
		}
		if !found && *w.StartMS == a && *w.EndMS == b {
			found = true
		} else if *w.StartMS < b+guard && *w.EndMS > a-guard {
			d.Reason = "another word near the hesitation"
			return
		}
	}
	// Require one uninterrupted island. Do not bridge a quiet block to
	// absorb a nearby breath, or follow a syllable beyond the timing limit.
	from, to := (a-guard)/10, (b+guard+9)/10
	if !found || to > int64(len(t.Sound.Levels)) {
		d.Reason = "missing hesitation or sound evidence"
		return
	}
	first, last := to, from
	for j := from; j < to; j++ {
		if t.Sound.Levels[j] >= -60 {
			first, last = min(first, j), j+1
		}
	}
	if last-first < 40 || first*10 < a-40 || first*10 > a+40 || last*10 < b-40 || last*10 > b+40 ||
		slices.Min(t.Sound.Levels[first:last]) < -60 {
		d.Reason = "sound is split or does not follow the word edges"
		return
	}
	d.Start = t.PaddingFrames + review.Frame(first*10-30)
	d.End = t.PaddingFrames + review.Frame(last*10+30)
	d.Action, d.Reason = Apply, fmt.Sprintf("one %d ms sound, quiet on both sides and no competing voice", (last-first)*10)
}

func compareAttempts(s *review.Session, m review.Marker, d *Decision) {
	t := s.Tracks[m.Speaker]
	d.Method = "immediate"
	if m.Kind == "Restart" {
		d.Method = "later"
	}
	// SpeakerMarkers already requires matching words with sound support.
	// Only restarts carry the second range. Immediate copies are adjacent.
	first, next, second := -1, -1, -1
	for i, w := range t.Words {
		if w.StartMS == nil || w.EndMS == nil {
			continue
		}
		if *w.StartMS+t.OffsetMS == m.StartMS {
			first = i
		}
		if *w.EndMS+t.OffsetMS == m.EndMS {
			next = i + 1
		}
		if *w.StartMS+t.OffsetMS == m.RepeatStartMS {
			second = i
		}
	}
	if m.Kind == "Repetition" {
		second = next
	}
	n := next - first
	if first < 0 || n <= 0 || second < next || second+n > len(t.Words) {
		d.Reason = "uncertain second occurrence"
		return
	}
	for _, w := range t.Words[second : second+n] {
		if w.StartMS == nil || w.EndMS == nil {
			d.Reason = "missing timing in second occurrence"
			return
		}
	}
	start, end := *t.Words[second].StartMS, *t.Words[second+n-1].EndMS
	gap := start + t.OffsetMS - m.EndMS
	evidence := fmt.Sprintf("match length %d, second %d to %d ms, gap %d ms: ", n, start+t.OffsetMS, end+t.OffsetMS, gap)
	if gap < 0 || end <= start || m.Kind == "Repetition" && gap > 450 ||
		m.Kind == "Restart" && (gap < 1000 || end+t.OffsetMS != m.RepeatEndMS) {
		d.Reason = evidence + "uncertain timing"
		return
	}
	_, hi := bounds(s)
	stop := t.PaddingFrames + review.Frame(end)
	if stop > hi {
		d.Reason = evidence + "second occurrence outside programme"
		return
	}
	if m.Kind == "Restart" && n >= 6 {
		d.Action = Review
	}
	conflict := competingVoice(s, m.Speaker, d.Start, stop)
	between := levels(t, d.End, t.PaddingFrames+review.Frame(start))
	switch {
	case conflict != "":
		d.Reason = evidence + conflict
	case second != next:
		d.Reason = evidence + "intervening words"
	case n < 3:
		d.Reason = evidence + "possible emphasis"
	case gap < 100 || len(between) == 0 || !(slices.Max(between) < -60):
		d.Reason = evidence + "no clear separation"
	default:
		d.Action, d.Reason = Review, evidence+"compare both attempts before choosing"
	}
}
