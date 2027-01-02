package transcription

import "testing"

func timed(text string, start, end int64) Word { return Word{Text: text, StartMS: &start, EndMS: &end} }

// The next part starts at the cut, so a cut inside a word loses it or repeats it.
// A late word makes a long gap, so a cut far from the last word loses speech.
func TestPartEndsBetweenTwoWords(t *testing.T) {
	const start = 60_000
	for name, c := range map[string]struct {
		code  string
		words []Word
		keep  int
		next  int64
	}{
		"last sentence end": {"en", []Word{
			timed("One.", 73_000, 74_000), timed("Two.", 74_500, 75_000), timed("It", 75_200, 75_400),
			timed("is", 77_000, 77_200), timed("cut.", 77_200, 78_000),
		}, 2, 75_060},
		"Japanese": {"ja", []Word{
			timed("はい。", 73_000, 74_000), timed("そ", 74_200, 74_400), timed("れ", 75_000, 75_200),
		}, 1, 74_060},
		"longest gap without a sentence end": {"en", []Word{
			timed("one", 73_000, 74_000), timed("two", 74_800, 75_000), timed("three.", 75_100, 76_000),
		}, 1, 74_060},
	} {
		if keep, next := partEnd(c.words, start, c.code); keep != c.keep || next != c.next {
			t.Errorf("%s: got %d words and %d ms, want %d and %d", name, keep, next, c.keep, c.next)
		}
	}
}

// Without a late cut, the next part starts where this one ended.
func TestPartWithoutAUsableCutMovesForward(t *testing.T) {
	const start = 60_000
	for name, words := range map[string][]Word{
		"no words":         nil,
		"no times":         {{Text: "One."}, {Text: "Two."}, {Text: "Three."}},
		"only early words": {timed("One.", 60_100, 60_300), timed("Two", 61_000, 61_200)},
		"times in a knot":  {timed("One.", 75_000, 76_000), timed("Two", 75_500, 77_000)},
	} {
		if _, next := partEnd(words, start, "en"); next != 0 {
			t.Errorf("%s: the next part starts at %d ms, want the whole part", name, next)
		}
	}
}
