// Package render builds the shared playback and export timeline.
package render

import (
	"cmp"
	"slices"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/review"
)

// Edit removes [Start, End) from one speaker, or all tracks for Speaker -1.
type Edit struct {
	Start, End, Speaker int
}

// Passage retains the same audible speakers throughout a source interval.
type Passage struct {
	Start, End, Output int
	Speakers           []int
	left, right, ramp  int   // Limits of the continuous run, including through mutes.
	voices             []run // Limits that mutes set on each track.
}

type run struct{ left, right int }

// Gain ramps every voice beside a cut, but beside a mute only the voice
// that stops or returns.
func (p Passage) Gain(src, speaker int) float64 {
	voice := p.voices[speaker]
	distance := min(p.ramp+1, src-max(p.left, voice.left)+1, min(p.right, voice.right)-src)
	return float64(distance) / float64(p.ramp+1)
}

// Plan uses absolute frame positions at rate Hz. The final empty passage
// maps the end of playback to the source end, even after a trailing cut.
func Plan(n, tracks, rate int, edits []Edit) ([]Passage, int) {
	type edge struct {
		at, speaker, delta int
	}
	edges := make([]edge, 0, 2*len(edits)+1)
	for _, e := range edits {
		start, end := max(0, e.Start), min(n, e.End)
		if start < end && e.Speaker >= -1 && e.Speaker < tracks {
			edges = append(edges, edge{start, e.Speaker, 1}, edge{end, e.Speaker, -1})
		}
	}
	slices.SortFunc(edges, func(a, b edge) int { return cmp.Compare(a.at, b.at) })
	edges = append(edges, edge{at: n})

	// Count overlaps so ending one cut or mute cannot undo another.
	// Index zero counts shared cuts. The remaining indices count mutes.
	active := make([]int, tracks+1)
	// The shortest fade in a trial of 694 joins that left no click. It lasts
	// 2.5 ms at every rate.
	ramp := media.Frames(110, review.PlaybackRate, rate)
	var parts []Passage
	start, output := 0, 0
	for _, e := range edges {
		if start < e.at && active[0] == 0 {
			part := Passage{Start: start, End: e.at, Output: output, ramp: ramp, voices: make([]run, tracks)}
			for i := range tracks {
				if active[i+1] == 0 {
					part.Speakers = append(part.Speakers, i)
				}
			}
			parts = append(parts, part)
			output += e.at - start
		}
		active[e.speaker+1] += e.delta
		start = e.at
	}
	// A mute can split a ramp. Only a jump in source time starts a new
	// run for every voice. Extend the outer edges so one-sided trims have no ramp.
	for i := 0; i < len(parts); {
		j := i + 1
		for j < len(parts) && parts[j-1].End == parts[j].Start {
			j++
		}
		left, right := parts[i].Start, parts[j-1].End
		if i == 0 {
			left -= ramp
		}
		if j == len(parts) {
			right += ramp
		}
		for ; i < j; i++ {
			parts[i].left, parts[i].right = left, right
		}
	}
	for speaker := range tracks {
		for i := range parts {
			left := parts[i].Start - ramp
			if i > 0 && parts[i-1].End == parts[i].Start {
				left = parts[i].Start
				if slices.Contains(parts[i-1].Speakers, speaker) {
					left = parts[i-1].voices[speaker].left
				}
			}
			parts[i].voices[speaker].left = left
		}
		for i := len(parts) - 1; i >= 0; i-- {
			right := parts[i].End + ramp
			if i < len(parts)-1 && parts[i].End == parts[i+1].Start {
				right = parts[i].End
				if slices.Contains(parts[i+1].Speakers, speaker) {
					right = parts[i+1].voices[speaker].right
				}
			}
			parts[i].voices[speaker].right = right
		}
	}
	parts = append(parts, Passage{Start: n, End: n, Output: output})
	return parts, output
}

// Speech returns the first audible output frame, whether any of the
// source range survives and whether it survives in one piece.
// A mute on another microphone can split a word into several passages.
func (a Arrangement) Speech(start, end, speaker int) (output int, audible, whole bool) {
	frames := 0
	for _, p := range a.Parts {
		if p.Start >= end {
			break
		}
		if p.End <= start || !slices.Contains(p.Speakers, speaker) {
			continue
		}
		from, to := max(start, p.Start), min(end, p.End)
		at := p.Output + from - p.Start
		if frames == 0 {
			output = at
		} else if output+frames != at {
			return output, true, false
		}
		frames += to - from
	}
	return output, frames > 0, frames > 0 && frames == end-start
}
