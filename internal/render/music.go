package render

import (
	"context"
	"fmt"
	"slices"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/review"
)

// Placement relates the clip's first output frame to its source anchor.
// Break is the project index, or -1 for the intro and -2 for the outro.
type Placement struct {
	Clip                  *review.Clip
	Output, Anchor, Break int
	Outgoing, Incoming    int // Retained word edges in source frames for Preview.
	Quiet                 int // Removable frames before this transition, applied only with Shorten.
	Review                bool
}

type Arrangement struct {
	Parts  []Passage
	Frames int
	Clips  []Placement
}

func MusicRate(m review.Music) int {
	rate := 0
	for _, c := range []*review.Clip{m.Intro, m.Outro} {
		if c != nil {
			rate = max(rate, c.Rate)
		}
	}
	for _, b := range m.Breaks {
		if c := b.EffectiveClip(m); c != nil {
			rate = max(rate, c.Rate)
		}
	}
	return rate
}

// Arrange inserts time between retained passages, never into the recordings.
// The desktop passes the entire conversation, the exporter only the programme.
// Gaps in the output clock contain music alone. Preserve the speech ramps.
func Arrange(s *review.Session, parts []Passage, rate int) (Arrangement, error) {
	last := parts[len(parts)-1]
	a := Arrangement{Parts: parts, Frames: last.Output}
	m := s.Music
	if m.Intro == nil && m.Outro == nil && len(m.Breaks) == 0 {
		return a, nil
	}
	at := func(frame int) int { return media.Frames(frame, review.PlaybackRate, rate) }
	start, end := 0, last.Start
	if s.StartFrame != nil {
		start = at(*s.StartFrame)
	}
	if s.EndFrame != nil {
		end = min(end, at(*s.EndFrame))
	}
	order, err := m.CheckedBreakOrder()
	if err != nil {
		return Arrangement{}, err
	}
	if m.Intro != nil {
		entry := start
		// Set start from text can preserve up to 100 ms before the first word.
		first := end
		for _, t := range s.Tracks {
			for _, w := range t.Words {
				if w.StartMS == nil {
					continue
				}
				pos := at(t.PaddingFrames + review.Frame(*w.StartMS))
				if pos >= start {
					first = min(first, pos)
					break
				}
			}
		}
		if first < end && first-start <= rate/10 {
			entry = first
		}
		a.insert(m.Intro, -1, start, entry, start, rate)
	}
	previous, marker, tail := start, start, a.clipEnd(rate)
	var gates []float64
	for _, i := range order {
		b := m.Breaks[i]
		frame := s.OriginFrame + b.Anchor
		anchor := at(frame)
		// Protect a retained marker without reserving any lead-in for it.
		if anchor > marker {
			tail = max(a.clipEnd(rate), a.output(marker))
			marker = anchor
		}
		clip := b.EffectiveClip(m)
		if clip == nil {
			continue
		}
		if !b.MatchesWord(s) {
			return Arrangement{}, fmt.Errorf("%s: sync changed, choose the incoming word again", m.BreakLabel(i))
		}
		speakers := a.speakersAt(anchor)
		if anchor < start || anchor >= end || len(speakers) == 0 {
			return Arrangement{}, fmt.Errorf("%s: restore the incoming passage or move the marker", m.BreakLabel(i))
		}
		quiet, err := quietBefore(s, frame, speakers)
		if err != nil {
			return Arrangement{}, fmt.Errorf("%s: %w", m.BreakLabel(i), err)
		}
		if b.Advert {
			// A short cut can bring the advert into the previous sting's
			// fade. Let that finish, then play the advert alone in full.
			at := a.output(anchor)
			begin := max(at, a.clipEnd(rate))
			a.Clips = append(a.Clips, Placement{Clip: clip, Output: begin, Anchor: anchor, Break: i})
			a.delay(anchor, begin-at+media.Frames(clip.Frames, clip.Rate, rate))
		} else {
			a.insert(clip, i, anchor, anchor, max(previous, at(quiet)), rate)
		}
		if gates == nil && !b.Advert {
			for _, t := range s.Tracks {
				gates = append(gates, t.QuietGate(media.Frames(start, rate, review.PlaybackRate), media.Frames(end, rate, review.PlaybackRate)))
			}
		}
		a.transition(s, start, end, tail, rate, gates)
		previous = anchor
	}
	tail = a.output(end)
	if m.Outro != nil {
		a.Clips = append(a.Clips, Placement{Clip: m.Outro, Output: tail, Anchor: end, Break: -2})
	}
	a.delay(end, max(0, a.clipEnd(rate)-tail))
	return a, nil
}

func (a Arrangement) clipEnd(rate int) int {
	finish := 0
	for _, p := range a.Clips {
		finish = max(finish, p.Output+media.Frames(p.Clip.Frames, p.Clip.Rate, rate))
	}
	return finish
}

func (a Arrangement) speakersAt(frame int) []int {
	for _, p := range a.Parts {
		if p.Start > frame {
			break
		}
		if frame < p.End {
			return p.Speakers
		}
	}
	return nil
}

func (a Arrangement) output(frame int) int {
	for _, p := range a.Parts {
		if frame < p.End {
			return p.Output + max(0, frame-p.Start)
		}
	}
	return a.Frames
}

func (a *Arrangement) insert(c *review.Clip, index, split, anchor, quiet, rate int) {
	cue := media.Frames(c.Cue, c.Rate, rate)
	voice := a.output(anchor)
	gap := max(0, voice-a.output(quiet))
	extra := max(0, cue-gap)
	a.Clips = append(a.Clips, Placement{Clip: c, Output: voice + extra - cue, Anchor: anchor, Break: index})
	a.delay(split, extra)
}

func (a *Arrangement) delay(split, extra int) {
	if extra == 0 {
		return
	}
	next := make([]Passage, 0, len(a.Parts)+1)
	for _, p := range a.Parts {
		if p.Start < split && split < p.End {
			left := p
			left.End = split
			next = append(next, left)
			p.Output += split - p.Start
			p.Start = split
		}
		if p.Start >= split {
			p.Output += extra
		}
		next = append(next, p)
	}
	a.Frames += extra
	a.Parts = next
}

// Count only measured quiet immediately before the incoming passage. A
// recogniser can miss a whole reply, so test sound across the split too.
func quietBefore(s *review.Session, anchor int, speakers []int) (int, error) {
	quiet := 0
	for i, t := range s.Tracks {
		local := anchor - t.PaddingFrames
		levels := t.Sound.Levels
		if local < 0 || local*100 >= len(levels)*review.PlaybackRate {
			return 0, fmt.Errorf("move the break inside the analysed audio")
		}
		onset := false
		for _, w := range t.Words {
			if w.StartMS == nil {
				continue
			}
			if start := review.Frame(*w.StartMS); start >= local {
				onset = start == local
				if onset && !slices.Contains(speakers, i) {
					return 0, fmt.Errorf("restore the muted word or move the break")
				}
				break
			}
			if w.EndMS == nil {
				continue
			}
			end := review.Frame(*w.EndMS)
			if end > local {
				return 0, fmt.Errorf("move the break clear of speech")
			}
			quiet = max(quiet, t.PaddingFrames+end)
		}
		// The block containing an off-grid incoming onset can contain both
		// quiet and speech. Check the complete blocks on either side.
		const gate = -50
		before := local * 100 / review.PlaybackRate
		after := before
		if review.Frame(int64(before)*10) < local {
			if !onset && levels[before] >= gate {
				return 0, fmt.Errorf("move the break clear of speech")
			}
			after++
		}
		if before > 0 && after < len(levels) && levels[before-1] >= gate && levels[after] >= gate {
			return 0, fmt.Errorf("move the break clear of speech")
		}
		j := before
		for j > 0 && levels[j-1] < gate {
			j--
		}
		quiet = max(quiet, t.PaddingFrames+review.Frame(int64(j)*10))
	}
	return quiet, nil
}

// LoadMusic keeps the two sides separate even for mono audition.
func LoadMusic(ctx context.Context, placements []Placement, rate int) ([][][]float32, error) {
	result := make([][][]float32, len(placements))
	for i, p := range placements {
		c := p.Clip
		for j, old := range placements[:i] {
			if *old.Clip == *c {
				result[i] = result[j]
				break
			}
		}
		if result[i] != nil {
			continue
		}
		samples, hz, err := media.DecodeChannels(ctx, c.File)
		if err != nil {
			return nil, err
		}
		if hz != c.Rate || len(samples) != c.Channels || len(samples[0]) != c.Frames {
			return nil, fmt.Errorf("music format changed: %s", c.File)
		}
		for ch, x := range samples {
			samples[ch], err = media.Resample(ctx, x, hz, rate)
			if err != nil {
				return nil, err
			}
		}
		result[i] = samples
	}
	return result, nil
}

// AddMusic folds only the music down for mono. The centred speech is
// already present once. Gain and final rounding follow the complete sum.
func AddMusic(voice float64, placements []Placement, music [][][]float32, frame, channels int) (float64, float64) {
	left, right := voice, voice
	for i, p := range placements {
		j := frame - p.Output
		if j < 0 || j >= len(music[i][0]) {
			continue
		}
		l, r := float64(music[i][0][j]), float64(music[i][len(music[i])-1][j])
		if channels == 1 {
			l = (l + r) / 2
			r = l
		}
		left += l
		right += r
	}
	return left, right
}
