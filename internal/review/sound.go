package review

import (
	"context"
	"math"
	"slices"
	"strings"
	"unicode"

	"github.com/linuxmatters/jive-studio/internal/language"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

// Only the leader says all four numbers. Do not use the earlier instruction
// to count to four as the cue for the other microphones.
func countIn(code string, words []transcription.Word) int64 {
	speech, keys := language.SpeechOf(code), spoken(words)
	var cue int64
next:
	for i := range words {
		at := i // The place of the last number.
		for number, next := 1, i; number <= 4; number++ {
			n := speech.Number(keys[next:], number)
			if n == 0 {
				continue next
			}
			at, next = next, next+n
		}
		if cue != 0 {
			return 0
		}
		cue = *words[at].StartMS
	}
	return cue
}

// Lists the words as the language rules expect them. A word without a time is
// empty, because it cannot carry a cue.
func spoken(words []transcription.Word) []string {
	keys := make([]string, len(words))
	for i, w := range words {
		if w.StartMS != nil {
			keys[i] = strings.ToLower(strings.TrimFunc(w.Text, unicode.IsPunct))
		}
	}
	return keys
}

// Analyse measures the source on its own clock, before adding a sync delay.
func Analyse(ctx context.Context, path string) (Sound, error) {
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
	return sound, nil
}

// loudness measures one microphone, so that a quiet recording gets the same
// suggestions as a loud one. Speech is the median level inside the words.
// Silence is below quiet, which stays above the usual noise between the words.
func loudness(words []transcription.Word, levels []float64) (speech, quiet float64) {
	inside := make([]bool, len(levels))
	var spoken, between []float64
	for _, w := range words {
		if w.StartMS == nil || w.EndMS == nil {
			continue
		}
		for t := *w.StartMS / 10; t < min(*w.EndMS/10, int64(len(levels))); t++ {
			inside[t] = true
			if *w.EndMS-*w.StartMS <= 1500 { // Not stretched over silence.
				spoken = append(spoken, levels[t])
			}
		}
	}
	for t, level := range levels {
		if !inside[t] {
			between = append(between, level)
		}
	}
	speech, noise := -20.0, -120.0 // Speech in a prepared recording, and digital silence.
	if len(between) > 0 {
		slices.Sort(between)
		noise = between[len(between)/2]
	}
	if len(spoken) > 0 {
		slices.Sort(spoken)
		// The recogniser can write a word where nobody speaks.
		if level := spoken[len(spoken)/2]; level >= noise+15 {
			speech = level
		}
	}
	return speech, max(speech-30, min(noise+15, speech-15))
}

func (t Track) loudness() (speech, quiet float64) { return loudness(t.Words, t.Sound.Levels) }

// The recogniser can stretch a word over seconds of silence. A cut would then
// remove other people's speech. Keep the loudest sound in such a word. A word
// with no sound at all keeps its time, because its place is only a guess.
func fitWords(words []transcription.Word, levels []float64) {
	const gap = 50 // 500 ms of silence.
	_, quiet := loudness(words, levels)
	for i, w := range words {
		if w.StartMS == nil || w.EndMS == nil {
			continue
		}
		var from, to int64 // The loudest sound, in 10 ms blocks.
		var best, energy float64
		first, last := int64(-1), int64(-1) // The current sound.
		silence := false
		begin, end := *w.StartMS/10, min((*w.EndMS+9)/10, int64(len(levels)))
		for t := begin; t < end; t++ {
			if levels[t] < quiet {
				silence = silence || t-max(last, begin-1) >= gap
				continue
			}
			if first < 0 || t-last > gap {
				first, energy = t, 0
			}
			last = t
			energy += math.Pow(10, levels[t]/10)
			if energy > best {
				best, from, to = energy, first, t+1
			}
		}
		if silence && best > 0 {
			start, stop := max(*w.StartMS, from*10), min(*w.EndMS, to*10)
			words[i].StartMS, words[i].EndMS = &start, &stop
		}
	}
}

const cueBlocks = 20 // 200 ms of sustained sound

func cueOnset(code string, words []transcription.Word, cueMS int64, levels []float64) int64 {
	if cueMS == 0 {
		return 0
	}
	speech, keys := language.SpeechOf(code), spoken(words)
	var start int64
	for i, w := range words {
		if w.StartMS == nil || *w.StartMS < cueMS-1000 || *w.StartMS > cueMS+1000 {
			continue
		}
		if speech.Number(keys[i:], 4) > 0 {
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
func spokenCue(code string, words []transcription.Word, cueMS int64, levels []float64) int64 {
	return vowelOnset(cueOnset(code, words, cueMS, levels), levels)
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
