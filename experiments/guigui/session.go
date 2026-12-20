package main

import (
	"context"
	"path/filepath"

	"github.com/linuxmatters/jive-studio/internal/review"
)

func prepareEditor(ctx context.Context, paths []string, progress func(string)) (editor, error) {
	root, err := filepath.Abs("../..")
	if err != nil {
		return editor{}, err
	}
	s, err := review.OpenSession(ctx, root, paths, progress)
	if err != nil {
		return editor{}, err
	}
	progress("Preparing waveforms")
	e, err := projectReview(ctx, s.Episode, nil)
	if err != nil {
		return editor{}, err
	}
	if err := s.CheckRecordings(ctx); err != nil {
		return editor{}, err
	}
	e.attachSession(s)
	return e, nil
}

// Install the session palette on the UI thread when preparation completes.
func (e *editor) initPresenters() {
	names = e.presenters
	palette := [...]uint32{0x6edcc7, 0xf2b577, 0xb8a0ff, 0x78b9ff, 0xff93ac, 0xc0dc82}
	for len(voices) < len(names) {
		voices = append(voices, rgb(palette[len(voices)%len(palette)]))
	}
}

func (e *editor) secondOccurrence(i int) (int, int) {
	if e.session == nil || i < 0 || i >= len(e.markers) || e.markers[i].title != "Restart" {
		return 0, 0
	}
	for j, m := range e.suggestions {
		if m == e.markers[i] {
			s := e.session.Markers[j]
			start, end := reviewSample(s.RepeatStartMS), reviewSample(s.RepeatEndMS)
			if e.player.OutputTime(start) < e.player.OutputTime(end) {
				return start, end
			}
			break
		}
	}
	return 0, 0
}

func (e *editor) programme() (int, int) {
	start, end := 0, e.length
	if s := e.session; s != nil && s.Synced() {
		if s.StartMS != nil {
			start = reviewSample(*s.StartMS)
		}
		if s.EndMS != nil {
			end = reviewSample(*s.EndMS)
		}
	}
	return start, end
}

func (e *editor) cueSample(i int) int {
	s := e.session
	if s == nil || i < 0 || i >= len(s.Cues) || s.Cues[i] == nil {
		return -1
	}
	return reviewSample(*s.Cues[i] + s.Tracks[i].OffsetMS)
}

func sampleMS(pos int) int64 { return (int64(pos)*1000 + playbackRate/2) / playbackRate }

func (r *studio) setCue(track int, clear bool) {
	if r.session == nil || track < 0 || track >= len(r.session.Tracks) {
		return
	}
	r.player.Pause()
	pos := r.markSample(false)
	var cue *int64
	if !clear {
		source := sampleMS(pos) - r.session.Tracks[track].OffsetMS
		cue = &source
	}
	next, err := r.session.WithCue(track, cue)
	if err != nil {
		r.notice = err.Error()
		return
	}
	e, err := projectReview(context.Background(), next.Episode, &r.editor)
	if err != nil {
		r.notice = err.Error()
		return
	}
	if err = next.Save(); err != nil {
		r.notice = err.Error()
		return
	}
	e.generation = r.generation + 1
	e.attachSession(next)
	e.cutUndo, e.cutRedo = r.cutUndo, r.cutRedo
	if !clear {
		pos = e.cueSample(track)
	}
	pos = min(pos, e.length)
	e.selectTime(pos, pos, track)
	r.editor = e
	r.now = pos
	r.playing = false
	if !clear && next.Synced() {
		r.jumpToCue(track)
	}
}

func (r *studio) setBoundary(start, clear bool) {
	if r.session == nil || (!clear && !r.session.Synced()) {
		return
	}
	next := *r.session
	var at *int64
	if !clear {
		ms := sampleMS(r.markSample(!start))
		if r.window.start == r.window.end && (r.wordEnd != 0 || r.from != r.to) {
			ms = next.WordBoundaryMS(ms, start)
		}
		if !start {
			// The decoder leaves room for the final partial millisecond.
			ms = min(ms, next.DurationMS())
		}
		at = &ms
	}
	if start {
		next.StartMS = at
	} else {
		next.EndMS = at
	}
	if err := next.CheckBounds(); err != nil {
		r.notice = err.Error()
		return
	}
	if err := next.Save(); err != nil {
		r.notice = err.Error()
		return
	}
	r.player.Pause()
	r.endPreview()
	r.session = &next
	r.generation++
	r.notice = ""
}
