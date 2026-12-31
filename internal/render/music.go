package render

import (
	"context"
	"errors"
	"math"
	"slices"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// Placement relates the clip's first output frame to its source anchor.
// Break is the project index, or -1 for the intro and -2 for the outro.
type Placement struct {
	Clip                  *review.Clip
	Output, Anchor, Break int
	Outgoing, Incoming    int // Retained word edges in source frames for Preview.
	Quiet                 int // Removable frames before this transition.
	Retained              int // Frames kept after the outgoing word, before the advert or sting.
	Review                bool
	Lost                  []int // Speakers heard in a closed gap. A reply may be missing from the transcript.
	LostAt                int   // Source frame of the first such sound.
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
		a.wordContext(s, start, end, rate)
	}
	previous, marker, tail := start, start, a.clipEnd(rate)
	protected := start
	var gates []float64
	var issues []error
	for pos, i := range order {
		b := m.Breaks[i]
		frame := s.OriginFrame + b.Anchor
		anchor := at(frame)
		// Protect a retained marker without reserving any lead-in for it.
		if anchor > marker {
			tail = max(a.clipEnd(rate), a.output(marker))
			protected = marker
			marker = anchor
		}
		clip := b.EffectiveClip(m)
		if clip == nil {
			continue
		}
		if !b.MatchesWord(s) {
			issues = append(issues, m.BreakError(i, locale.Error(i18n.Message{
				ID:          "sync-changed-choose-again",
				Description: "The incoming word is the first word after a marker.",
				Other:       "sync changed, choose the incoming word again",
			})))
			continue
		}
		speakers := a.speakersAt(anchor)
		if anchor < start || anchor >= end || len(speakers) == 0 {
			issues = append(issues, m.BreakError(i, locale.Error(i18n.Message{
				ID:          "restore-incoming-or-move",
				Description: "The incoming passage is the speech after a marker.",
				Other:       "restore the incoming passage or move the marker",
			})))
			continue
		}
		joined := b.Join
		if b.Advert && pos+1 < len(order) {
			next := m.Breaks[order[pos+1]]
			joined = next.Anchor == b.Anchor && next.Join && next.EffectiveClip(m) != nil
		}
		if joined && b.Track != 0 && !slices.Contains(speakers, b.Track-1) {
			issues = append(issues, m.BreakError(i, locale.Error(restoreMuted)))
			continue
		}
		if gates == nil && (!b.Advert || joined) {
			for _, t := range s.Tracks {
				gates = append(gates, t.QuietGate(media.Frames(start, rate, review.PlaybackRate), media.Frames(end, rate, review.PlaybackRate)))
			}
		}
		var splitGates []float64
		if joined {
			splitGates = gates
		}
		quiet, err := quietBefore(s, frame, speakers, splitGates)
		if err != nil {
			issues = append(issues, m.BreakError(i, err))
			continue
		}
		switch {
		case b.Advert:
			// A short cut can bring the advert into the previous sting's
			// fade. Let that finish, then play the advert alone in full.
			at := a.output(anchor)
			begin := max(at, a.clipEnd(rate))
			a.Clips = append(a.Clips, Placement{Clip: clip, Output: begin, Anchor: anchor, Break: i})
			a.delay(anchor, begin-at+media.Frames(clip.Frames, clip.Rate, rate))
		case b.Join:
			// Make room for the whole lead-in independently of the outgoing
			// gap. A shared advert has already delayed the incoming anchor.
			a.delay(anchor, max(0, a.clipEnd(rate)-a.output(anchor)))
			a.insert(clip, i, anchor, anchor, anchor, rate)
			if protected > start {
				tail = max(tail, a.output(protected)+at(1))
			}
		default:
			a.insert(clip, i, anchor, anchor, max(previous, at(quiet)), rate)
		}
		a.transition(s, start, end, tail, rate, gates)
		previous = anchor
	}
	if len(issues) != 0 {
		return Arrangement{}, errors.Join(issues...)
	}
	tail = a.output(end)
	if m.Outro != nil {
		a.Clips = append(a.Clips, Placement{Clip: m.Outro, Output: tail, Anchor: end, Break: -2})
		a.wordContext(s, start, end, rate)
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
	cue := media.Frames(c.VoiceEntry(), c.Rate, rate)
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
func quietBefore(s *review.Session, anchor int, speakers []int, splitGates []float64) (int, error) {
	quiet := 0
	for i, t := range s.Tracks {
		if splitGates != nil && !slices.Contains(speakers, i) {
			continue // A muted microphone cannot straddle the split.
		}
		local := anchor - t.PaddingFrames
		levels := t.Sound.Levels
		if local < 0 || local*100 >= len(levels)*review.PlaybackRate {
			return 0, locale.Error(i18n.Message{
				ID:    "move-the-break-inside-the-analysed-audio",
				Other: "move the break inside the analysed audio",
			})
		}
		onset := false
		for _, w := range t.Words {
			if w.StartMS == nil {
				continue
			}
			if start := review.Frame(*w.StartMS); start >= local {
				onset = start == local
				if onset && !slices.Contains(speakers, i) {
					return 0, locale.Error(restoreMuted)
				}
				break
			}
			if w.EndMS == nil {
				continue
			}
			end := review.Frame(*w.EndMS)
			if end > local {
				return 0, locale.Error(clearOfSpeech)
			}
			quiet = max(quiet, t.PaddingFrames+end)
		}
		// The block containing an off-grid incoming onset can contain both
		// quiet and speech. Check the complete blocks on either side.
		gate := -50.0
		if splitGates != nil && !onset {
			// Do not bisect a quiet, unlabelled reply that the join
			// would have kept intact on either side of the split.
			gate = splitGates[i]
		}
		before := local * 100 / review.PlaybackRate
		after := before
		if review.Frame(int64(before)*10) < local {
			if !onset && levels[before] >= gate {
				return 0, locale.Error(clearOfSpeech)
			}
			after++
		}
		if before > 0 && after < len(levels) && levels[before-1] >= gate && levels[after] >= gate {
			return 0, locale.Error(clearOfSpeech)
		}
		j := before
		for j > 0 && levels[j-1] < gate {
			j--
		}
		quiet = max(quiet, t.PaddingFrames+review.Frame(int64(j)*10))
	}
	return quiet, nil
}

// LoadMusic keeps the two sides separate even for mono audition. It sets
// each clip below the speech, but plays adverts as supplied.
func LoadMusic(ctx context.Context, s *review.Session, placements []Placement, rate int) ([][][]float32, error) {
	result := make([][][]float32, len(placements))
	advert := func(p Placement) bool { return p.Break >= 0 && s.Music.Breaks[p.Break].Advert }
	speech := s.SpeechPower()
	for i, p := range placements {
		c := p.Clip
		for j, old := range placements[:i] {
			if old.Clip.SHA256 == c.SHA256 && advert(old) == advert(p) {
				result[i] = result[j]
				break
			}
		}
		if result[i] != nil {
			continue
		}
		samples, hz, err := c.Decode(ctx)
		if err != nil {
			return nil, err
		}
		if hz != c.Rate || len(samples) != c.Channels || len(samples[0]) != c.Frames {
			return nil, locale.Error(i18n.Message{
				ID:          "music-format-changed",
				Description: "Name is a clip.",
				Other:       "music format changed: {{.Name}}",
			}, locale.With{"Name": c.Title})
		}
		if !advert(p) {
			levelMusic(samples, hz, speech)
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

// Music sits this far below the speech, measured over its loudest three
// seconds. Clips and voices that are both near -16 LUFS then play about 2 LU
// apart.
const musicBelowSpeech = 1.0 // dB. Keep the decimal point: 1/10 is zero.

// levelMusic applies one gain to the whole clip and never turns it up.
func levelMusic(samples [][]float32, rate int, speech float64) {
	window := min(3*rate, len(samples[0]))
	var sum, loudest float64
	for i := range samples[0] {
		for _, x := range samples {
			sum += float64(x[i]) * float64(x[i])
			if i >= window {
				sum -= float64(x[i-window]) * float64(x[i-window])
			}
		}
		loudest = max(loudest, sum)
	}
	loudest /= float64(window * len(samples))
	target := speech * math.Pow(10, -musicBelowSpeech/10)
	if speech == 0 || loudest <= target {
		return
	}
	gain := float32(math.Sqrt(target / loudest))
	for _, x := range samples {
		for i := range x {
			x[i] *= gain
		}
	}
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

var restoreMuted = i18n.Message{ID: "restore-the-muted-word-or-move-the-break", Other: "restore the muted word or move the break"}

var clearOfSpeech = i18n.Message{ID: "move-the-break-clear-of-speech", Other: "move the break clear of speech"}
