package render

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/linuxmatters/jive-studio/internal/encoder"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/video"
)

var Formats = []string{
	".flac", ".mp3", ".mp4", ".md", ".wav", ".m4a", ".opus", ".vtt", ".chapters.json",
}

// Files expands the selections for both the filename preview and the writer.
// A thumbnail is an output of MP4, never a reason to start encoding video.
func Files(outputs []string) []string {
	files := make([]string, 0, len(outputs)+1)
	for _, ext := range outputs {
		files = append(files, ext)
		if ext == ".mp4" {
			files = append(files, ".png")
		}
	}
	return files
}

// Details suggests an episode number only when every microphone agrees. A choice
// saved with the episode always takes precedence, including an empty show.
func Details(s *review.Session) review.Publication {
	if s.Publication != nil {
		p := *s.Publication
		p.Outputs = slices.DeleteFunc(slices.Clone(p.Outputs), func(ext string) bool {
			return ext == ".png" || ext == ".txt" || ext == ".chapters.txt"
		})
		return p
	}
	return s.InitialPublication()
}

func Destination(s *review.Session) string {
	if history, err := readExports(s); err == nil && history.localTo(s) && filepath.IsAbs(history.Directory) {
		return history.Directory
	}
	return filepath.Dir(projectLocation(s))
}

func Metadata(p review.Publication) encoder.Metadata {
	settings, _ := profile.Resolve(p.Profile)
	return metadata(p, settings)
}

func metadata(p review.Publication, settings profile.Settings) encoder.Metadata {
	return encoder.Metadata{
		Show: p.Show, Number: p.Number, Title: p.Title, Date: p.TagDate(),
		Artist: settings.Artist, Album: settings.Album, Comment: settings.Comment, Artwork: settings.Cover,
	}
}

func picture(p review.Publication, settings profile.Settings) video.Episode {
	n, _ := strconv.Atoi(p.Number)
	return video.Episode{
		Title: p.Title, Number: n,
		Background: settings.Background, ThumbnailBackground: settings.Thumbnail,
		Regular: settings.Regular, Bold: settings.Bold, TextColour: settings.TextColour, BarColour: settings.BarColour,
	}
}

func Thumbnail(p review.Publication) (*image.RGBA, error) {
	settings, err := profile.Resolve(p.Profile)
	if err != nil {
		return nil, err
	}
	return picture(p, settings).Thumbnail()
}

// Preview uses the same native-rate master and graphics as the final video.
func Preview(ctx context.Context, s *review.Session) (*video.Preview, error) {
	pub := Details(s)
	settings, err := profile.Resolve(pub.Profile)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "jive-preview-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	mix, err := master(ctx, s, nil)
	if err != nil {
		return nil, err
	}
	wav := filepath.Join(dir, "mix.wav")
	if err := mix.encode(ctx, wav, nil); err != nil {
		return nil, err
	}
	return picture(pub, settings).Preview(ctx, wav)
}

// Result is final for this file when Progress reaches one, Skipped or Err is set.
// The empty suffix denotes preparation of the common master.
type Result struct {
	Suffix            string
	Skipped, Replaced bool
	Progress          float64
	Warning           string
	Err               error
	Bytes             int64
	Duration          time.Duration
	Live              media.Progress
	key               string
}

func (r Result) progress(report func(Result)) func(media.Progress) {
	return func(p media.Progress) {
		r.Live, r.Progress = p, min(p.Fraction(), 0.999)
		report(r)
	}
}

// ExportEpisode renders the snapshot once. Each selected file has its own
// result so that a failed encode cannot invalidate another finished file.
// Approval to embed captions applies to this edit, not to future exports.
func ExportEpisode(ctx context.Context, s *review.Session, dir string, captions bool, report func(Result)) error {
	plan, err := Preflight(s, dir)
	if err != nil {
		return err
	}
	return plan.Export(ctx, s, captions, refuseExisting, report)
}

type CollisionAction int

const (
	refuseExisting CollisionAction = iota
	SkipExisting
	Replace
)

type ExportPlan struct {
	Collisions []ExportedFile
	key, base  string
	targets    []ExportedFile
}

func Preflight(s *review.Session, dir string) (*ExportPlan, error) {
	p := Details(s)
	if _, err := profile.Resolve(p.Profile); err != nil {
		return nil, err
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if len(p.Outputs) == 0 {
		return nil, errors.New("select at least one output")
	}
	for i, ext := range p.Outputs {
		if !slices.Contains(Formats, ext) || slices.Contains(p.Outputs[:i], ext) {
			return nil, fmt.Errorf("invalid output selection %q", ext)
		}
	}
	files, err := inspect(s, dir, Files(p.Outputs))
	if err != nil {
		return nil, err
	}
	plan := &ExportPlan{key: s.ExportKey(), base: p.Base(), targets: files}
	for _, f := range files {
		if f.exists || f.Protected != "" {
			plan.Collisions = append(plan.Collisions, f)
		}
	}
	return plan, nil
}

func (plan *ExportPlan) Export(ctx context.Context, s *review.Session, captions bool, action CollisionAction, report func(Result)) error {
	p := Details(s)
	if plan.key != s.ExportKey() || plan.base != p.Base() || !slices.EqualFunc(plan.targets, Files(p.Outputs), func(f ExportedFile, ext string) bool { return f.Suffix == ext }) {
		return errors.New("episode or output selection changed, check files again")
	}
	var failures []error
	var pending []ExportedFile
	for _, f := range plan.targets {
		if f.Protected == "" && (!f.exists || action == Replace) {
			pending = append(pending, f)
			continue
		}
		r := Result{Suffix: f.Suffix, Warning: f.Protected, Skipped: true}
		if action == refuseExisting {
			r.Skipped = false
			r.Err = fmt.Errorf("%s: %w", f.Path, os.ErrExist)
			failures = append(failures, r.Err)
		}
		report(r)
	}
	if len(pending) == 0 {
		return errors.Join(failures...)
	}
	stage, err := os.MkdirTemp("", "jive-export-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	report(Result{})
	progress := Result{}.progress(report)
	mix, err := master(ctx, s, progress)
	if err != nil {
		return err
	}
	// Lossy encoders read only the private WAV, never a published file
	// which the producer or another process can move or replace.
	wav := filepath.Join(stage, "mix.wav")
	if slices.ContainsFunc(pending, func(f ExportedFile) bool { return needsWAV(f.Suffix) }) {
		if err := mix.encode(ctx, wav, progress); err != nil {
			return err
		}
	}
	if !slices.ContainsFunc(pending, func(f ExportedFile) bool { return f.Suffix == ".flac" }) {
		mix.samples = nil
	}
	report(Result{Progress: 1})
	// Each audio encoder keeps one core busy, and the video leaves cores idle,
	// so write every file at the same time.
	var (
		files             sync.WaitGroup
		reporting, saving sync.Mutex
	)
	errs := make([]error, len(pending))
	publish := func(r Result) {
		reporting.Lock()
		defer reporting.Unlock()
		report(r)
	}
	for i, f := range pending {
		files.Go(func() {
			ext := f.Suffix
			r := Result{Suffix: ext}
			publish(r)
			path := filepath.Join(stage, "mix"+ext)
			r.Err = mix.write(ctx, s, p, wav, path, captions, &r, publish)
			if r.Err == nil {
				// All files share one record of verified exports.
				saving.Lock()
				r.Err = f.commit(ctx, s, path, &r)
				saving.Unlock()
				r.Replaced = r.Err == nil && f.exists
			}
			if ext == ".flac" {
				mix.samples = nil // The other encoders read the private WAV.
			}
			if r.Err != nil {
				errs[i] = fmt.Errorf("%s: %w", ext, r.Err)
			} else {
				r.Progress = 1
			}
			publish(r)
		})
	}
	files.Wait()
	return errors.Join(append(failures, errs...)...)
}

func needsWAV(ext string) bool {
	return ext == ".wav" || ext == ".mp3" || ext == ".m4a" || ext == ".opus" || ext == ".mp4"
}

func (m *programmeMaster) write(ctx context.Context, s *review.Session, p review.Publication, wav, path string, captions bool, result *Result, report func(Result)) error {
	progress := result.progress(report)
	switch ext := result.Suffix; ext {
	case ".flac":
		if err := m.encode(ctx, path, progress); err != nil {
			return err
		}
		warning, err := m.tagFLAC(ctx, s, path)
		result.Warning = warning
		return err
	case ".wav":
		return nil // Already encoded for the delivery formats.
	case ".mp3", ".m4a", ".opus", ".mp4":
		timeline, warning := m.mediaOptions(s, path, captions && ext == ".mp4")
		result.Warning = warning
		settings, err := profile.Resolve(p.Profile)
		if err != nil {
			return err
		}
		if ext == ".mp4" {
			result.key = movieKey(*s, captions)
			err = picture(p, settings).Encode(ctx, wav, path, m.channels, timeline, progress)
		} else {
			if ext == ".mp3" {
				snapshot := *s
				snapshot.Publication = &p
				result.key = snapshot.MP3Key()
			}
			result.Duration, err = encoder.Encode(ctx, wav, path, m.channels, m.rate, m.arrangement.Frames, metadata(p, settings), timeline, progress)
		}
		if err == nil && (ext == ".mp4" || ext == ".m4a") && strings.TrimSpace(s.Music.OpeningTitle) == "" {
			var note string
			note, err = m.tagLateChapters(s, path)
			if note != "" {
				result.Warning = strings.TrimSpace(result.Warning + " " + note)
			}
		}
		return err
	case ".png":
		img, err := Thumbnail(p)
		if err != nil {
			return err
		}
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		return errors.Join(png.Encode(f, img), f.Close())
	default:
		data, warning, err := Document(s, m.arrangement, m.rate, ext)
		if err != nil {
			return err
		}
		result.Warning = warning
		return os.WriteFile(path, data, 0o600)
	}
}
