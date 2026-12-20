package review

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/linuxmatters/jive-studio/internal/transcription"
)

type sessionEdits struct {
	CueFrames            []*int
	OriginFrame          int
	StartFrame, EndFrame *int
	FrameCuts            []Cut `json:",omitempty"`

	// Read the first desktop sessions without changing their saved selection.
	Cues           []*int64                         `json:",omitempty"`
	OriginMS       int64                            `json:",omitempty"`
	StartMS, EndMS *int64                           `json:",omitempty"`
	Cuts           []struct{ StartMS, EndMS int64 } `json:",omitempty"`
}

// OpenSession uses a stable track order for the transcripts, levels and cues.
func OpenSession(ctx context.Context, root string, paths []string, progress func(string)) (*Session, error) {
	if len(paths) < 2 {
		return nil, errors.New("choose at least two recordings")
	}
	if progress == nil {
		progress = func(string) {}
	}
	paths = slices.Clone(paths)
	slices.Sort(paths)
	progress("Checking recordings")
	key, err := recordingKey(ctx, paths)
	if err != nil {
		return nil, err
	}
	base := filepath.Join(root, "renders", "prepared", "sessions")
	dir := filepath.Join(base, key)
	s := &Session{dir: dir, Title: filepath.Base(filepath.Dir(paths[0]))}
	_, err = os.Stat(dir)
	fresh := errors.Is(err, os.ErrNotExist)
	switch {
	case fresh:
		if err := os.MkdirAll(base, 0o700); err != nil {
			return nil, err
		}
		s.dir, err = os.MkdirTemp(base, ".preparing-")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(s.dir)
		if err := transcribe(ctx, root, s.dir, paths, progress); err != nil {
			return nil, err
		}
	case err != nil:
		return nil, err
	default:
		progress("Loading saved review")
		var edits sessionEdits
		if err := readJSON(filepath.Join(dir, "session.json"), &edits); err != nil {
			return nil, err
		}
		s.CueFrames, s.StartFrame, s.EndFrame = edits.CueFrames, edits.StartFrame, edits.EndFrame
		s.OriginFrame, s.Cuts = edits.OriginFrame, edits.FrameCuts
		if edits.Cues != nil {
			s.OriginFrame = Frame(edits.OriginMS)
			s.CueFrames = make([]*int, len(edits.Cues))
			aligned := !slices.Contains(edits.Cues, nil)
			for i, cue := range edits.Cues {
				if cue == nil {
					continue
				}
				frame := Frame(*cue)
				if aligned && edits.OriginMS >= *cue {
					// Old sessions rounded the delay, not the two cue times.
					frame = s.OriginFrame - Frame(edits.OriginMS-*cue)
				}
				s.CueFrames[i] = &frame
			}
		}
		if edits.StartMS != nil {
			s.StartFrame = new(Frame(*edits.StartMS))
		}
		if edits.EndMS != nil {
			s.EndFrame = new(Frame(*edits.EndMS))
		}
		for _, c := range edits.Cuts {
			s.Cuts = append(s.Cuts, Cut{Frame(c.StartMS+edits.OriginMS) - s.OriginFrame, Frame(c.EndMS+edits.OriginMS) - s.OriginFrame})
		}
	}
	names := make(map[string]int)
	var prefix string
	for i, path := range paths {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if fresh {
			progress(fmt.Sprintf("Analysing %d/%d: %s", i+1, len(paths), filepath.Base(path)))
		}
		t, err := loadTrack(ctx, s.dir, i, path, fresh)
		if err != nil {
			return nil, err
		}
		stem := processingSuffix.ReplaceAllString(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)), "")
		cut := strings.LastIndexAny(stem, "-_") + 1
		if i == 0 {
			prefix = stem[:cut]
		} else if !strings.HasPrefix(stem, prefix) {
			prefix = ""
		}
		name := []rune(stem[cut:])
		if len(name) == 0 {
			name = []rune(filepath.Base(path))
		}
		name[0] = unicode.ToUpper(name[0])
		t.Name = string(name)
		names[t.Name]++
		if names[t.Name] > 1 {
			t.Name = fmt.Sprintf("%s %d", t.Name, names[t.Name])
		}
		s.Tracks = append(s.Tracks, t)
	}
	if len(prefix) > 1 {
		s.Title = prefix[:len(prefix)-1]
	}
	if !fresh {
		return s, s.rebuild()
	}
	// Inference can take minutes. Never publish timings under a stale key.
	after, err := recordingKey(ctx, paths)
	if err != nil {
		return nil, err
	}
	if after != key {
		return nil, errors.New("recordings changed during preparation, open them again")
	}
	if err := s.initialise(); err != nil {
		return nil, err
	}
	if err := s.Save(); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := os.Rename(s.dir, dir); err != nil {
		return nil, err
	}
	s.dir = dir
	return s, nil
}

// CheckRecordings closes the gap between opening a session and decoding
// the last waveform. Do not install a mix made from changed recordings.
func (s *Session) CheckRecordings(ctx context.Context) error {
	paths := make([]string, len(s.Tracks))
	for i, track := range s.Tracks {
		paths[i] = track.File
	}
	key, err := recordingKey(ctx, paths)
	if err != nil {
		return err
	}
	if key != filepath.Base(s.dir) {
		return errors.New("recordings changed while opening, open them again")
	}
	return nil
}

func recordingKey(ctx context.Context, paths []string) (string, error) {
	key := sha256.New()
	for i, path := range paths {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if !filepath.IsAbs(path) || (i > 0 && path == paths[i-1]) {
			return "", fmt.Errorf("expected distinct absolute recording paths: %q", path)
		}
		info, err := os.Stat(path)
		if err != nil {
			return "", err
		}
		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("choose a recording file: %q", path)
		}
		f, err := os.Open(path)
		if err != nil {
			return "", err
		}
		digest := sha256.New()
		_, err = io.Copy(digest, f)
		f.Close()
		if err != nil {
			return "", err
		}
		fmt.Fprintf(key, "%q%x", path, digest.Sum(nil))
	}
	return fmt.Sprintf("%x", key.Sum(nil)), nil
}

func transcribe(ctx context.Context, root, dir string, paths []string, progress func(string)) error {
	args := append([]string{"experiments/transcription/prepare.sh", dir}, paths...)
	cmd := exec.CommandContext(ctx, "bash", args...)
	cmd.Dir = root
	var diagnostics strings.Builder
	cmd.Stderr = &diagnostics
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	progress("Preparing transcription")
	if err := cmd.Start(); err != nil {
		return err
	}
	lines := bufio.NewScanner(out)
	var last string
	for lines.Scan() {
		last = lines.Text()
		if i, err := strconv.Atoi(last); err == nil && i >= 0 && i < len(paths) {
			progress(fmt.Sprintf("Transcribed %d/%d: %s", i+1, len(paths), filepath.Base(paths[i])))
		} else {
			progress(last)
		}
	}
	out.Close()
	err = cmd.Wait()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		msg := strings.TrimSpace(diagnostics.String())
		if msg == "" {
			msg = last
		}
		return fmt.Errorf("transcription: %w: %s", err, msg[strings.LastIndexByte(msg, '\n')+1:])
	}
	return lines.Err()
}

var processingSuffix = regexp.MustCompile(`(?i)(-LUFS-\d+)?-processed$`)

func loadTrack(ctx context.Context, dir string, i int, path string, fresh bool) (Track, error) {
	prefix := filepath.Join(dir, strconv.Itoa(i))
	var tr transcription.Transcript
	if err := readJSON(prefix+".json", &tr); err != nil {
		return Track{}, err
	}
	if tr.Track != filepath.Base(path) || tr.DurationMS <= 0 {
		return Track{}, fmt.Errorf("invalid transcript for %s", path)
	}
	for _, w := range tr.Words {
		if w.StartMS == nil && w.EndMS == nil {
			continue
		}
		if w.StartMS == nil || w.EndMS == nil || *w.StartMS < 0 || *w.EndMS <= *w.StartMS || *w.EndMS > tr.DurationMS {
			return Track{}, fmt.Errorf("invalid word timing for %s", path)
		}
	}
	t := Track{File: path, Words: tr.Words}
	var sound struct {
		DurationMS int64
		Levels     []float64
	}
	if fresh {
		a, err := Analyse(ctx, path, tr.Words, 0)
		if err != nil {
			return Track{}, err
		}
		sound.DurationMS, sound.Levels = a.DurationMS, a.Levels
		data, err := json.Marshal(sound)
		if err != nil {
			return Track{}, err
		}
		if err := os.WriteFile(prefix+".sound.json", data, 0o600); err != nil {
			return Track{}, err
		}
	} else if err := readJSON(prefix+".sound.json", &sound); err != nil {
		return Track{}, err
	}
	if d := sound.DurationMS - tr.DurationMS; d < -1 || d > 1 || len(sound.Levels) == 0 {
		return Track{}, fmt.Errorf("analysis does not match the full recording for %s", path)
	}
	t.Sound = Sound{DurationMS: sound.DurationMS, Levels: sound.Levels}
	return t, nil
}

func readJSON(path string, dst any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, dst); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// Save replaces only the producer's decisions, never the source analysis.
func (s *Session) Save() error {
	if s.dir == "" {
		return errors.New("no session directory")
	}
	f, err := os.CreateTemp(s.dir, ".session-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(sessionEdits{
		CueFrames: s.CueFrames, OriginFrame: s.OriginFrame, StartFrame: s.StartFrame, EndFrame: s.EndFrame, FrameCuts: s.Cuts,
	})
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(s.dir, "session.json"))
}
