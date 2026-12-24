package render

import (
	"context"
	"encoding/binary"
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

func (c Chapter) milliseconds() int {
	if c.afterAdvert {
		return int(math.Ceil(c.Start * 1000))
	}
	return int(math.Round(c.Start * 1000))
}

func (m *programmeMaster) mediaOptions(s *review.Session, path string, captions bool) (media.Timeline, string) {
	ext := filepath.Ext(path)
	var timeline media.Timeline
	var warnings []string
	list, err := Chapters(s, m.arrangement, m.rate)
	switch {
	case err != nil:
		warnings = append(warnings, locale.Say(i18n.Message{ID: "chapters-omitted", Other: "Chapters omitted: {{.Error}}"}, locale.With{"Error": err}))
	case len(list) == 0:
	case (ext == ".mp4" || ext == ".m4a") && list[0].Start != 0:
		// QuickTime moves the first chapter to zero. Add only Nero after encoding.
	default:
		timeline.Xiph = ext == ".opus" || ext == ".flac"
		for i, c := range list {
			end := media.Frames(m.arrangement.Frames, m.rate, 1000)
			if i+1 < len(list) {
				end = list[i+1].milliseconds()
			}
			timeline.Chapters = append(timeline.Chapters, media.Interval{StartMS: c.milliseconds(), EndMS: end, Text: c.Title})
		}
	}
	if ext == ".mp4" && captions {
		cues, note := transcript(s, m.arrangement, m.rate, true)
		if note != "" {
			warnings = append(warnings, note)
		}
		timeline.Captions = movieCaptions(cues, m.rate)
	}
	return timeline, locale.Sentences(warnings)
}

// NeroChapterWarning reports a known omission before M4A or MP4 export.
// Later starts require Nero alone, with one byte per count and title length.
func NeroChapterWarning(list []Chapter) string {
	if len(list) == 0 || list[0].Start == 0 {
		return ""
	}
	if len(list) > math.MaxUint8 || slices.ContainsFunc(list, func(c Chapter) bool { return len(c.Title) > math.MaxUint8 }) {
		return locale.Say(i18n.Message{
			ID:          "chapters-omitted-nero-limit",
			Description: "Nero is a format for chapters in an M4A file.",
			Other:       "Chapters omitted: without an opening title, Nero allows 255 chapters and 255 bytes per title",
		})
	}
	return ""
}

// FFmpeg can disable Nero chapters but not the QuickTime track. Append a
// Nero chpl only to the final moov/udta in our staged, unfragmented files.
// No media bytes move, so the existing sample offsets stay valid.
func (m *programmeMaster) tagLateChapters(s *review.Session, path string) (warning string, err error) {
	list, err := Chapters(s, m.arrangement, m.rate)
	if err != nil || len(list) == 0 || list[0].Start == 0 {
		return "", nil // mediaOptions has already handled these cases.
	}
	if warning := NeroChapterWarning(list); warning != "" {
		return warning, nil
	}
	chpl := make([]byte, 17)
	copy(chpl[4:], "chpl")
	chpl[8], chpl[16] = 1, byte(len(list)) //nolint:gosec // NeroChapterWarning checked the chapter count.
	for _, c := range list {
		// Nero timestamps count 100 ns ticks. The title length counts UTF-8 bytes.
		chpl = binary.BigEndian.AppendUint64(chpl, uint64(math.Round(c.Start*1e7)))
		chpl = append(chpl, byte(len(c.Title))) //nolint:gosec // NeroChapterWarning checked each title length.
		chpl = append(chpl, c.Title...)
	}
	binary.BigEndian.PutUint32(chpl, uint32(len(chpl))) //nolint:gosec // At most 17 + 255*(9+255) bytes.
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	end := info.Size()
	omitted := locale.Say(i18n.Message{
		ID:          "chapters-omitted-nero",
		Description: "Nero is a format for chapters in an M4A file.",
		Other:       "Chapters omitted: cannot append Nero chapters to this file. Name the opening segment in Running order",
	})
	var at int64
	var offsets [2]int64
	var header [8]byte
	for i, name := range []string{"moov", "udta"} {
		for {
			if end-at < 8 {
				return omitted, nil
			}
			if _, err := f.ReadAt(header[:], at); err != nil {
				return "", err
			}
			size := int64(binary.BigEndian.Uint32(header[:]))
			if size < 8 || size > end-at {
				return omitted, nil
			}
			if string(header[4:]) == name {
				if size != end-at || size+int64(len(chpl)) > math.MaxUint32 {
					return omitted, nil
				}
				offsets[i] = at
				at += 8
				break
			}
			at += size
		}
	}
	if _, err := f.WriteAt(chpl, end); err != nil {
		return "", err
	}
	for _, offset := range offsets {
		binary.BigEndian.PutUint32(header[:], uint32(end-offset+int64(len(chpl)))) //nolint:gosec // Both expanded sizes passed the uint32 check.
		if _, err := f.WriteAt(header[:4], offset); err != nil {
			return "", err
		}
	}
	return "", nil
}

// Keep the original unless the titles, times and audio packets all match.
func (m *programmeMaster) tagFLAC(ctx context.Context, s *review.Session, path string) (string, error) {
	timeline, warning := m.mediaOptions(s, path, false)
	if len(timeline.Chapters) == 0 {
		return warning, nil
	}
	tagged := path + ".tagged.flac"
	if err := timeline.CopyFLAC(ctx, path, tagged); err != nil {
		return locale.Say(i18n.Message{ID: "flac-chapters-omitted", Other: "FLAC chapters omitted: {{.Error}}"}, locale.With{"Error": err}), ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return "", os.Rename(tagged, path)
}
