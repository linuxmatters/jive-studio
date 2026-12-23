package review

import (
	"context"
	"math"
	"slices"
	"strings"
	"unicode"

	"github.com/linuxmatters/jive-studio/internal/media"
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

// Analyse measures the source on its own clock, before adding a sync delay.
func Analyse(ctx context.Context, path string, words []transcription.Word, cueMS int64) (Sound, error) {
	const rate = 44100
	pcm, err := media.Load(ctx, media.File(path), rate)
	if err != nil {
		return Sound{}, err
	}
	sound := Sound{DurationMS: int64(len(pcm)) * 1000 / rate}
	for frame := range slices.Chunk(pcm, rate/100) {
		var energy float64
		for _, sample := range frame {
			v := float64(sample)
			energy += v * v
		}
		sound.Levels = append(sound.Levels, max(-120, 10*math.Log10(energy/float64(len(frame)))))
	}
	sound.SyncMS = cueOnset(words, cueMS, sound.Levels)
	return sound, nil
}

const cueBlocks = 20 // 200 ms of sustained sound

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
	return soundOnset(start, levels)
}

func soundOnset(start int64, levels []float64) int64 {
	// Look for a single rise from quiet into sustained sound. The transcript
	// can place the end inside the first syllable, so do not clip to that end.
	var onset int64
	for i := max(5, start/10-25); i <= min(int64(len(levels))-cueBlocks, start/10+25); i++ {
		after := levels[i : i+cueBlocks]
		if slices.Max(levels[i-5:i]) < -60 && slices.Min(after) >= -60 && slices.Max(after) >= -23 {
			if onset != 0 {
				return 0
			}
			onset = i * 10
		}
	}
	return onset
}

// The /f/ in "four" varies in length and level. Align the first
// sustained rise into the vowel rather than the start of the hiss.
func spokenCue(words []transcription.Word, cueMS int64, levels []float64) int64 {
	return vowelOnset(cueOnset(words, cueMS, levels), levels)
}

// SyncOnset finds the sync point for a word that the producer chose. The word
// time is an estimate, so two microphones can differ by 60 ms. It returns zero
// when the word does not start clearly from quiet.
func SyncOnset(start int64, levels []float64) int64 {
	at := vowelOnset(soundOnset(start, levels), levels)
	if at < start-50 {
		return 0 // An earlier rise belongs to the previous word.
	}
	return at
}

func vowelOnset(onset int64, levels []float64) int64 {
	if onset == 0 {
		return 0
	}
	blocks := levels[onset/10 : onset/10+cueBlocks]
	threshold := slices.Max(blocks) - 12
	for i := range len(blocks) - 1 {
		if min(blocks[i], blocks[i+1]) >= threshold {
			return onset + int64(i)*10
		}
	}
	return 0
}
