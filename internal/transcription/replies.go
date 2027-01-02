package transcription

import (
	"math"
	"slices"
	"strings"
	"unicode"

	"github.com/linuxmatters/jive-studio/internal/language"
)

const sampleRate = 16000 // The recogniser needs this rate.

// The recogniser misses many short replies in a part of 30 seconds, but hears
// them alone. The values come from a trial on two episodes.
const (
	soundBlock = sampleRate / 200       // 5 ms.
	leastSound = 20                     // Blocks of sound in a reply.
	soundGap   = 24                     // Blocks between two sounds of one reply.
	wordEdge   = 60 * sampleRate / 1000 // The recogniser can end a word early.
	clipEdge   = sampleRate / 10
	silence    = 30 // dB below loud speech. In a trial on three episodes, every part with words had sound within 9 dB.
	leastWord  = 4  // Blocks of sound. A shorter sound is a click.
)

// stretch is sound without a word, in samples. The clip has a short margin.
type stretch struct {
	start, end         int
	clipStart, clipEnd int
	heard              []Word
}

// loudness returns the level of each block in dB, and the level of loud speech.
// That is infinite for a track without sound, so no block comes near it.
func loudness(pcm []float32) (levels []float64, speech float64) {
	levels = make([]float64, len(pcm)/soundBlock)
	var loud []float64
	for i := range levels {
		var energy float64
		for _, v := range pcm[i*soundBlock : (i+1)*soundBlock] {
			energy += float64(v) * float64(v)
		}
		levels[i] = 10 * math.Log10(energy/soundBlock+1e-12)
		if levels[i] > -100 {
			loud = append(loud, levels[i])
		}
	}
	if len(loud) == 0 {
		return levels, math.Inf(1)
	}
	slices.Sort(loud)
	return levels, loud[97*len(loud)/100]
}

// silent reports that a part has no sound, except clicks.
func silent(levels []float64, speech float64) bool {
	sound := 0
	for _, level := range levels {
		if level > speech-silence {
			sound++
		}
	}
	return sound < leastWord
}

// unheard finds the sound between the words. A word without a time can be
// anywhere between its neighbours, so skip the sound there.
func unheard(pcm []float32, words []Word) []stretch {
	levels, speech := loudness(pcm)
	limit := speech - 22

	var found []stretch
	between := func(from, to int) {
		first, last, sound := 0, 0, 0
		add := func() {
			if sound >= leastSound {
				s := stretch{start: first * soundBlock, end: (last + 1) * soundBlock}
				s.clipStart, s.clipEnd = max(from, s.start-clipEdge), min(to, s.end+clipEdge)
				found = append(found, s)
			}
			sound = 0
		}
		lead, tail := wordEdge, wordEdge
		if from == 0 {
			lead = 0
		}
		if to == len(pcm) {
			tail = 0
		}
		for i := (from + lead + soundBlock - 1) / soundBlock; (i+1)*soundBlock <= to-tail; i++ {
			if levels[i] <= limit {
				continue
			}
			if sound > 0 && i-last > soundGap {
				add()
			}
			if sound == 0 {
				first = i
			}
			last = i
			sound++
		}
		add()
	}
	from, known := 0, true
	for _, w := range words {
		if w.StartMS == nil || w.EndMS == nil {
			known = false
			continue
		}
		if known {
			between(from, int(*w.StartMS)*sampleRate/1000)
		}
		from, known = max(from, int(*w.EndMS)*sampleRate/1000), true
	}
	if known {
		between(from, len(pcm))
	}
	return found
}

// addReplies puts what the recogniser heard in each stretch between the words,
// but only when it is a reply. It writes "Thank you" for a noise. The words of
// the full pass keep their text, times and order.
func addReplies(words []Word, found []stretch, speech language.Speech) []Word {
	for _, s := range found {
		keys := make([]string, len(s.heard))
		for j, w := range s.heard {
			keys[j] = strings.ToLower(strings.TrimFunc(w.Text, unicode.IsPunct))
		}
		if !speech.Reply(keys) {
			continue
		}
		// The sound gives a better start and end than the alignment.
		start, end := int64(s.start)*1000/sampleRate, int64(s.end)*1000/sampleRate
		reply := make([]Word, len(keys))
		for j, w := range s.heard {
			from := start + (end-start)*int64(j)/int64(len(keys))
			to := start + (end-start)*int64(j+1)/int64(len(keys))
			reply[j] = Word{Text: w.Text, StartMS: &from, EndMS: &to, Added: true}
		}
		at := slices.IndexFunc(words, func(w Word) bool { return w.StartMS != nil && *w.StartMS >= end })
		if at < 0 {
			at = len(words)
		}
		words = slices.Insert(words, at, reply...)
	}
	return words
}
