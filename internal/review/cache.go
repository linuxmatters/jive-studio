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
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/transcription"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

const preparedName = "session.db"

// The steps around the transcription.
const (
	CheckingRecordings transcription.Stage = "recordings"
	LoadingReview      transcription.Stage = "saved-review"
	PreparingWaveforms transcription.Stage = "waveforms"
	StoringAudio       transcription.Stage = "audio"
)

// Progress describes the preparation of new recordings for the screen.
type Progress struct {
	Stage    transcription.Stage
	Language string          // Of the transcripts.
	Tracks   []TrackProgress // Empty until Studio knows that it must prepare them.
	Started  time.Time       // When the stage started.
	Fallback bool            // Acceleration failed and the processor took over.
}

type TrackProgress struct {
	Name   string
	Levels []float64 // The sound of the recording, as in Sound.
	Done   float64   // The share that has a transcript, from 0 to 1.
	Heard  string    // The words in the newest part.
}

// Fraction weighs each recording by its length.
func (p Progress) Fraction() float64 {
	var done, total float64
	for _, t := range p.Tracks {
		length := float64(len(t.Levels))
		done += t.Done * length
		total += length
	}
	return done / max(1, total)
}

// The screen reads each report later, so give it its own copy.
type reporter struct {
	mu   sync.Mutex
	now  Progress
	send func(Progress)
}

func (r *reporter) update(change func(*Progress)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	change(&r.now)
	p := r.now
	p.Tracks = slices.Clone(p.Tracks)
	r.send(p)
}

func (r *reporter) stage(name transcription.Stage) {
	r.update(func(p *Progress) { p.Stage, p.Started = name, time.Now() })
}

// Import is what the producer chose for a new project.
type Import struct {
	Recordings []Recording
	Language   string
	Profile    profile.Settings // Empty for none.
	Fresh      bool             // Transcribe again and replace the work in the cache.
}

// Recording is one source file. Its sound can wait until the import.
type Recording struct {
	Path  string
	Sound Sound
	file  os.FileInfo // When Studio measured the sound.
}

// Measure reads the sound of a recording, so that the import does not.
func Measure(ctx context.Context, path string) (Recording, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Recording{}, err
	}
	sound, err := Analyse(ctx, path)
	return Recording{path, sound, info}, err
}

func (r Recording) sound(ctx context.Context) (Sound, error) {
	info, err := os.Stat(r.Path)
	if err != nil || r.file == nil || info.Size() != r.file.Size() || !info.ModTime().Equal(r.file.ModTime()) {
		return Analyse(ctx, r.Path)
	}
	s := r.Sound
	s.Levels = slices.Clone(s.Levels) // The session rounds its own.
	return s, nil
}

// Cached is the work that this computer holds on the same recordings in the
// same language.
type Cached struct {
	Transcripts bool
	Model       string // Of the transcripts.
	Outdated    bool   // Earlier rules made a transcript.
	Review      bool   // Edits from before the first save.
}

// FindCached finds nothing when a recording is unreadable. OpenSession then
// gives the reason.
func FindCached(ctx context.Context, root string, paths []string, language string) Cached {
	paths = slices.Sorted(slices.Values(paths))
	key, _, err := recordingKey(ctx, paths, language)
	if err != nil {
		return Cached{}
	}
	dir := filepath.Join(sessions(root), key)
	var c Cached
	c.Model, c.Outdated, c.Transcripts = cachedTranscripts(dir, paths)
	_, err = os.Stat(filepath.Join(dir, preparedName))
	c.Review = err == nil
	return c
}

func cachedTranscripts(dir string, paths []string) (model string, outdated, ok bool) {
	for i := range paths {
		tr, err := readTranscript(dir, i, paths[i])
		if err != nil {
			return "", false, false
		}
		model = tr.Preparation.Model
		outdated = outdated || tr.Preparation.Rules < transcription.Rules
	}
	return model, outdated, true
}

func sessions(root string) string { return filepath.Join(root, "renders", "prepared", "sessions") }

// tidy removes what no import can use: waveforms from an earlier version of
// Studio, and the folders of imports that were killed.
func tidy(base string) {
	sounds, _ := filepath.Glob(filepath.Join(base, "*", "*.sound.json"))
	for _, path := range sounds {
		_ = os.Remove(path)
	}
	unfinished, _ := filepath.Glob(filepath.Join(base, ".preparing-*"))
	for _, dir := range unfinished {
		// Another Studio can be working in a newer one.
		if info, err := os.Stat(dir); err == nil && time.Since(info.ModTime()) > 24*time.Hour {
			_ = os.RemoveAll(dir)
		}
	}
}

// OpenSession transcribes new recordings. It uses a stable track order for the
// transcripts, levels and cues.
func OpenSession(ctx context.Context, root string, in Import, progress func(Progress)) (*Session, error) {
	if len(in.Recordings) == 0 {
		return nil, errors.New("choose a recording")
	}
	if progress == nil {
		progress = func(Progress) {}
	}
	report := &reporter{send: progress}
	recordings, language := slices.Clone(in.Recordings), in.Language
	slices.SortFunc(recordings, func(a, b Recording) int { return strings.Compare(a.Path, b.Path) })
	paths := make([]string, len(recordings))
	for i, r := range recordings {
		paths[i] = r.Path
	}
	report.now.Language = language
	report.stage(CheckingRecordings)
	key, hashes, err := recordingKey(ctx, paths, language)
	if err != nil {
		return nil, err
	}
	base := sessions(root)
	tidy(base)
	dir := filepath.Join(base, key)
	prepared := filepath.Join(dir, preparedName)
	if in.Fresh {
		// Hold the earlier work, so that no other Studio edits it meanwhile.
		old, err := openStore(ctx, prepared)
		if errors.Is(err, errInUse) {
			return nil, locale.Error(i18n.Message{ID: "recordings-in-use", Other: "these recordings are already open in Studio"}, locale.With{"Error": errInUse})
		}
		if err == nil {
			defer func() { _ = old.close() }()
		}
	} else if _, err := os.Stat(prepared); err == nil {
		report.stage(LoadingReview)
		s, err := openPrepared(ctx, dir, nil)
		if err == nil {
			s.Resumed = true
		}
		return s, err
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	names, title := RecordingNames(paths)
	report.update(func(p *Progress) {
		p.Stage = PreparingWaveforms
		for _, name := range names {
			p.Tracks = append(p.Tracks, TrackProgress{Name: name})
		}
	})
	sounds, err := analyseAll(ctx, recordings, report)
	if err != nil {
		return nil, err
	}
	// After the first save, only the transcripts remain here.
	work := dir
	if _, _, ok := cachedTranscripts(dir, paths); in.Fresh || !ok {
		if err := os.MkdirAll(base, 0o700); err != nil {
			return nil, err
		}
		work, err = os.MkdirTemp(base, ".preparing-")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(work)
		if err := transcribe(ctx, root, work, paths, language, report); err != nil {
			return nil, err
		}
	}
	s := &Session{Title: filepath.Base(filepath.Dir(paths[0])), recordingHashes: hashes}
	if title != "" {
		s.Title = title
	}
	for i, path := range paths {
		t, err := loadTrack(work, i, path, sounds[i])
		if err != nil {
			return nil, err
		}
		t.Name = names[i]
		s.Tracks = append(s.Tracks, t)
	}
	report.stage(StoringAudio)
	// Inference can take minutes. Never publish timings under a stale key.
	after, _, err := recordingKey(ctx, paths, language)
	if err != nil {
		return nil, err
	}
	if after != key {
		return nil, locale.Error(i18n.Message{
			ID:    "recordings-changed-during-preparation-open-them-again",
			Other: "recordings changed during preparation, open them again",
		})
	}
	// The project stores rounded levels. Measure the speech first, then edit
	// with the same levels that the project gives back.
	s.speech = s.SpeechPower()
	for _, t := range s.Tracks {
		for i, level := range t.Sound.Levels {
			t.Sound.Levels[i] = float64(roundLevel(level)) / 100
		}
	}
	// Only new imports start in mono. A zero in a saved mix follows the clips.
	s.Music.Channels = 1
	p := s.initialPublication(true)
	p.Profile = in.Profile
	p.Show, p.Hosts = p.Profile.Name, p.Profile.Hosts
	s.Publication = &p
	if err := s.initialise(); err != nil {
		return nil, err
	}
	if err := s.check(); err != nil {
		return nil, err
	}
	if _, err := s.create(ctx, filepath.Join(work, preparedName), false); err != nil {
		return nil, err
	}
	if work != dir {
		if err := publish(work, dir); err != nil {
			return nil, err
		}
	}
	return openPrepared(ctx, dir, s.Clipped)
}

// publish replaces earlier work only now that the new work is complete.
func publish(work, dir string) error {
	old := work + "-old"
	err := os.Rename(dir, old)
	if errors.Is(err, os.ErrNotExist) {
		return os.Rename(work, dir)
	}
	if err != nil {
		return err
	}
	if err := os.Rename(work, dir); err != nil {
		return errors.Join(err, os.Rename(old, dir))
	}
	_ = os.RemoveAll(old) // The next import tries again.
	return nil
}

func openPrepared(ctx context.Context, dir string, clipped []string) (*Session, error) {
	s, err := openSaved(ctx, filepath.Join(dir, preparedName))
	if errors.Is(err, errInUse) {
		return nil, locale.Error(i18n.Message{ID: "recordings-in-use", Other: "these recordings are already open in Studio"}, locale.With{"Error": errInUse})
	}
	if err != nil {
		return nil, err
	}
	s.dir, s.Clipped = dir, clipped
	return s, nil
}

// CheckRecordings closes the gap between opening a session and decoding
// the last waveform. Do not install a mix made from changed recordings.
func (s *Session) CheckRecordings(ctx context.Context) error {
	_, err := s.checkedHashes(ctx)
	return err
}

func (s *Session) checkedHashes(ctx context.Context) ([]string, error) {
	if s.ProjectPath() != "" {
		return s.recordingHashes, nil // Nothing else can write to an open project.
	}
	paths := make([]string, len(s.Tracks))
	for i, track := range s.Tracks {
		paths[i] = track.File
	}
	key, hashes, err := recordingKey(ctx, paths, s.Language())
	if err != nil {
		return nil, err
	}
	if s.dir != "" && key != filepath.Base(s.dir) {
		return nil, locale.Error(i18n.Message{
			ID:    "recordings-changed-while-opening-open-them-again",
			Other: "recordings changed while opening, open them again",
		})
	}
	return hashes, nil
}

// recordingKey names the local preparation of these recordings. English adds
// nothing, so that Studio still finds the work from before it had languages.
func recordingKey(ctx context.Context, paths []string, language string) (string, []string, error) {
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
			return "", nil, locale.Error(i18n.Message{
				ID:    "choose-a-recording-file",
				Other: "choose a recording file: \"{{.File}}\"",
			}, locale.With{"File": path})
		}
		for _, prev := range files {
			if os.SameFile(prev, info) {
				return "", nil, locale.Error(i18n.Message{ID: "duplicate-recording", Other: "duplicate recording: \"{{.File}}\""}, locale.With{"File": path})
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
	if language != "en" {
		fmt.Fprint(key, language)
	}
	return fmt.Sprintf("%x", key.Sum(nil)), hashes, nil
}

func transcribe(ctx context.Context, root, dir string, paths []string, language string, report *reporter) error {
	if err := transcription.CheckRuntime(ctx); err != nil {
		return err
	}
	model := transcription.Selected(filepath.Join(root, "models"))
	report.stage(transcription.CheckingModel)
	if name := transcription.GPU(ctx); name != "" {
		err := recognise(ctx, root, dir, paths, model.ID, language, name, report)
		if err == nil || errors.Is(err, transcription.ErrModelRequired) || ctx.Err() != nil {
			return err
		}
		report.update(func(p *Progress) {
			p.Fallback = true
			for i := range p.Tracks {
				p.Tracks[i].Done, p.Tracks[i].Heard = 0, ""
			}
		})
	}
	return recognise(ctx, root, dir, paths, model.ID, language, "", report)
}

func recognise(ctx context.Context, root, dir string, paths []string, model, language, gpu string, report *reporter) error {
	cmd, err := transcription.Command(ctx, gpu, append([]string{"prepare", model, language, dir}, paths...)...)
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
		var step transcription.Progress
		if json.Unmarshal(lines.Bytes(), &step) != nil {
			last = lines.Text() // A message from a native library.
			continue
		}
		if step.Stage != "" {
			report.stage(step.Stage)
			continue
		}
		if step.Track < 0 || step.Track >= len(paths) {
			continue
		}
		report.update(func(p *Progress) {
			t := &p.Tracks[step.Track]
			t.Done, t.Heard = step.Done, step.Heard
		})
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
		return locale.Error(i18n.Message{
			ID:    "recogniser-stopped",
			Other: "the recogniser stopped unexpectedly ({{.Error}}). Try again",
		}, locale.With{"Error": err})
	}
	// Keep the recogniser's detailed logs and recording names out of the terminal.
	msg := strings.TrimSpace(diagnostics.String())
	msg = msg[strings.LastIndexByte(msg, '\n')+1:]
	if err != nil {
		if msg == "" {
			msg = last
		}
		return locale.Error(i18n.Message{ID: "transcription-failed", Other: "transcription: {{.Error}}: {{.Detail}}"}, locale.With{"Error": err, "Detail": msg})
	}
	if strings.HasPrefix(msg, transcription.Summary) {
		fmt.Fprintln(os.Stderr, msg)
	}
	return lines.Err()
}

// maxAnalyses limits the memory that decoded recordings need at one time.
const maxAnalyses = 3

func analyseAll(ctx context.Context, recordings []Recording, report *reporter) ([]Sound, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	sounds := make([]Sound, len(recordings))
	slots := make(chan struct{}, maxAnalyses)
	var workers sync.WaitGroup
	for i, r := range recordings {
		workers.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			sound, err := r.sound(ctx)
			if err != nil {
				cancel(err) // The first failure stops the other recordings.
				return
			}
			sounds[i] = sound
			levels := slices.Clone(sound.Levels) // OpenSession rounds its own later.
			report.update(func(p *Progress) { p.Tracks[i].Levels = levels })
		})
	}
	workers.Wait()
	return sounds, context.Cause(ctx)
}

func readTranscript(dir string, i int, path string) (transcription.Transcript, error) {
	var tr transcription.Transcript
	if err := readJSON(filepath.Join(dir, strconv.Itoa(i)+".json"), &tr); err != nil {
		return tr, err
	}
	if tr.Track != filepath.Base(path) || tr.DurationMS <= 0 {
		return tr, fmt.Errorf("invalid transcript for %s", path)
	}
	return tr, checkWords(path, tr.Words, tr.DurationMS)
}

func loadTrack(dir string, i int, path string, sound Sound) (Track, error) {
	tr, err := readTranscript(dir, i, path)
	if err != nil {
		return Track{}, err
	}
	if d := sound.DurationMS - tr.DurationMS; d < -1 || d > 1 || len(sound.Levels) == 0 {
		return Track{}, fmt.Errorf("analysis does not match the full recording for %s", path)
	}
	fitWords(tr.Words, sound.Levels)
	return Track{File: path, Words: tr.Words, Preparation: tr.Preparation, Sound: sound}, nil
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
			return locale.Error(i18n.Message{
				ID:    "a-correction-must-contain-words-separated-by-single",
				Other: "a correction must contain words separated by single spaces",
			})
		}
		for i := c.Word; i < c.End(); i++ {
			w := s.Tracks[c.Track].Words[i]
			if w.StartMS == nil || w.EndMS == nil {
				return locale.Error(i18n.Message{
					ID:    "cannot-correct-a-word-without-timings",
					Other: "cannot correct a word without timings",
				})
			}
			key := [2]int{c.Track, i}
			if seen[key] {
				return locale.Error(i18n.Message{
					ID:    "multiple-corrections-for-one-word",
					Other: "multiple corrections for one word",
				})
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
