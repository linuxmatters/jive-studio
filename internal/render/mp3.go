package render

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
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
		return receipt{}, locale.Error(i18n.Message{ID: "choose-a-non-empty-mp3-file", Other: "choose a non-empty MP3 file"})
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
		return m, locale.Error(i18n.Message{
			ID:    "this-export-belongs-to-an-earlier-edit",
			Other: "this export belongs to an earlier edit",
		})
	}
	length, err := media.MP3Duration(ctx, path)
	if err != nil {
		return m, err
	}
	current, err := mp3Stamp(path)
	if err != nil || current != stamp {
		return m, locale.Error(i18n.Message{
			ID:    "mp3-changed-during-measurement",
			Other: "MP3 changed during measurement",
		})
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
		out.Status = locale.Say(i18n.Message{
			ID:    "cannot-check-local-mp3-records",
			Other: "Cannot check local MP3 records",
		})
		return out
	}
	f, verified := VerifiedMP3(s, path)
	// Older receipts stored the edit key only in the project.
	if verified && f.Key == "" && m.Selected == "" && m.Bytes == f.Bytes && m.Duration == f.Duration && m.Modified == f.Modified.UnixNano() {
		f.Key = m.Key
	}
	if verified && f.Key == key && f.Bytes > 0 && f.Duration > 0 {
		out.Status, out.Verified = locale.Say(i18n.Message{
			ID:          "verified-studio-export",
			Description: "The status of an MP3 file: Studio made it, and nothing changed it.",
			Other:       "Verified Studio export",
		}), true
		out.Measurement = review.MP3Measurement{Key: key, Bytes: f.Bytes, Duration: f.Duration, Modified: f.Modified.UnixNano()}
		return out
	}
	if m.Selected != "" {
		out.Name = filepath.Base(m.Selected)
	}
	if m.Bytes > 0 && m.Key != key {
		out.Status = locale.Say(i18n.Message{
			ID:    "mp3-out-of-date-after-changes-to-this",
			Other: "MP3 out of date after changes to this episode",
		})
		return out
	}
	if selection := h.Selection; m.Selected != "" && selection != nil &&
		startedFrom(s, selection.Project) &&
		filepath.Base(selection.Path) == m.Selected && selection.Stamp.Modified == m.Modified && selection.Stamp.Bytes == m.Bytes {
		current, err := mp3Stamp(selection.Path)
		switch {
		case errors.Is(err, os.ErrNotExist):
			out.Status = locale.Say(i18n.Message{ID: "selected-mp3-is-missing", Other: "Selected MP3 is missing"})
		case err != nil || current != selection.Stamp:
			out.Status = locale.Say(i18n.Message{ID: "selected-mp3-has-changed", Other: "Selected MP3 has changed"})
		default:
			out.Status, out.Measurement = locale.Say(i18n.Message{
				ID:    "selected-mp3-not-verified-by-studio",
				Other: "Selected MP3 · not verified by Studio",
			}), m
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
		out.Status = locale.Say(i18n.Message{
			ID:    "mp3-out-of-date-in-this-folder",
			Other: "MP3 out of date in this folder",
		})
	case recorded && h.localTo(s) && !verified:
		out.Status = locale.Say(i18n.Message{ID: "exported-mp3-has-changed", Other: "Exported MP3 has changed"})
		if !f.exists {
			out.Status = locale.Say(i18n.Message{ID: "exported-mp3-is-missing", Other: "Exported MP3 is missing"})
		}
	case m.Bytes > 0 && m.Duration > 0:
		out.Status, out.Measurement = locale.Say(i18n.Message{
			ID:          "saved-with-project",
			Description: "The size and the duration of the MP3 file come from the project.",
			Other:       "Saved with project",
		}), m
		if f.exists {
			out.Status = strings.Join([]string{out.Status, locale.Say(i18n.Message{
				ID:          "local-file-not-verified",
				Description: "It follows another fact on the same line, so it starts with a small letter.",
				Other:       "local file not verified",
			})}, " · ")
		}
	case f.exists:
		out.Status = locale.Say(i18n.Message{
			ID:    "file-not-verified-locate-it-to-measure",
			Other: "File not verified · locate it to measure",
		})
	default:
		out.Status = locale.Say(i18n.Message{
			ID:          "mp3-not-measured",
			Description: "Studio does not know the size and the duration of the MP3 file yet.",
			Other:       "MP3 not measured",
		})
	}
	return out
}
