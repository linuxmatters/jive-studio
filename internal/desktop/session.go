package desktop

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/transcription"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

func isProject(paths []string) bool {
	return len(paths) == 1 && strings.EqualFold(filepath.Ext(paths[0]), ".jive")
}

func openProject(ctx context.Context, path string) (editor, error) {
	s, err := review.OpenProject(ctx, path)
	if err != nil {
		return editor{}, err
	}
	return finish(ctx, s)
}

// createProject starts from the choices that the producer confirmed.
func createProject(ctx context.Context, in review.Import, profileID string, progress func(review.Progress)) (editor, error) {
	root, err := transcription.StudioRoot()
	if err != nil {
		return editor{}, err
	}
	if profileID != "" {
		if in.Profile, err = profile.Load(ctx, profileID); err != nil {
			return editor{}, err
		}
	}
	if err := errors.Join(profile.Remember(profileID), transcription.RememberLanguage(root, in.Language)); err != nil {
		return editor{}, err
	}
	loadFace(in.Language)
	var last review.Progress
	s, err := review.OpenSession(ctx, root, in, func(p review.Progress) {
		last = p
		progress(p)
	})
	if err != nil {
		return editor{}, err
	}
	last.Stage = preparingEditor
	progress(last)
	return finish(ctx, s)
}

func finish(ctx context.Context, s *review.Session) (editor, error) {
	loadFace(s.Language())
	e, err := prepareSession(ctx, s)
	if err != nil {
		return editor{}, errors.Join(err, s.Close()) // The producer can try again.
	}
	return e, nil
}

func prepareSession(ctx context.Context, s *review.Session) (editor, error) {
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

// Resolve on the original recording. Even after a cut, the second
// occurrence identifies the row that should offer Restore.
func (e *editor) repeatMarker(first marker) (marker, bool) {
	if first.kind != review.RestartMarker {
		return marker{}, false // A close repetition has no second marker.
	}
	return e.secondOccurrence(first)
}

func (e *editor) secondOccurrence(first marker) (marker, bool) {
	if e.session == nil {
		return marker{}, false
	}
	for j, m := range e.suggestions {
		if m == first {
			s := e.session.Markers[j]
			if s.RepeatEndMS == 0 {
				return marker{}, false
			}
			t := e.session.Tracks[s.Speaker]
			m.Start = markerFrame(s.RepeatStartMS, t)
			m.End = min(t.PaddingFrames+e.sourceLengths[s.Speaker], markerFrame(s.RepeatEndMS, t))
			m.row = markerRow(e.turns, m.kind, m.edit)
			return m, m.row >= 0
		}
	}
	return marker{}, false
}

func (e *editor) programme() (int, int) {
	return programmeBounds(e.session, e.length)
}

func programmeBounds(s *review.Session, length int) (int, int) {
	start, end := 0, length
	if s != nil && s.Synced() {
		if s.StartFrame != nil {
			start = *s.StartFrame
		}
		if s.EndFrame != nil {
			end = *s.EndFrame
		}
	}
	return start, end
}

// The sync point of a microphone, or -1 if it is unset. A solo recording has
// no sync point to show or move.
func (e *editor) cueSample(i int) int {
	s := e.session
	if s == nil || s.Solo() || i < 0 || i >= len(s.CueFrames) || s.CueFrames[i] == nil {
		return -1
	}
	return *s.CueFrames[i] + s.Tracks[i].PaddingFrames
}

func sampleMS(pos int) int64 { return review.Milliseconds(pos) }

func (r *studio) renamePresenter(track int, name string) bool {
	next, err := r.session.Rename(track, name)
	if err == nil {
		err = next.Save()
	}
	if err != nil {
		r.notice = err.Error()
		return false
	}
	r.session = next
	r.presenters[track] = next.Tracks[track].Name
	r.generation++
	r.notice = ""
	return true
}

// The same rule as the automatic sync, so that choosing the same word again
// never makes the alignment worse.
func (r *studio) setCueAtWord(track, start int) {
	t := r.session.Tracks[track]
	onset := review.SyncOnset(sampleMS(start-t.PaddingFrames), t.Sound.Levels)
	if onset != 0 {
		start = t.PaddingFrames + reviewSample(onset)
	}
	r.setCueAt(track, false, start)
	if onset == 0 && r.notice == "" {
		r.notice = locale.Say(i18n.Message{
			ID:    "this-word-has-no-clear-start-drag-the",
			Other: "This word has no clear start. Drag the sync handle to where the voice gets loud",
		})
	}
}

func (r *studio) setCueAt(track int, clear bool, pos int) {
	if r.session == nil || track < 0 || track >= len(r.session.Tracks) {
		return
	}
	r.notice = ""
	prior := r.decisions()
	d := prior
	d.cues = slices.Clone(d.cues)
	d.cues[track] = nil
	if !clear {
		source := pos - r.session.Tracks[track].PaddingFrames
		if source < 0 || source >= r.sourceLengths[track] {
			r.notice = locale.Say(i18n.Message{
				ID:    "choose-a-point-inside-the-recording",
				Other: "Choose a point inside the recording",
			})
			return
		}
		d.cues[track] = &source
	}
	if slices.EqualFunc(prior.cues, d.cues, sameFrame) {
		r.jumpToCue(track)
	} else if r.saveDecisions(d, pos) {
		r.editUndo, r.editRedo = append(r.editUndo, prior), nil
	}
}

// Start can include a short quiet allowance before the opening word.
func (r *studio) opensProgramme(b review.Break, start int) bool {
	at := b.Anchor + r.session.OriginFrame
	return !b.Advert && (at == start || b.Track > 0 && at > start && at-start <= playbackRate/10 &&
		r.session.WordBoundaryMS(sampleMS(at), true) <= sampleMS(start))
}

func (r *studio) placeBoundary(start, clear bool, frame int) {
	if r.session == nil || (!clear && !r.session.Synced()) {
		return
	}
	s, prior := r.session, r.decisions()
	next := prior
	var at *int
	if !clear {
		ms := sampleMS(frame)
		if edge := s.WordBoundaryMS(ms, start); edge != ms {
			frame = min(reviewSample(edge), r.length)
		}
		at = new(frame - s.OriginFrame)
	}
	if start {
		for i, b := range s.Music.Breaks {
			if !clear && r.opensProgramme(b, frame) {
				r.notice = locale.Say(i18n.Message{
					ID:          "move-before-start",
					Description: "Marker is a name such as Segment 2 or Ad break 1.",
					Other:       "Move or remove {{.Marker}} before setting Start here",
				}, locale.With{"Marker": s.Music.BreakLabel(i)})
				return
			}
		}
		next.start = at
	} else {
		next.end = at
	}
	r.player.Pause()
	r.endPreview()
	if r.saveDecisions(next, r.player.Position()) {
		r.editUndo, r.editRedo = append(r.editUndo, prior), nil
		r.generation++
		r.notice = ""
	}
}
