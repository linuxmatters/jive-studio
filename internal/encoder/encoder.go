package encoder

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

//go:embed linuxmatters-3000x3000.png
var cover []byte

type Metadata struct {
	LinuxMatters              bool
	Show, Number, Title, Date string
}

type Tag struct {
	Key, Value string
}

func (m Metadata) Cover() []byte {
	if m.LinuxMatters {
		return cover
	}
	return nil
}

func (m Metadata) Tags() []Tag {
	var tags []Tag
	add := func(key, value string) {
		if value != "" {
			tags = append(tags, Tag{key, value})
		}
	}
	if m.Title != "" && m.Number != "" {
		m.Title = m.Number + ": " + m.Title
	}
	var comment string
	if m.LinuxMatters {
		m.Show = "Linux Matters"
		comment = "https://linuxmatters.sh"
		if date, err := time.Parse(time.DateOnly, m.Date); err == nil {
			m.Date = date.Format("2006-01")
		}
	}
	add("title", m.Title)
	add("artist", m.Show)
	add("album", m.Show)
	add("date", m.Date)
	add("comment", comment)
	add("track", m.Number)
	return tags
}

var formatPresets = map[string]struct {
	codec, rate, sampleFormat  string
	monoBitrate, stereoBitrate string
	coverCapable               bool
	options                    []string
}{
	".mp3":  {"libmp3lame", "44100", "s16p", "112k", "192k", true, []string{"-compression_level:a", "3", "-cutoff:a", "20500", "-id3v2_version", "4"}},
	".m4a":  {"aac", "44100", "fltp", "64k", "128k", true, []string{"-profile:a", "aac_low"}},
	".opus": {"libopus", "48000", "flt", "32k", "48k", false, []string{"-vbr", "on", "-compression_level:a", "10"}},
}

// Encode writes one staged output and measures the MP3 enclosure for show notes.
func Encode(ctx context.Context, master, path string, channels int, metadata Metadata) (time.Duration, error) {
	ext := filepath.Ext(path)
	preset, ok := formatPresets[ext]
	if !ok {
		return 0, fmt.Errorf("unsupported podcast format %q", ext)
	}
	bitrate := preset.monoBitrate
	if channels == 2 {
		bitrate = preset.stereoBitrate
	} else if channels != 1 {
		return 0, fmt.Errorf("invalid channel count: %d", channels)
	}

	args := []string{"-nostdin", "-v", "error", "-xerror", "-n", "-f", "wav", "-i", "file:" + master}
	picture := metadata.Cover()
	if preset.coverCapable && len(picture) != 0 {
		args = append(args, "-f", "png_pipe", "-i", "pipe:0", "-map", "0:a", "-map", "1:v", "-c:v", "copy", "-disposition:v", "attached_pic")
	} else {
		picture = nil
	}
	args = append(args, "-c:a", preset.codec, "-b:a", bitrate, "-ac", strconv.Itoa(channels),
		"-af", "aresample="+preset.rate+":async=1", "-sample_fmt:a", preset.sampleFormat, "-map_metadata", "-1")
	args = append(args, preset.options...)
	for _, tag := range metadata.Tags() {
		args = append(args, "-metadata", tag.Key+"="+tag.Value)
	}
	output := "file:" + path
	args = append(args, output)
	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	cmd.Stdin = bytes.NewReader(picture)
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return 0, ctx.Err()
	}
	if err != nil {
		return 0, fmt.Errorf("encode %s: %w: %s", ext, err, bytes.TrimSpace(out))
	}
	// FFmpeg 9 can refuse an existing output with -n but still exit zero.
	if len(out) != 0 {
		return 0, fmt.Errorf("encode %s: %s", ext, bytes.TrimSpace(out))
	}
	if ext != ".mp3" {
		return 0, nil
	}
	out, err = exec.CommandContext(ctx, "ffprobe", "-v", "error", "-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1", output).Output()
	if err != nil {
		return 0, fmt.Errorf("measure MP3 duration: %w", err)
	}
	return time.ParseDuration(strings.TrimSpace(string(out)) + "s")
}
