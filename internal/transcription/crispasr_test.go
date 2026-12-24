//go:build crispasr && cgo

package transcription

import "testing"

// A partial alignment must not delete a repetition or give the surviving
// timing to the wrong occurrence.
func TestPartialAlignmentPreservesSpeech(t *testing.T) {
	timed := sourceWord("I", 0, sampleRate, 5, 20)
	words := segmentWords("I I", []Word{timed}, true)
	if len(words) != 2 {
		t.Fatalf("got %d words, want both occurrences", len(words))
	}
	for _, w := range words {
		if w.Text != "I" || w.StartMS != nil || w.EndMS != nil {
			t.Fatalf("expected an untimed repetition, got %+v", w)
		}
	}
}
