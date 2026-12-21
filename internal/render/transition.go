package render

import (
	"slices"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/review"
)

// Work from the retained speech each time. Never save a second cut whose
// position would become stale when a marker, cue or earlier edit changes.
func (a *Arrangement) transition(s *review.Session, start, end, tail, rate int, gates []float64) {
	at := func(frame int) int { return media.Frames(frame, review.PlaybackRate, rate) }
	i := len(a.Clips) - 1
	clip := &a.Clips[i]
	clip.Outgoing, clip.Incoming = clip.Anchor, clip.Anchor
	b := s.Music.Breaks[clip.Break]
	last, next := start, end
	for speaker, t := range s.Tracks {
		for _, w := range t.Words {
			if w.StartMS == nil || w.EndMS == nil {
				continue
			}
			lo := max(start, at(t.PaddingFrames+review.Frame(*w.StartMS)))
			hi := min(end, at(t.PaddingFrames+review.Frame(*w.EndMS)))
			if hi <= last || lo >= next || hi <= lo {
				continue
			}
			if _, audible, _ := a.Speech(lo, hi, speaker); !audible {
				continue
			}
			if hi <= clip.Anchor && hi > last {
				last, clip.Outgoing = hi, lo
			}
			if lo >= clip.Anchor && lo < next {
				next, clip.Incoming = lo, hi
			}
		}
	}
	if b.Advert || last == start {
		return
	}
	// The sting already uses quiet up to its cue. Only remove time before
	// it, or before the advert at a shared anchor, after any previous tail.
	if i > 0 && a.Clips[i-1].Break >= 0 && a.Clips[i-1].Anchor == clip.Anchor {
		i--
	}
	// Assess the same blocks at every output rate, including partially
	// covered blocks on microphones with a fractional sync offset.
	source := func(frame int) int { return media.Frames(frame, rate, review.PlaybackRate) }
	guard := review.Frame(150)
	var parts []Passage
	for _, p := range a.Parts {
		from := source(max(last, p.Start, p.Start+tail-p.Output))
		to := source(min(clip.Anchor, p.End, p.Start+a.Clips[i].Output-p.Output))
		p.Output -= clip.Quiet
		run := from
		// Leave the pause edit's safety margin on both sides of every
		// unidentified sound. Skip cuts shorter than a tenth of a second.
		shorten := func(stop int) {
			if stop-run < 2*guard+review.Frame(100) {
				return
			}
			left, right := at(run+guard), at(stop-guard)
			clip.Quiet += right - left
			if b.Shorten {
				before := p
				before.End, before.right = left, left
				parts = append(parts, before)
				p.Output += left - p.Start
				p.Start, p.left = right, right
			}
		}
		for pos := from; pos < to; {
			until := min(to, pos+review.Frame(10))
			for _, speaker := range p.Speakers {
				t := s.Tracks[speaker]
				lo := (pos - t.PaddingFrames) * 100 / review.PlaybackRate
				hi := ((until-t.PaddingFrames)*100 + review.PlaybackRate - 1) / review.PlaybackRate
				if pos < t.PaddingFrames || hi > len(t.Sound.Levels) || slices.Max(t.Sound.Levels[lo:hi]) > gates[speaker] {
					shorten(pos)
					clip.Review, run = true, until
					break
				}
			}
			pos = until
		}
		shorten(to)
		if b.Shorten {
			parts = append(parts, p)
		}
	}
	if !b.Shorten || clip.Quiet == 0 {
		return
	}
	a.Parts = parts
	for j := i; j < len(a.Clips); j++ {
		a.Clips[j].Output -= clip.Quiet
	}
	a.Frames -= clip.Quiet
}
