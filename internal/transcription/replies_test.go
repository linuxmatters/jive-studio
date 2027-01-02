package transcription

import (
	"reflect"
	"slices"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/language"
)

// The second pass hears the sound between the words. The producer relies on the
// words of the full pass, and a noise often becomes "Thank you".
func TestSecondPassAddsOnlyReplies(t *testing.T) {
	at := func(text string, start, end int64) Word {
		return Word{Text: text, StartMS: &start, EndMS: &end}
	}
	full := []Word{at("So", 500, 700), at("right.", 700, 1000), {Text: "untimed"}, at("Then", 5000, 5300)}
	pcm := make([]float32, 8*sampleRate)
	sound := func(from, to int) {
		for i := from * sampleRate / 1000; i < to*sampleRate/1000; i++ {
			pcm[i] = 0.1 * float32(1-2*(i/40%2))
		}
	}
	sound(500, 1000)
	sound(2000, 2300) // An untimed word can be here.
	sound(5000, 5300)
	sound(6000, 6400)
	sound(7000, 7300)
	found := unheard(pcm, full)
	if len(found) != 2 {
		t.Fatalf("got %d sounds without a word, want 2: %v", len(found), found)
	}

	found[0].heard = []Word{{Text: "Yeah,"}, {Text: "yeah."}}
	found[1].heard = []Word{{Text: "Thank"}, {Text: "you."}}
	words := addReplies(slices.Clone(full), found, language.SpeechOf("en"))
	want := append(slices.Clone(full), at("Yeah,", 6000, 6200), at("yeah.", 6200, 6400))
	want[4].Added, want[5].Added = true, true
	if !reflect.DeepEqual(words, want) {
		t.Errorf("at the end: got %+v, want %+v", words, want)
	}

	// A reply before the last word goes before it.
	early := stretch{start: 4 * sampleRate, end: 4*sampleRate + sampleRate/5, heard: []Word{{Text: "Mm-hmm."}}}
	words = addReplies(slices.Clone(full), []stretch{early}, language.SpeechOf("en"))
	want = slices.Insert(slices.Clone(full), 3, at("Mm-hmm.", 4000, 4200))
	want[3].Added = true
	if !reflect.DeepEqual(words, want) {
		t.Errorf("between words: got %+v, want %+v", words, want)
	}
}

// A skipped part never reaches the recogniser, so quiet speech must not count as silence.
func TestSilentKeepsQuietSpeech(t *testing.T) {
	pcm := make([]float32, 40*sampleRate)
	sound := func(from, ms int, level float32) {
		for i := from * sampleRate; i < from*sampleRate+ms*sampleRate/1000; i++ {
			pcm[i] = level * float32(1-2*(i/40%2))
		}
	}
	for s := range 10 {
		sound(s, 200, 0.1)
	}
	sound(15, 50, 0.1/18) // Short, and 25 dB quieter.
	sound(25, 200, 0.1/100)
	levels, speech := loudness(pcm)
	part := func(from int) []float64 { return levels[from*sampleRate/soundBlock : (from+10)*sampleRate/soundBlock] }
	for from, want := range map[int]bool{0: false, 10: false, 20: true, 30: true} {
		if got := silent(part(from), speech); got != want {
			t.Errorf("silent at %d s = %t, want %t", from, got, want)
		}
	}
	if levels, speech := loudness(make([]float32, sampleRate)); !silent(levels, speech) {
		t.Error("an empty track is not silent")
	}
}
