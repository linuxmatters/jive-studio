package review

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// Edits is the part of a project that changes after preparation.
type edits struct {
	CueFrames            []*int
	OriginFrame          int
	StartFrame, EndFrame *int
	FrameCuts            []Cut        `json:",omitempty"`
	Kept                 []Cut        `json:",omitempty"`
	Ignored              []Ignored    `json:",omitempty"`
	Corrections          []Correction `json:",omitempty"`
	Music                Music        `json:",omitzero"`
	Publication          *Publication `json:",omitempty"`
}

func (s *Session) edits() edits {
	return edits{
		CueFrames: s.CueFrames, OriginFrame: s.OriginFrame, StartFrame: s.StartFrame, EndFrame: s.EndFrame,
		FrameCuts: s.Cuts, Kept: s.Kept, Ignored: s.Ignored, Corrections: s.Corrections,
		Music: s.Music, Publication: s.Publication,
	}
}

// ProjectPath is empty while the session uses the local preparation cache.
func (s *Session) ProjectPath() string {
	if s.store == nil || s.dir != "" {
		return ""
	}
	return s.store.path
}

// RecordingPath is where an original recording was before the first save. A
// saved project no longer reads it, but an export must not replace it.
func (s *Session) RecordingPath(track int) string {
	file := s.Tracks[track].File
	if path := s.ProjectPath(); path != "" {
		return filepath.Join(filepath.Dir(path), file)
	}
	return file
}

// Close releases the project for another Studio.
func (s *Session) Close() error {
	if s.store == nil {
		return nil
	}
	return s.store.close()
}

// Save writes edits to the project, or to the local preparation cache.
func (s *Session) Save() error {
	if s.store == nil {
		return errors.New("no project to save")
	}
	if err := s.check(); err != nil {
		return err
	}
	return s.store.save(context.Background(), s)
}

// SaveProject copies the recordings, clips and profile into a new project.
// Later saves go there. The preparation cache keeps only the transcripts, so
// that a new import does not bring back edits from before this save.
func (s *Session) SaveProject(ctx context.Context, path string) error {
	path, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if !strings.EqualFold(filepath.Ext(path), ".jive") {
		return locale.Error(i18n.Message{ID: "choose-a-jive-project-file", Other: "choose a .jive project file"})
	}
	if saved := s.ProjectPath(); saved != "" {
		if path != saved {
			return locale.Error(i18n.Message{ID: "already-saved-as", Other: "already saved as {{.File}}"}, locale.With{"File": saved})
		}
		return s.Save()
	}
	next := *s
	next.recordingHashes, err = s.checkedHashes(ctx)
	if err != nil {
		return err
	}
	if err := next.check(); err != nil {
		return err
	}
	hashes, err := next.create(ctx, path, true)
	if err != nil {
		return err
	}
	st, err := openStore(ctx, path)
	if err != nil {
		return err
	}
	st.profile = s.profileRef()
	next.Tracks = slices.Clone(s.Tracks)
	for i := range next.Tracks {
		t := &next.Tracks[i]
		t.File = filepath.Base(t.File)
		t.audio = asset{db: st.db, hash: hashes[i], label: t.File}
	}
	next.store, next.dir, next.speech = st, "", s.SpeechPower()
	if s.store != nil {
		_ = s.store.close() // The project now holds everything.
	}
	if s.dir != "" {
		_ = os.Remove(filepath.Join(s.dir, preparedName))
	}
	*s = next
	return nil
}

// ReuseMusic reads only the reusable roles. The other episode can be open in
// another Studio.
func ReuseMusic(ctx context.Context, path string) (Music, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return Music{}, err
	}
	db, err := openDatabase(path, "ro")
	if err != nil {
		return Music{}, err
	}
	defer db.Close()
	if err := checkFormat(ctx, db, path); err != nil {
		return Music{}, err
	}
	var s Session
	if err := s.readEdits(ctx, db); err != nil {
		return Music{}, err
	}
	m := Music{Intro: s.Music.Intro, Sting: s.Music.Sting, Outro: s.Music.Outro}
	if m.IsZero() {
		return Music{}, locale.Error(i18n.Message{ID: "no-reusable-music", Other: "no reusable music in {{.File}}"}, locale.With{"File": path})
	}
	return m, nil
}

// OpenProject rebuilds the shared clock and suggestions from the saved analysis.
func OpenProject(ctx context.Context, path string) (*Session, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(filepath.Ext(path), ".jive") {
		return nil, locale.Error(i18n.Message{
			ID:    "choose-a-project-file-not",
			Other: "choose a .jive project file: {{.File}}",
		}, locale.With{"File": path})
	}
	s, err := openSaved(ctx, path)
	if err != nil {
		return nil, err
	}
	for _, t := range s.Tracks {
		a, ok := t.audio.(asset)
		if !ok {
			err = locale.Error(i18n.Message{
				ID:    "damaged-no-audio",
				Other: "the project is damaged: no audio for {{.File}}",
			}, locale.With{"File": t.File})
		} else {
			err = a.check(ctx)
		}
		if err != nil {
			return nil, errors.Join(err, s.Close())
		}
	}
	return s, nil
}

func openSaved(ctx context.Context, path string) (*Session, error) {
	st, err := openStore(ctx, path)
	if err != nil {
		return nil, err
	}
	s, err := st.load(ctx)
	if err == nil {
		err = s.checkSaved()
	}
	if err == nil {
		err = s.rebuild()
	}
	if err != nil {
		_ = st.close()
		return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	return s, nil
}

func (s *Session) check() error {
	if err := s.Music.Validate(); err != nil {
		return err
	}
	if err := s.checkSaved(); err != nil {
		return err
	}
	return s.CheckBounds(s.frameLimit())
}

func (s *Session) checkSaved() error {
	if len(s.Tracks) == 0 || len(s.Tracks) != len(s.CueFrames) || len(s.Tracks) != len(s.recordingHashes) {
		return errors.New("expected one sync point and content hash per recording")
	}
	var origin, longest int
	for i, t := range s.Tracks {
		if ext := filepath.Ext(t.File); !strings.EqualFold(ext, ".flac") && !strings.EqualFold(ext, ".wav") {
			return locale.Error(i18n.Message{
				ID:    "expected-flac-or-wav-recording",
				Other: "expected a FLAC or WAV recording: {{.File}}",
			}, locale.With{"File": t.File})
		}
		ms := t.Sound.DurationMS
		// A final partial block may include less than a millisecond of audio.
		span := int64(len(t.Sound.Levels)) * 10
		if ms <= 0 || ms > span || ms < span-10 {
			return fmt.Errorf("invalid analysis duration for %s", t.File)
		}
		if err := checkWords(t.File, t.Words, ms+1); err != nil {
			return err
		}
		longest = max(longest, Frame(ms+1))
		if cue := s.CueFrames[i]; cue != nil {
			if *cue < 0 || *cue > Frame(ms+1) {
				return fmt.Errorf("invalid sync point for %s", t.File)
			}
			origin = max(origin, *cue)
		}
	}
	if s.OriginFrame < 0 || s.OriginFrame > longest || s.Synced() && origin != s.OriginFrame {
		return errors.New("invalid project sync origin")
	}
	return s.checkCorrections()
}
