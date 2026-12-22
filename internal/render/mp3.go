package render

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/linuxmatters/jive-studio/internal/review"
	"golang.org/x/sys/unix"
)

// A producer's selection is a local measurement, never an export receipt.
type mp3Selection struct {
	Project, Path string
	Stamp         receipt
}

func mp3Stamp(path string) (receipt, error) {
	var st unix.Stat_t
	if err := unix.Stat(path, &st); err != nil {
		return receipt{}, err
	}
	if st.Mode&unix.S_IFMT != unix.S_IFREG || st.Size <= 0 {
		return receipt{}, errors.New("choose a non-empty MP3 file")
	}
	return fileStamp(&st), nil
}

func MeasureMP3(ctx context.Context, s *review.Session, path string) (review.MP3Measurement, error) {
	var m review.MP3Measurement
	stamp, err := mp3Stamp(path)
	if err != nil {
		return m, err
	}
	m.Key = s.MP3Key()
	if f, ok := VerifiedMP3(s, path); ok && f.Key != "" && f.Key != m.Key {
		return m, errors.New("this export belongs to an earlier edit")
	}
	out, err := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-protocol_whitelist", "file", //nolint:gosec // Local file from the chooser, no shell.
		"-format_whitelist", "mp3", "-select_streams", "a:0", "-show_entries", "stream=codec_name:format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1", "-i", path).Output()
	duration, ok := strings.CutPrefix(strings.TrimSpace(string(out)), "mp3\n")
	length, parseErr := time.ParseDuration(duration + "s")
	if err != nil || !ok || parseErr != nil || length <= 0 {
		return m, errors.New("cannot read MP3 audio and duration")
	}
	current, err := mp3Stamp(path)
	if err != nil || current != stamp {
		return m, errors.New("MP3 changed during measurement")
	}
	h, err := readExports(s)
	if err != nil {
		return m, err
	}
	h.Selection = &mp3Selection{Project: projectLocation(s), Path: path, Stamp: stamp}
	m.Selected, m.Bytes, m.Modified, m.Duration = filepath.Base(path), stamp.Bytes, stamp.Modified, length
	return m, h.save()
}

type NotesMP3 struct {
	Name, Status string
	Measurement  review.MP3Measurement
	Verified     bool
}

// ResolveMP3 checks the destination even when MP3 is not selected for the
// next export. A matching filename alone never supplies measurements.
func ResolveMP3(s *review.Session, dir string) NotesMP3 {
	p := s.Publication
	m, key := p.MP3, s.MP3Key()
	out := NotesMP3{Name: p.Base() + ".mp3"}
	path := filepath.Join(dir, out.Name)
	h, err := readExports(s)
	if err != nil {
		out.Status = "Cannot check local MP3 records"
		return out
	}
	f, verified := VerifiedMP3(s, path)
	// Older receipts stored the edit key only in the project.
	if verified && f.Key == "" && m.Selected == "" && m.Bytes == f.Bytes && m.Duration == f.Duration && m.Modified == f.Modified.UnixNano() {
		f.Key = m.Key
	}
	if verified && f.Key == key && f.Bytes > 0 && f.Duration > 0 {
		out.Status, out.Verified = "Verified Studio export", true
		out.Measurement = review.MP3Measurement{Key: key, Bytes: f.Bytes, Duration: f.Duration, Modified: f.Modified.UnixNano()}
		return out
	}
	if m.Selected != "" {
		out.Name = filepath.Base(m.Selected)
	}
	if m.Bytes > 0 && m.Key != key {
		out.Status = "MP3 out of date after changes to this episode"
		return out
	}
	if selection := h.Selection; m.Selected != "" && selection != nil &&
		(selection.Project == projectLocation(s) || selection.Project == s.Tracks[0].File) &&
		filepath.Base(selection.Path) == m.Selected && selection.Stamp.Modified == m.Modified && selection.Stamp.Bytes == m.Bytes {
		current, err := mp3Stamp(selection.Path)
		switch {
		case errors.Is(err, os.ErrNotExist):
			out.Status = "Selected MP3 is missing"
		case err != nil || current != selection.Stamp:
			out.Status = "Selected MP3 has changed"
		default:
			out.Status, out.Measurement = "Selected MP3 · not verified by Studio", m
		}
		return out
	}
	_, recorded := h.Files[path]
	// Switching folders must not revive measurements from a removed file.
	last := h.Files[h.MP3]
	if !recorded && h.localTo(s) && m.Selected == "" && m.Bytes > 0 && last.Modified == m.Modified && last.Bytes == m.Bytes {
		if previous, valid := VerifiedMP3(s, h.MP3); !valid {
			f, recorded = previous, true
		}
	}
	switch {
	case verified && f.Key != "":
		out.Status = "MP3 out of date in this folder"
	case recorded && h.localTo(s) && !verified:
		out.Status = "Exported MP3 has changed"
		if !f.exists {
			out.Status = "Exported MP3 is missing"
		}
	case m.Bytes > 0 && m.Duration > 0:
		out.Status, out.Measurement = "Saved with project", m
		if f.exists {
			out.Status += " · local file not verified"
		}
	case f.exists:
		out.Status = "File not verified · locate it to measure"
	default:
		out.Status = "MP3 not measured"
	}
	return out
}
