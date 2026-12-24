package review

import (
	"slices"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/transcription"
)

// A cut on a stretched word would remove seconds of other people's speech.
func TestStretchedWordShrinksToItsSound(t *testing.T) {
	levels := slices.Repeat([]float64{-80}, 700)
	sound := func(from, to int, level float64) {
		for i := from; i < to; i++ {
			levels[i] = level
		}
	}
	sound(10, 40, -15)
	sound(600, 605, -40) // A click after the word.
	for _, tt := range []struct {
		name                 string
		start, end, from, to int64
	}{
		{"sound first", 95, 6100, 100, 400},
		{"short pause", 45, 405, 45, 405}, // Too little silence to change it.
		{"silence only", 1000, 5000, 1000, 5000},
		{"click only", 1000, 6055, 6000, 6050},
	} {
		words := []transcription.Word{{Text: "untimed"}, {StartMS: &tt.start, EndMS: &tt.end}}
		fitWords(words, levels)
		if from, to := *words[1].StartMS, *words[1].EndMS; from != tt.from || to != tt.to {
			t.Errorf("%s: %d to %d ms, want %d to %d", tt.name, from, to, tt.from, tt.to)
		}
	}
}
