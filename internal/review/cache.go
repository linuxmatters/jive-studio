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
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

type frameEdits struct {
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

// Version 7 counts frames at 44,100 Hz. An older reader would place every
// edit at the wrong time, so always write this version.
const formatVersion = 7

// Migrate runs once on freshly read edits, before sharing them.
func (e *frameEdits) migrate(version int) {
	e.Publication.migrate(version)
	if version >= 7 {
		return
	}
	// Earlier versions counted frames at 22,050 Hz.
	for _, at := range append(slices.Clone(e.CueFrames), e.StartFrame, e.EndFrame) {
		if at != nil {
			*at *= 2
		}
	}
	e.OriginFrame *= 2
	for i := range e.FrameCuts {
		e.FrameCuts[i].StartFrame *= 2
		e.FrameCuts[i].EndFrame *= 2
	}
	for i := range e.Music.Breaks {
		e.Music.Breaks[i].Anchor *= 2 // Clips keep their own rate.
	}
}

// Legacy readers ignore unknown fields but require top-level CueFrames.
// Nest the edits so they cannot open and overwrite a new running order.
type versionedSession struct {
	Version int
	Edits   frameEdits
}

type sessionEdits struct {
	frameEdits
	versionedSession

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
	key, hashes, err := recordingKey(ctx, paths)
	if err != nil {
		return nil, err
	}
	base := filepath.Join(root, "renders", "prepared", "sessions")
	dir := filepath.Join(base, key)
	s := &Session{dir: dir, Title: filepath.Base(filepath.Dir(paths[0])), recordingHashes: hashes}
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
		if edits.Version >= 3 && edits.Version <= formatVersion {
			edits.frameEdits = edits.Edits
		} else if edits.Version != 0 {
			return nil, fmt.Errorf("unsupported session version %d", edits.Version)
		}
		edits.migrate(edits.Version)
		s.CueFrames, s.StartFrame, s.EndFrame = edits.CueFrames, edits.StartFrame, edits.EndFrame
		s.OriginFrame, s.Cuts, s.Kept = edits.OriginFrame, edits.FrameCuts, edits.Kept
		s.Ignored, s.Corrections = edits.Ignored, edits.Corrections
		s.Music = edits.Music
		s.Publication = edits.Publication
		if err := s.Music.resolve(dir); err != nil {
			return nil, err
		}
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
			s.Cuts = append(s.Cuts, Cut{
				StartFrame: Frame(c.StartMS+edits.OriginMS) - s.OriginFrame,
				EndFrame:   Frame(c.EndMS+edits.OriginMS) - s.OriginFrame,
			})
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
		if err := s.checkCorrections(); err != nil {
			return nil, err
		}
		return s, s.rebuild()
	}
	// Inference can take minutes. Never publish timings under a stale key.
	after, _, err := recordingKey(ctx, paths)
	if err != nil {
		return nil, err
	}
	if after != key {
		return nil, errors.New("recordings changed during preparation, open them again")
	}
	// Only new imports start in mono. A zero in a saved mix follows the clips.
	s.Music.Channels = 1
	p := s.initialPublication(true)
	last := profile.Last()
	p.Profile, p.Show, p.Hosts = last.Ref, last.Name, last.Hosts
	s.Publication = &p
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
	_, err := s.checkedHashes(ctx)
	return err
}

func (s *Session) checkedHashes(ctx context.Context) ([]string, error) {
	paths := make([]string, len(s.Tracks))
	for i, track := range s.Tracks {
		paths[i] = track.File
	}
	key, hashes, err := recordingKey(ctx, paths)
	if err != nil {
		return nil, err
	}
	if s.dir != "" && key != filepath.Base(s.dir) {
		return nil, errors.New("recordings changed while opening, open them again")
	}
	if s.projectPath != "" {
		if len(hashes) != len(s.recordingHashes) {
			return nil, errors.New("project recording count changed")
		}
		for i, hash := range hashes {
			if hash != s.recordingHashes[i] {
				return nil, fmt.Errorf("recording changed: %s", paths[i])
			}
		}
	}
	return hashes, nil
}

func recordingKey(ctx context.Context, paths []string) (string, []string, error) {
	key := sha256.New()
	var hashes []string
	var files []os.FileInfo
	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return "", nil, err
		}
		if !filepath.IsAbs(path) {
			return "", nil, fmt.Errorf("expected absolute recording path: %q", path)
		}
		info, err := os.Stat(path)
		if err != nil {
			return "", nil, err
		}
		if !info.Mode().IsRegular() {
			return "", nil, fmt.Errorf("choose a recording file: %q", path)
		}
		for _, prev := range files {
			if os.SameFile(prev, info) {
				return "", nil, fmt.Errorf("duplicate recording: %q", path)
			}
		}
		files = append(files, info)
		f, err := os.Open(path)
		if err != nil {
			return "", nil, err
		}
		digest := sha256.New()
		_, err = io.Copy(digest, f)
		f.Close()
		if err != nil {
			return "", nil, err
		}
		hash := fmt.Sprintf("%x", digest.Sum(nil))
		hashes = append(hashes, hash)
		fmt.Fprintf(key, "%q%s", path, hash)
	}
	return fmt.Sprintf("%x", key.Sum(nil)), hashes, nil
}

func transcribe(ctx context.Context, root, dir string, paths []string, progress func(string)) error {
	if err := transcription.CheckRuntime(ctx); err != nil {
		return err
	}
	model := transcription.Selected(filepath.Join(root, "models"))
	progress("Preparing transcription")
	if name := transcription.GPU(ctx); name != "" {
		err := recognise(ctx, root, dir, paths, model.ID, name, progress)
		if err == nil || errors.Is(err, transcription.ErrModelRequired) || ctx.Err() != nil {
			return err
		}
		progress("Acceleration failed. Retrying on CPU")
	}
	return recognise(ctx, root, dir, paths, model.ID, "", progress)
}

func recognise(ctx context.Context, root, dir string, paths []string, model, gpu string, progress func(string)) error {
	cmd, err := transcription.Command(ctx, gpu, append([]string{"prepare", model, dir}, paths...)...)
	if err != nil {
		return err
	}
	// On macOS, GLFW changes directory to the bundle's Resources before main.
	cmd.Env = append(cmd.Env, "JIVE_STUDIO_ROOT="+root)
	var diagnostics strings.Builder
	cmd.Stderr = &diagnostics
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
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
	if cmd.ProcessState.ExitCode() == 3 {
		return transcription.ErrModelRequired
	}
	// A native crash leaves a register dump, not a useful error message.
	if err != nil && cmd.ProcessState.ExitCode() != 1 {
		return fmt.Errorf("the recogniser stopped unexpectedly (%w). Try again", err)
	}
	// Keep the recogniser's detailed logs and recording names out of the terminal.
	msg := strings.TrimSpace(diagnostics.String())
	msg = msg[strings.LastIndexByte(msg, '\n')+1:]
	if err != nil {
		if msg == "" {
			msg = last
		}
		return fmt.Errorf("transcription: %w: %s", err, msg)
	}
	if strings.HasPrefix(msg, "Transcription: ") {
		fmt.Fprintln(os.Stderr, msg)
		progress(msg)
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
	if err := checkWords(path, tr.Words, tr.DurationMS); err != nil {
		return Track{}, err
	}
	t := Track{File: path, Words: tr.Words, Preparation: tr.Preparation}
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

func checkWords(path string, words []transcription.Word, durationMS int64) error {
	for _, w := range words {
		if w.StartMS == nil && w.EndMS == nil {
			continue
		}
		if w.StartMS == nil || w.EndMS == nil || *w.StartMS < 0 || *w.EndMS <= *w.StartMS || *w.EndMS > durationMS {
			return fmt.Errorf("invalid word timing for %s", path)
		}
	}
	return nil
}

func (s *Session) checkCorrections() error {
	seen := make(map[[2]int]bool)
	for _, c := range s.Corrections {
		if c.Track < 0 || c.Track >= len(s.Tracks) || c.Word < 0 || c.End() <= c.Word || c.End() > len(s.Tracks[c.Track].Words) {
			return errors.New("correction refers to a missing word")
		}
		if c.Text == "" || strings.Join(strings.Fields(c.Text), " ") != c.Text {
			return errors.New("a correction must contain words separated by single spaces")
		}
		for i := c.Word; i < c.End(); i++ {
			w := s.Tracks[c.Track].Words[i]
			if w.StartMS == nil || w.EndMS == nil {
				return errors.New("cannot correct a word without timings")
			}
			key := [2]int{c.Track, i}
			if seen[key] {
				return errors.New("multiple corrections for one word")
			}
			seen[key] = true
		}
	}
	return nil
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

// Save writes edits to the active project or the local preparation cache.
func (s *Session) Save() error {
	if s.projectPath != "" {
		return s.writeProject(context.Background())
	}
	if s.dir == "" {
		return errors.New("no session directory")
	}
	if err := s.checkCorrections(); err != nil {
		return err
	}
	edits, err := s.edits(s.dir)
	if err != nil {
		return err
	}
	data, err := json.Marshal(versionedSession{Version: formatVersion, Edits: edits})
	if err != nil {
		return err
	}
	return writeSession(context.Background(), filepath.Join(s.dir, "session.json"), data, true)
}

func (s *Session) edits(dir string) (frameEdits, error) {
	if err := s.Music.validate(); err != nil {
		return frameEdits{}, err
	}
	music, err := s.Music.relative(dir)
	return frameEdits{
		CueFrames: s.CueFrames, OriginFrame: s.OriginFrame, StartFrame: s.StartFrame, EndFrame: s.EndFrame,
		FrameCuts: s.Cuts, Kept: s.Kept, Ignored: s.Ignored, Corrections: s.Corrections, Music: music,
		Publication: s.Publication,
	}, err
}

func writeSession(ctx context.Context, path string, data []byte, replace bool) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".session-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if !replace {
		return os.Link(f.Name(), path)
	}
	return os.Rename(f.Name(), path)
}
