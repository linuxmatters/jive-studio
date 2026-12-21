package review

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/linuxmatters/jive-studio/internal/transcription"
)

type projectFile struct {
	Version int
	Title   string
	Tracks  []projectTrack
	frameEdits
}

type projectTrack struct {
	Name, File, SHA256 string
	DurationMS         int64
	Levels             []float64
	Words              []transcription.Word
	Preparation        transcription.Preparation `json:",omitzero"`
}

// ProjectPath is empty while the session uses the local preparation cache.
func (s *Session) ProjectPath() string { return s.projectPath }

// SaveProject switches subsequent saves to path only after publishing the file.
func (s *Session) SaveProject(ctx context.Context, path string) error {
	path, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if !strings.EqualFold(filepath.Ext(path), ".jive") {
		return errors.New("choose a .jive project file")
	}
	next := *s
	next.recordingHashes, err = s.checkedHashes(ctx)
	if err != nil {
		return err
	}
	if path != s.projectPath {
		next.projectHash = [sha256.Size]byte{}
	}
	next.dir, next.projectPath = "", path
	if err := next.writeProject(ctx); err != nil {
		return err
	}
	*s = next
	return nil
}

func (s *Session) writeProject(ctx context.Context) error {
	if err := s.checkProject(); err != nil {
		return err
	}
	if err := s.CheckBounds(s.frameLimit()); err != nil {
		return err
	}
	edits, err := s.edits(filepath.Dir(s.projectPath))
	if err != nil {
		return err
	}
	p := projectFile{Version: edits.version(), Title: s.Title, frameEdits: edits}
	for i, t := range s.Tracks {
		if t.Preparation != (transcription.Preparation{}) {
			p.Version = max(p.Version, 4) // Preserve recognition provenance and newer edits.
		}
		path, err := filepath.Rel(filepath.Dir(s.projectPath), t.File)
		if err != nil {
			return err
		}
		p.Tracks = append(p.Tracks, projectTrack{
			Name: t.Name, File: filepath.ToSlash(path), SHA256: s.recordingHashes[i],
			DurationMS: t.Sound.DurationMS, Levels: t.Sound.Levels, Words: t.Words,
			Preparation: t.Preparation,
		})
	}
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	replace := s.projectHash != [sha256.Size]byte{}
	if replace {
		current, err := readProject(s.projectPath)
		if err != nil {
			return err
		}
		if sha256.Sum256(current) != s.projectHash {
			return fmt.Errorf("project changed on disk: %s", s.projectPath)
		}
	}
	if err := writeSession(ctx, s.projectPath, data, replace); err != nil {
		return err
	}
	s.projectHash = sha256.Sum256(data)
	return nil
}

func readProject(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || !strings.EqualFold(filepath.Ext(path), ".jive") {
		return nil, fmt.Errorf("choose a .jive project file: %s", path)
	}
	return os.ReadFile(path)
}

func (p *projectFile) load(path string) ([sha256.Size]byte, error) {
	data, err := readProject(path)
	if err != nil {
		return [sha256.Size]byte{}, err
	}
	if err := json.Unmarshal(data, p); err != nil {
		return [sha256.Size]byte{}, fmt.Errorf("%s: %w", path, err)
	}
	if p.Version < 1 || p.Version > 5 {
		return [sha256.Size]byte{}, fmt.Errorf("unsupported project version %d", p.Version)
	}
	if (p.Version == 2 || p.Version == 3) && p.Music.IsZero() {
		return [sha256.Size]byte{}, fmt.Errorf("missing music settings: %s", path)
	}
	return sha256.Sum256(data), nil
}

// ReuseMusic reads only the reusable roles. The old episode's microphones
// and any clips specific to individual breaks need not be present.
func ReuseMusic(ctx context.Context, path string) (Music, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return Music{}, err
	}
	var p projectFile
	if _, err := p.load(path); err != nil {
		return Music{}, err
	}
	m := Music{Intro: p.Music.Intro, Sting: p.Music.Sting, Outro: p.Music.Outro}
	if m.IsZero() {
		return Music{}, fmt.Errorf("no reusable music in %s", path)
	}
	if err := m.resolve(filepath.Dir(path)); err != nil {
		return Music{}, err
	}
	if err := m.Check(ctx); err != nil {
		return Music{}, err
	}
	return m, nil
}

// OpenProject rebuilds the shared clock and suggestions from saved source analysis.
func OpenProject(ctx context.Context, path string) (*Session, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	var p projectFile
	hash, err := p.load(path)
	if err != nil {
		return nil, err
	}
	if err := p.Music.resolve(filepath.Dir(path)); err != nil {
		return nil, err
	}
	s := &Session{
		Title: p.Title, CueFrames: p.CueFrames, StartFrame: p.StartFrame, EndFrame: p.EndFrame,
		Cuts: p.FrameCuts, Corrections: p.Corrections, Music: p.Music, projectPath: path, projectHash: hash,
	}
	s.OriginFrame = p.OriginFrame
	s.Publication = p.Publication
	s.Publication.migrate(p.Version)
	for _, t := range p.Tracks {
		file := filepath.FromSlash(t.File)
		if filepath.IsAbs(file) || filepath.VolumeName(file) != "" {
			return nil, fmt.Errorf("expected relative recording path: %q", file)
		}
		s.Tracks = append(s.Tracks, Track{
			Name: t.Name, File: filepath.Join(filepath.Dir(path), file), Words: t.Words,
			Preparation: t.Preparation,
			Sound:       Sound{DurationMS: t.DurationMS, Levels: t.Levels},
		})
		s.recordingHashes = append(s.recordingHashes, t.SHA256)
	}
	if err := s.checkProject(); err != nil {
		return nil, err
	}
	if err := s.CheckRecordings(ctx); err != nil {
		return nil, err
	}
	if err := s.rebuild(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Session) checkProject() error {
	if len(s.Tracks) < 2 || len(s.Tracks) != len(s.CueFrames) || len(s.Tracks) != len(s.recordingHashes) {
		return errors.New("expected one sync point and content hash per recording")
	}
	var origin, longest int
	for i, t := range s.Tracks {
		if ext := filepath.Ext(t.File); !strings.EqualFold(ext, ".flac") && !strings.EqualFold(ext, ".wav") {
			return fmt.Errorf("expected a FLAC or WAV recording: %s", t.File)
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
