package render

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/review"
)

func (c Chapter) milliseconds() int {
	if c.afterAdvert {
		return int(math.Ceil(c.Start * 1000))
	}
	return int(math.Round(c.Start * 1000))
}

// FFmpeg rounds the seconds separately from the fraction when it maps
// Opus chapters. Write the Xiph time before its name in both containers.
func xiphChapters(list []Chapter) []string {
	var tags []string
	for i, c := range list {
		key := fmt.Sprintf("CHAPTER%03d", i+1)
		tags = append(tags, "-metadata", key+"="+stamp(c.milliseconds()), "-metadata", key+"NAME="+c.Title)
	}
	return tags
}

func (m *programmeMaster) mediaOptions(s *review.Session, path string, captions bool) (inputs, maps []string, warning string, err error) {
	ext := filepath.Ext(path)
	index := 1 // WAV, plus the raw video or the attached cover.
	if ext == ".mp4" || ext != ".opus" && len(Metadata(Details(s)).Cover()) != 0 {
		index++
	}
	var warnings []string
	list, err := Chapters(s, m.arrangement, m.rate)
	switch {
	case err != nil:
		warnings = append(warnings, "Chapters omitted: "+err.Error())
	case len(list) == 0:
	case ext == ".opus":
		maps = xiphChapters(list)
	case (ext == ".mp4" || ext == ".m4a") && list[0].Start != 0:
		// QuickTime moves the first chapter to zero. Add only Nero after encoding.
	default:
		var metadata strings.Builder
		metadata.WriteString(";FFMETADATA1\n")
		escape := strings.NewReplacer("\\", "\\\\", "=", "\\=", ";", "\\;", "#", "\\#")
		for i, c := range list {
			end := media.Frames(m.arrangement.Frames, m.rate, 1000)
			if i+1 < len(list) {
				end = list[i+1].milliseconds()
			}
			fmt.Fprintf(&metadata, "[CHAPTER]\nTIMEBASE=1/1000\nSTART=%d\nEND=%d\ntitle=%s\n",
				c.milliseconds(), end, escape.Replace(c.Title))
		}
		file := path + ".ffmeta"
		if err := os.WriteFile(file, []byte(metadata.String()), 0o600); err != nil {
			return nil, nil, "", err
		}
		inputs = append(inputs, "-f", "ffmetadata", "-i", "file:"+file)
		maps = append(maps, "-map_chapters", strconv.Itoa(index))
		index++
	}
	if ext == ".mp4" && captions {
		cues, note := transcript(s, m.arrangement, m.rate, true)
		if note != "" {
			warnings = append(warnings, note)
		}
		if len(cues) > 0 {
			file := path + ".vtt"
			if err := os.WriteFile(file, webVTT(cues, m.rate, true), 0o600); err != nil {
				return nil, nil, "", err
			}
			inputs = append(inputs, "-f", "webvtt", "-i", "file:"+file)
			maps = append(maps, "-map", strconv.Itoa(index)+":s", "-c:s", "mov_text", "-disposition:s", "0",
				"-metadata:s:s:0", "handler_name=Captions")
		}
	}
	return inputs, maps, strings.Join(warnings, ". "), nil
}

// NeroChapterWarning reports a known omission before M4A or MP4 export.
// Later starts require Nero alone, with one byte per count and title length.
func NeroChapterWarning(list []Chapter) string {
	if len(list) == 0 || list[0].Start == 0 {
		return ""
	}
	if len(list) > math.MaxUint8 || slices.ContainsFunc(list, func(c Chapter) bool { return len(c.Title) > math.MaxUint8 }) {
		return "Chapters omitted: without an opening title, Nero allows 255 chapters and 255 bytes per title"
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
	const omitted = "Chapters omitted: cannot append Nero chapters to this file. Name the opening segment in Running order"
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
	list, err := Chapters(s, m.arrangement, m.rate)
	if err != nil {
		return "Chapters omitted: " + err.Error(), nil
	}
	if len(list) == 0 {
		return "", nil
	}
	tagged := path + ".tagged.flac"
	args := []string{
		"-nostdin", "-v", "error", "-xerror", "-n", "-i", "file:" + path,
		"-map", "0:a", "-c:a", "copy", "-map_metadata:g", "-1",
	}
	args = append(args, xiphChapters(list)...)
	args = append(args, "file:"+tagged)
	if err := exec.CommandContext(ctx, "ffmpeg", args...).Run(); err != nil {
		return "FLAC chapters omitted: could not copy chapter tags", ctx.Err()
	}
	var want strings.Builder
	for _, c := range list {
		fmt.Fprintf(&want, "%.6f\n%s\n", float64(c.milliseconds())/1000, c.Title)
	}
	got, err := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-show_entries", "chapter=start_time:chapter_tags=title", //nolint:gosec // Private staging file, no shell.
		"-of", "default=nokey=1:noprint_wrappers=1", "file:"+tagged).Output()
	if err != nil || string(got) != want.String() {
		return "FLAC chapters omitted: chapter titles or times could not be verified", ctx.Err()
	}
	hashes, err := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-v", "error", "-xerror", "-i", "file:"+path, //nolint:gosec // Both inputs are private staging files.
		"-i", "file:"+tagged, "-map", "0:a", "-map", "1:a", "-c:a", "copy", "-f", "streamhash", "-").Output()
	lines := strings.Fields(string(hashes))
	if err != nil || len(lines) != 2 || strings.TrimPrefix(lines[0], "0,a,") != strings.TrimPrefix(lines[1], "1,a,") {
		return "FLAC chapters omitted: lossless audio could not be verified", ctx.Err()
	}
	return "", os.Rename(tagged, path)
}
