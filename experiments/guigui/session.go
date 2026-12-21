package desktop

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/linuxmatters/jive-studio/internal/review"
)

func studioRoot() (string, error) {
	if root := os.Getenv("JIVE_STUDIO_ROOT"); filepath.IsAbs(root) {
		return root, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "jive-studio"), nil
}

func prepareEditor(ctx context.Context, paths []string, progress func(string)) (editor, error) {
	var s *review.Session
	var err error
	if len(paths) == 1 && strings.EqualFold(filepath.Ext(paths[0]), ".jive") {
		progress("Opening project")
		s, err = review.OpenProject(ctx, paths[0])
	} else {
		var root string
		root, err = studioRoot()
		if err != nil {
			return editor{}, err
		}
		s, err = review.OpenSession(ctx, root, paths, progress)
	}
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
	if err := s.CheckBounds(e.length); err != nil {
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

// Resolve on the original recording. Even after a cut, the second
// occurrence identifies the row that should offer Restore.
func (e *editor) repeatMarker(first marker) (marker, bool) {
	if e.session == nil || first.title != "Restart" {
		return marker{}, false
	}
	for j, m := range e.suggestions {
		if m == first {
			s := e.session.Markers[j]
			t := e.session.Tracks[s.Speaker]
			m.Start = markerFrame(s.RepeatStartMS, t)
			m.End = min(t.PaddingFrames+e.sourceLengths[s.Speaker], markerFrame(s.RepeatEndMS, t))
			m.row = markerRow(e.turns, m.title, m.edit)
			return m, m.row >= 0
		}
	}
	return marker{}, false
}

func (e *editor) programme() (int, int) {
	start, end := 0, e.length
	if s := e.session; s != nil && s.Synced() {
		if s.StartFrame != nil {
			start = *s.StartFrame
		}
		if s.EndFrame != nil {
			end = *s.EndFrame
		}
	}
	return start, end
}

func (e *editor) cueSample(i int) int {
	s := e.session
	if s == nil || i < 0 || i >= len(s.CueFrames) || s.CueFrames[i] == nil {
		return -1
	}
	return *s.CueFrames[i] + s.Tracks[i].PaddingFrames
}

func sampleMS(pos int) int64 { return review.Milliseconds(pos) }

func (r *studio) setCue(track int, clear bool) {
	r.setCueAt(track, clear, r.markSample(false))
}

func (r *studio) setCueAt(track int, clear bool, pos int) {
	if r.session == nil || track < 0 || track >= len(r.session.Tracks) {
		return
	}
	r.player.Pause()
	var cue *int
	if !clear {
		source := pos - r.session.Tracks[track].PaddingFrames
		if source < 0 || source >= r.sourceLengths[track] {
			r.notice = "Choose a point inside the recording"
			return
		}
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
	if err = next.CheckBounds(e.length); err != nil {
		r.notice = err.Error()
		return
	}
	if err = next.Save(); err != nil {
		r.notice = err.Error()
		return
	}
	e.generation = r.generation + 1
	e.attachSession(next)
	e.editUndo, e.editRedo = r.editUndo, r.editRedo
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
	word := r.window.start == r.window.end && (r.wordEnd != 0 || r.from != r.to)
	r.placeBoundary(start, clear, r.markSample(!start), word)
}

// Start can include a short quiet allowance before the opening word.
func (r *studio) opensProgramme(b review.Break, start int) bool {
	at := b.Anchor + r.session.OriginFrame
	return !b.Advert && (at == start || b.Track > 0 && at > start && at-start <= playbackRate/10 &&
		r.session.WordBoundaryMS(sampleMS(at), true) <= sampleMS(start))
}

func (r *studio) placeBoundary(start, clear bool, frame int, word bool) {
	if r.session == nil || (!clear && !r.session.Synced()) {
		return
	}
	next := *r.session
	var at *int
	if !clear {
		if word {
			ms := sampleMS(frame)
			if edge := next.WordBoundaryMS(ms, start); edge != ms {
				frame = min(reviewSample(edge), r.length)
			}
		}
		at = &frame
	}
	if start {
		for i, b := range next.Music.Breaks {
			if !clear && r.opensProgramme(b, frame) {
				r.notice = "Move or remove " + next.Music.BreakLabel(i) + " before setting Start here"
				return
			}
		}
		next.StartFrame = at
	} else {
		next.EndFrame = at
	}
	if err := next.CheckBounds(r.length); err != nil {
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
	if !next.Music.IsZero() {
		r.remixInPlace(r.player.Position())
	}
	r.saveCountdown = 0
	r.generation++
	r.notice = ""
}
