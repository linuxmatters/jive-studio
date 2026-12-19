//go:build crispasr && cgo

package transcription

import (
	"context"
	"encoding/binary"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

// Transcript times are relative to the source, before any sync or edits.
type Transcript struct {
	Track      string
	DurationMS int64
	Words      []Word
}

// Word keeps untimed speech visible without inventing a cut point.
type Word struct {
	Text    string
	StartMS *int64
	EndMS   *int64
}

const sampleRate = 16000

func decode(ctx context.Context, path string, limit time.Duration) ([]float32, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	args := []string{"-nostdin", "-v", "error", "-protocol_whitelist", "file", "-i", path}
	if limit > 0 {
		args = append(args, "-t", strconv.FormatFloat(limit.Seconds(), 'f', -1, 64))
	}
	args = append(args, "-ac", "1", "-ar", strconv.Itoa(sampleRate), "-f", "f32le", "pipe:1")
	raw, err := exec.CommandContext(ctx, "ffmpeg", args...).Output()
	if err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("no audio in %s", path)
	}
	pcm := make([]float32, len(raw)/4)
	_, err = binary.Decode(raw, binary.LittleEndian, pcm)
	return pcm, err
}

// Split at the centre of the quietest 100 ms in the last five seconds
// of a 30 s window. Both models receive every sample exactly once.
func chunkSize(pcm []float32) int {
	const (
		window = 30 * sampleRate
		step   = sampleRate / 10
	)
	if len(pcm) <= window {
		return len(pcm)
	}
	best, lowest := 0, float32(0)
	for end := window; end > window-5*sampleRate; end -= step {
		var energy float32
		for _, sample := range pcm[end-step : end] {
			energy += sample * sample
		}
		if best == 0 || energy < lowest {
			best, lowest = end-step/2, energy
		}
	}
	return best
}

func sourceWord(text string, offset, samples int, startCS, endCS int64) Word {
	word := Word{Text: text}
	if startCS < 0 || endCS <= startCS || endCS*10 > int64(samples)*1000/sampleRate {
		return word
	}
	base := int64(offset) * 1000 / sampleRate
	start, end := base+startCS*10, base+endCS*10
	word.StartMS, word.EndMS = &start, &end
	return word
}
