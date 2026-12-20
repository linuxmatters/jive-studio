package review

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os/exec"
	"slices"
	"strings"
	"unicode"

	"github.com/linuxmatters/jive-studio/internal/transcription"
)

// Only the leader says all four numbers. Do not use the earlier instruction
// to count to four as the cue for the other microphones.
func countIn(words []transcription.Word) int64 {
	var cue int64
next:
	for i := 3; i < len(words); i++ {
		for j, number := range [...]string{"one", "two", "three", "four"} {
			w := words[i-3+j]
			if w.StartMS == nil || !strings.EqualFold(strings.TrimFunc(w.Text, unicode.IsPunct), number) {
				continue next
			}
		}
		if cue != 0 {
			return 0
		}
		cue = *words[i].StartMS
	}
	return cue
}

func analyse(ctx context.Context, path string, words []transcription.Word, cueMS int64) (Sound, error) {
	cmd := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-v", "error", "-protocol_whitelist", "file",
		"-i", path, "-ac", "1", "-ar", "44100", "-f", "s16le", "pipe:1")
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return Sound{}, err
	}
	if err := cmd.Start(); err != nil {
		return Sound{}, err
	}
	var sound Sound
	var samples int64
	var pcm [441]int16 // 10 ms at the source sample rate
	var block [len(pcm) * 2]byte
	reader := bufio.NewReader(pipe)
	for {
		n, readErr := io.ReadFull(reader, block[:])
		if readErr == io.EOF {
			break
		}
		if readErr != nil && readErr != io.ErrUnexpectedEOF {
			err = readErr
			break
		}
		frame := pcm[:(n+1)/2]
		if _, err = binary.Decode(block[:n], binary.LittleEndian, frame); err != nil {
			break
		}
		var energy float64
		for _, sample := range frame {
			v := float64(sample) / 32768
			energy += v * v
		}
		sound.Levels = append(sound.Levels, max(-120, 10*math.Log10(energy/float64(len(frame)))))
		samples += int64(len(frame))
	}
	pipe.Close()
	if waitErr := cmd.Wait(); err == nil {
		err = waitErr
	}
	if err != nil {
		return Sound{}, fmt.Errorf("decode %s: %w", path, err)
	}
	if samples == 0 {
		return Sound{}, fmt.Errorf("no audio in %s", path)
	}
	sound.DurationMS = samples * 1000 / 44100
	sound.SyncMS = cueOnset(words, cueMS, sound.Levels)
	return sound, nil
}

func cueOnset(words []transcription.Word, cueMS int64, levels []float64) int64 {
	if cueMS == 0 {
		return 0
	}
	var start int64
	for _, w := range words {
		if w.StartMS == nil || *w.StartMS < cueMS-1000 || *w.StartMS > cueMS+1000 {
			continue
		}
		if strings.EqualFold(strings.TrimFunc(w.Text, unicode.IsPunct), "four") {
			if start != 0 {
				return 0
			}
			start = *w.StartMS
		}
	}
	if start == 0 {
		return 0
	}
	// Look for a single rise from quiet into sustained sound. The transcript
	// can place the end inside the first syllable, so do not clip to that end.
	var onset int64
	for i := max(5, start/10-25); i <= min(int64(len(levels))-20, start/10+25); i++ {
		after := levels[i : i+20]
		if slices.Max(levels[i-5:i]) < -60 && slices.Min(after) >= -60 && slices.Max(after) >= -23 {
			if onset != 0 {
				return 0
			}
			onset = i * 10
		}
	}
	return onset
}
