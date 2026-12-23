package render

import (
	"slices"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/review"
)

// Set the preview bounds for the most recent placement and return the
// outgoing word end. A long pause can put either word outside the clip.
func (a *Arrangement) wordContext(s *review.Session, start, end, rate int) int {
	at := func(frame int) int { return media.Frames(frame, review.PlaybackRate, rate) }
	clip := &a.Clips[len(a.Clips)-1]
	joined := clip.Break >= 0 && s.Music.Breaks[clip.Break].Join
	clip.Outgoing, clip.Incoming = clip.Anchor, clip.Anchor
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
			_, audible, whole := a.Speech(lo, hi, speaker)
			if !audible {
				continue
			}
			// Older mixes counted a partly muted word in full. Only a new
			// join can move to the last retained frame of that word.
			if joined && !whole {
				for j := len(a.Parts) - 1; j >= 0; j-- {
					p := a.Parts[j]
					if p.Start < hi && slices.Contains(p.Speakers, speaker) {
						hi = min(hi, p.End)
						break
					}
				}
			}
			if hi <= clip.Anchor && hi > last {
				last, clip.Outgoing = hi, lo
			}
			if lo >= clip.Anchor && lo < next {
				next, clip.Incoming = lo, hi
			}
		}
	}
	return last
}

// Work from the retained speech each time. Never save a second cut whose
// position would become stale when a marker, cue or earlier edit changes.
func (a *Arrangement) transition(s *review.Session, start, end, tail, rate int, gates []float64) {
	last := a.wordContext(s, start, end, rate)
	i := len(a.Clips) - 1
	clip := &a.Clips[i]
	b := s.Music.Breaks[clip.Break]
	if b.Advert {
		return
	}
	// The first clip may be an advert. Move both together, without
	// subtracting any part of a previous tail or the advert itself.
	if i > 0 && a.Clips[i-1].Break >= 0 && a.Clips[i-1].Anchor == clip.Anchor {
		i--
	}
	clip.Retained = max(0, a.Clips[i].Output-a.output(last))
	if last == start {
		clip.Review = true // No timed outgoing speech establishes an end.
		return
	}
	// Assess the same blocks at every output rate, including partially
	// covered blocks on microphones with a fractional sync offset.
	at := func(frame int) int { return media.Frames(frame, review.PlaybackRate, rate) }
	source := func(frame int) int { return media.Frames(frame, rate, review.PlaybackRate) }
	guard := review.Frame(150)
	apply := b.Join || b.Shorten
	var parts []Passage
	for j, p := range a.Parts {
		earliest := max(last, p.Start, p.Start+tail-p.Output)
		from := source(earliest)
		to := source(min(clip.Anchor, p.End, p.Start+a.Clips[i].Output-p.Output))
		p.Output -= clip.Quiet
		run := from
		remove := func(left, right int) {
			if right <= left {
				return
			}
			clip.Quiet += right - left
			if apply {
				if left > p.Start {
					before := p
					before.End, before.right = left, left
					parts = append(parts, before)
				}
				p.Output += left - p.Start
				p.Start, p.left = right, right
			}
		}
		// A join can run right up to established boundaries. Keep the
		// safety margin around unidentified sounds. Older shortened mixes
		// also kept margins at both word edges and ignored small reductions.
		shorten := func(stop int) {
			left, right := at(run+guard), at(stop-guard)
			if b.Join {
				if run == from {
					left = max(at(run), earliest)
				}
				if stop == to {
					right = min(at(stop), p.End, clip.Anchor)
				}
			} else if stop-run < 2*guard+review.Frame(100) {
				return
			}
			remove(left, right)
		}
		if b.Close {
			// The marker says that the segment is over, which is better
			// evidence than any threshold. Keep a short tail after the last
			// word, or longer if it is still sounding when its timing ends.
			left := max(earliest, last+at(guard))
			ending := left == last+at(guard)
			for pos := source(left); pos < to; {
				until := min(to, pos+review.Frame(10))
				heard := loud(s, p.Speakers, pos, until, gates)
				ending = ending && len(heard) > 0
				if ending {
					left = at(until)
				} else if len(heard) > 0 {
					if len(clip.Lost) == 0 {
						clip.LostAt = at(pos)
					}
					for _, speaker := range heard {
						if !slices.Contains(clip.Lost, speaker) {
							clip.Lost = append(clip.Lost, speaker)
						}
					}
				}
				pos = until
			}
			remove(left, min(at(to), p.End, clip.Anchor))
		} else {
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
		}
		if apply && (p.Start < p.End || j == len(a.Parts)-1) {
			parts = append(parts, p)
		}
	}
	if !apply || clip.Quiet == 0 {
		return
	}
	clip.Retained -= clip.Quiet
	a.Parts = parts
	for j := i; j < len(a.Clips); j++ {
		a.Clips[j].Output -= clip.Quiet
	}
	a.Frames -= clip.Quiet
}

// Loud lists the speakers with sound that could be speech, 30 dB above
// their quiet gate. That leaves out most breaths and handling noise.
func loud(s *review.Session, speakers []int, from, to int, gates []float64) []int {
	var heard []int
	for _, i := range speakers {
		t := s.Tracks[i]
		lo := max(0, (from-t.PaddingFrames)*100/review.PlaybackRate)
		hi := min(len(t.Sound.Levels), ((to-t.PaddingFrames)*100+review.PlaybackRate-1)/review.PlaybackRate)
		if lo < hi && slices.Max(t.Sound.Levels[lo:hi]) > gates[i]+30 {
			heard = append(heard, i)
		}
	}
	return heard
}
