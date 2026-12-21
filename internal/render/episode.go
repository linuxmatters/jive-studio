package render

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/linuxmatters/jive-studio/internal/encoder"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/video"
)

var Formats = []string{
	".flac", ".wav", ".mp3", ".m4a", ".opus", ".mp4", ".png",
	".txt", ".md", ".vtt", ".chapters.json", ".chapters.txt",
}

var presenterName = regexp.MustCompile(`(?i)^LMP-([0-9]+)-.+\.(flac|wav)$`)

// Details suggests a preset only when every microphone agrees. A choice
// saved with the episode always takes precedence, including an empty show.
func Details(s *review.Session) review.Publication {
	if s.Publication != nil {
		p := *s.Publication
		p.Outputs = slices.Clone(p.Outputs)
		return p
	}
	p := review.Publication{
		Title: s.Title, Date: time.Now().Format(time.DateOnly),
		Outputs: []string{".flac", ".wav"},
	}
	var number string
	for _, t := range s.Tracks {
		match := presenterName.FindStringSubmatch(filepath.Base(t.File))
		if match == nil || number != "" && match[1] != number {
			return p
		}
		number = match[1]
	}
	if number != "" {
		p.Show, p.Number = "Linux Matters", number
	}
	return p
}

func Destination(s *review.Session) string {
	if path := s.ProjectPath(); path != "" {
		return filepath.Dir(path)
	}
	return filepath.Dir(s.Tracks[0].File)
}

func Metadata(p review.Publication) encoder.Metadata {
	return encoder.Metadata{
		LinuxMatters: p.Show == "Linux Matters", Show: p.Show,
		Number: p.Number, Title: p.Title, Date: p.Date,
	}
}

func picture(p review.Publication) video.Episode {
	n, _ := strconv.Atoi(p.Number)
	return video.Episode{Title: p.Title, Number: n, LinuxMatters: p.Show == "Linux Matters"}
}

func Thumbnail(p review.Publication) (*image.RGBA, error) {
	return picture(p).Thumbnail()
}

// Preview uses the same native-rate master and graphics as the final video.
func Preview(ctx context.Context, s *review.Session) (*video.Preview, error) {
	dir, err := os.MkdirTemp("", "jive-preview-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	mix, err := master(ctx, s)
	if err != nil {
		return nil, err
	}
	wav := filepath.Join(dir, "mix.wav")
	if err := mix.encode(ctx, wav); err != nil {
		return nil, err
	}
	return picture(Details(s)).Preview(ctx, wav)
}

// Result is final for this file when Progress reaches one or Err is set.
// The empty suffix denotes preparation of the common master.
type Result struct {
	Suffix   string
	Progress float64
	Warning  string
	Err      error
	Bytes    int64
	Duration time.Duration
}

// ExportEpisode renders the snapshot once. Each selected file has its own
// result so that a failed encode cannot invalidate another finished file.
func ExportEpisode(ctx context.Context, s *review.Session, dir string, report func(Result)) error {
	p := Details(s)
	if err := p.Validate(); err != nil {
		return err
	}
	if len(p.Outputs) == 0 {
		return errors.New("select at least one output")
	}
	for i, ext := range p.Outputs {
		if !slices.Contains(Formats, ext) || slices.Contains(p.Outputs[:i], ext) {
			return fmt.Errorf("invalid output selection %q", ext)
		}
	}
	if !filepath.IsAbs(dir) {
		return errors.New("choose a destination folder with an absolute path")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(dir, ".export-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	report(Result{})
	mix, err := master(ctx, s)
	if err != nil {
		return err
	}
	// Lossy encoders read only the private WAV, never a published file
	// which the producer or another process can move or replace.
	wav := filepath.Join(stage, "mix.wav")
	if slices.ContainsFunc(p.Outputs, needsWAV) {
		if err := mix.encode(ctx, wav); err != nil {
			return err
		}
	}
	if !slices.Contains(p.Outputs, ".flac") {
		mix.samples = nil
	}
	report(Result{Progress: 1})
	var failures []error
	// Publish the shared WAV last so every encoder sees the same private input.
	order := slices.DeleteFunc(slices.Clone(p.Outputs), func(ext string) bool { return ext == ".wav" })
	if slices.Contains(p.Outputs, ".wav") {
		order = append(order, ".wav")
	}
	for _, ext := range order {
		if err := ctx.Err(); err != nil {
			return err
		}
		dest := filepath.Join(dir, p.Base()+ext)
		r := Result{Suffix: ext}
		report(r)
		if _, err := os.Lstat(dest); err == nil {
			r.Err = fmt.Errorf("%s: %w", dest, os.ErrExist)
		} else if !errors.Is(err, os.ErrNotExist) {
			r.Err = err
		} else {
			path := filepath.Join(stage, "mix"+ext)
			r.Err = mix.write(ctx, s, p, wav, path, &r, report)
			if r.Err == nil {
				r.Bytes, r.Err = publish(ctx, path, dest)
			}
		}
		if ext == ".flac" {
			mix.samples = nil // The remaining encoders read the private WAV.
		}
		if r.Err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", ext, r.Err))
		} else {
			r.Progress = 1
		}
		report(r)
	}
	return errors.Join(failures...)
}

func needsWAV(ext string) bool {
	return ext == ".wav" || ext == ".mp3" || ext == ".m4a" || ext == ".opus" || ext == ".mp4"
}

func (m *programmeMaster) write(ctx context.Context, s *review.Session, p review.Publication, wav, path string, result *Result, report func(Result)) error {
	switch ext := result.Suffix; ext {
	case ".flac":
		return m.encode(ctx, path)
	case ".wav":
		return nil // Already encoded for the delivery formats.
	case ".mp3", ".m4a", ".opus":
		duration, err := encoder.Encode(ctx, wav, path, m.channels, Metadata(p))
		result.Duration = duration
		return err
	case ".mp4":
		return picture(p).Encode(ctx, wav, path, func(progress float64) {
			report(Result{Suffix: ext, Progress: min(progress, 0.999)})
		})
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

func publish(ctx context.Context, path, dest string) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return 0, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	if err := os.Link(path, dest); err != nil {
		return 0, err
	}
	return info.Size(), nil
}
