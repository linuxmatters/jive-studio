package desktop

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"

	"github.com/linuxmatters/jive-studio/internal/language"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

func reviewSample(ms int64) int { return review.Frame(ms) }

func markerFrame(ms int64, t review.Track) int {
	return t.PaddingFrames + reviewSample(ms-t.OffsetMS)
}

// projectReview reuses the original decoded samples when a cue moves.
// Padding is a property of the new clock, never part of the recording.
func projectReview(ctx context.Context, ep review.Episode, previous *editor) (editor, error) {
	var e editor
	tracks := make([][]int16, len(ep.Tracks))
	if len(tracks) == 0 {
		return e, fmt.Errorf("need a recording")
	}
	e.sourceLengths = make([]int, len(tracks))
	var endMS int64
	var capacity int
	for i, t := range ep.Tracks {
		if t.OffsetMS < 0 || t.Sound.DurationMS <= 0 {
			return e, fmt.Errorf("invalid review track %q", t.Name)
		}
		endMS = max(endMS, t.OffsetMS+t.Sound.DurationMS)
		// DurationMS rounds down. Reserve the last partial millisecond only
		// until the decoder gives us the exact number of frames.
		n := reviewSample(t.Sound.DurationMS) + playbackRate/1000 + 1
		if previous != nil {
			n = previous.sourceLengths[i]
		}
		capacity = max(capacity, t.PaddingFrames+n)
	}
	reuseMix := previous != nil && previous.length == capacity && len(previous.player.edits) == 0
	if previous == nil {
		if err := decodeTracks(ctx, ep.Tracks, tracks, e.sourceLengths, capacity); err != nil {
			return e, err
		}
	}
	for i, t := range ep.Tracks {
		e.presenters = append(e.presenters, t.Name)
		padding := t.PaddingFrames
		if previous != nil {
			e.sourceLengths[i] = previous.sourceLengths[i]
			src := previous.player.tracks[i]
			from := previous.session.Tracks[i].PaddingFrames
			if from == padding && capacity <= cap(src) {
				tracks[i] = src[:capacity]
			} else {
				reuseMix = false
				tracks[i] = make([]int16, capacity)
				copy(tracks[i][padding:], src[from:from+e.sourceLengths[i]])
			}
		}
		e.length = max(e.length, padding+e.sourceLengths[i])
		rows, err := e.reviewTurns(i, ep)
		if err != nil {
			return e, err
		}
		e.turns = append(e.turns, rows...)
	}
	if len(e.turns) == 0 {
		return e, locale.Error(i18n.Message{
			ID:    "no-timed-speech-found-on-these-recordings",
			Other: "no timed speech found on these recordings",
		})
	}
	for i := range tracks {
		tracks[i] = tracks[i][:e.length]
	}
	for _, m := range ep.Markers {
		from, to := int64(0), endMS
		// Overlap names a speaker but its edges come from the shared clock.
		onTrack := m.Speaker >= 0 && m.Speaker < len(tracks) && m.Kind != review.OverlapMarker
		if onTrack {
			t := ep.Tracks[m.Speaker]
			from, to = t.OffsetMS, t.OffsetMS+t.Sound.DurationMS+1
		}
		if m.StartMS < from || m.EndMS <= m.StartMS || m.EndMS > to || m.Speaker < -1 || m.Speaker >= len(tracks) {
			return e, fmt.Errorf("invalid %s marker at %d ms", m.Kind, m.StartMS)
		}
		a := edit{reviewSample(m.StartMS), min(e.length, reviewSample(m.EndMS)), m.Speaker}
		if m.Kind == review.SyncMarker && ep.OriginFrame > 0 {
			// The last real frame can round to the duration in milliseconds.
			a.Start = ep.OriginFrame
			a.End = min(e.length, max(a.Start+1, a.End))
		}
		if onTrack {
			t := ep.Tracks[m.Speaker]
			a.Start = markerFrame(m.StartMS, t)
			a.End = min(t.PaddingFrames+e.sourceLengths[m.Speaker], markerFrame(m.EndMS, t))
		}
		if a.Start >= a.End {
			return e, fmt.Errorf("empty %s marker at %d ms", m.Kind, m.StartMS)
		}
		switch m.Kind {
		case review.PauseMarker:
			e.turns = append(e.turns, turn{pauseRow, []word{{Start: a.Start, End: a.End}}})
		case review.SoundMarker:
			e.turns = append(e.turns, turn{soundRow(m.Speaker), []word{{Start: a.Start, End: a.End}}})
		}
		e.markers = append(e.markers, marker{edit: a, kind: m.Kind})
	}
	slices.SortStableFunc(e.turns, func(a, b turn) int { return cmp.Compare(a.start(), b.start()) })
	for i, m := range e.markers {
		row := markerRow(e.turns, m.kind, m.edit)
		if row < 0 && m.kind == review.SyncMarker {
			// A clap before the first word still has a waveform location.
			row = e.rowAt(m.Start)
		}
		if row < 0 {
			return e, fmt.Errorf("no turn for %s at %d ms", m.kind, ep.Markers[i].StartMS)
		}
		e.markers[i].row = row
	}
	e.reviewIndex = -1
	e.document = newDocument(ep.Language(), e.turns)
	e.contributions(nil)
	if reuseMix {
		e.player = previous.player
		return e, nil
	}
	e.player = newPlayback(tracks)
	return e, nil
}

// A decoded hour needs about 640 MB until it becomes 16-bit audio, so limit
// how many recordings decode at once. Three covers most shows in one pass.
const maxDecodes = 3

func decodeTracks(ctx context.Context, tracks []review.Track, dst [][]int16, lengths []int, capacity int) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	slots := make(chan struct{}, maxDecodes)
	var decoding sync.WaitGroup
	for i, t := range tracks {
		decoding.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			if ctx.Err() != nil {
				return
			}
			dst[i] = make([]int16, capacity)
			var err error
			if lengths[i], err = reviewAudio(ctx, t, dst[i][t.PaddingFrames:]); err != nil {
				cancel(err) // The first failure stops the other recordings.
			}
		})
	}
	decoding.Wait()
	return context.Cause(ctx)
}

func reviewAudio(ctx context.Context, t review.Track, dst []int16) (int, error) {
	pcm, err := media.Load(ctx, t.Source(), playbackRate)
	if err != nil {
		return 0, err
	}
	delta := len(pcm) - reviewSample(t.Sound.DurationMS)
	if len(pcm) > len(dst) || delta < -1 || delta > playbackRate/1000+1 {
		return 0, fmt.Errorf("review does not match the length of %s", t.File)
	}
	for i, v := range pcm {
		dst[i] = int16(math.Round(float64(max(-32768, min(32767, v*32768)))))
	}
	return len(pcm), nil
}

// A marked pause, a sound and another voice have rows of their own. A sentence that
// ran past either would show it out of order.
func interrupted(ep review.Episode, speaker int, from, to int64) bool {
	for _, m := range ep.Markers {
		if (m.Kind == review.PauseMarker || m.Kind == review.SoundMarker) && m.StartMS < to && m.EndMS > from {
			return true
		}
	}
	for i, t := range ep.Tracks {
		if i == speaker {
			continue
		}
		for _, w := range t.Words {
			if w.StartMS != nil && w.EndMS != nil && t.OffsetMS+*w.StartMS < to && t.OffsetMS+*w.EndMS > from {
				return true
			}
		}
	}
	return false
}

// Break long contributions into readable rows, without changing word positions.
// Keep a sentence together through a short hesitation.
func (e *editor) reviewTurns(speaker int, ep review.Episode) ([]turn, error) {
	t := ep.Tracks[speaker]
	var rows []turn
	var words []word
	padding := t.PaddingFrames
	code := ep.Language()
	// Two characters of Chinese or Japanese take the room of a word.
	size := 1
	if !language.Spaced(code) {
		size = 2
	}
	for index, w := range t.Words {
		if w.StartMS == nil && w.EndMS == nil {
			e.unplaced++
			continue
		}
		if w.StartMS == nil || w.EndMS == nil || *w.StartMS < 0 || *w.EndMS <= *w.StartMS || *w.EndMS > t.Sound.DurationMS+1 {
			return nil, fmt.Errorf("%s has a word without usable times, check diagnostics", t.Name)
		}
		a := padding + reviewSample(*w.StartMS)
		b := padding + min(reviewSample(*w.EndMS), e.sourceLengths[speaker])
		if a >= b {
			e.unplaced++
			continue
		}
		if n := len(words); n > 0 {
			prev := words[n-1]
			sentence := strings.ContainsAny(prev.Text, language.Stops(code))
			gap := a - prev.End
			next := t.OffsetMS + *w.StartMS
			// Anything that plays during the row can be what the next sentence answers.
			answer := sentence && n >= 7*size && interrupted(ep, speaker, t.OffsetMS+*t.Words[words[0].Source].StartMS, next)
			if gap > playbackRate*3/4 && (sentence || gap > playbackRate*3/2 || interrupted(ep, speaker, t.OffsetMS+*t.Words[prev.Source].EndMS, next)) ||
				n >= 50*size || n >= 20*size && sentence || answer || n >= 35*size && strings.ContainsAny(prev.Text, language.Clauses) {
				rows = append(rows, turn{speaker, words})
				words = nil
			}
		}
		words = append(words, word{Text: w.Text, Start: a, End: b, Source: index})
	}
	if len(words) > 0 {
		rows = append(rows, turn{speaker, words})
	}
	return rows, nil
}

func markerRow(rows []turn, kind string, a edit) int {
	best, extent := -1, 0
	for i, t := range rows {
		var match bool
		switch kind {
		case review.PauseMarker:
			match = t.Speaker == pauseRow
		case review.SoundMarker:
			match = t.Speaker == soundRow(a.Speaker)
		default:
			match = t.Speaker >= 0 && (a.Speaker < 0 || t.Speaker == a.Speaker)
		}
		if !match {
			continue
		}
		overlap := min(t.end(), a.End) - max(t.start(), a.Start)
		if overlap > extent {
			best, extent = i, overlap
		}
	}
	return best
}
