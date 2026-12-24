package desktop

import (
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// Undo must not run Redo on a layout where Y and Z change places.
func TestLetterKeyFollowsLayout(t *testing.T) {
	german := map[ebiten.Key]string{ebiten.KeyY: "z", ebiten.KeyZ: "y"}
	french := map[ebiten.Key]string{ebiten.KeyQ: "a", ebiten.KeyA: "q", ebiten.KeyW: "z", ebiten.KeyZ: "w"}
	greek := map[ebiten.Key]string{ebiten.KeyZ: "ζ", ebiten.KeyQ: ";"}
	for _, test := range []struct {
		layout            string
		names             map[ebiten.Key]string
		letter, wantedKey ebiten.Key
	}{
		{"German", german, ebiten.KeyZ, ebiten.KeyY},
		{"German", german, ebiten.KeyY, ebiten.KeyZ},
		{"French", french, ebiten.KeyQ, ebiten.KeyA},
		{"French", french, ebiten.KeyZ, ebiten.KeyW},
		{"Greek", greek, ebiten.KeyZ, ebiten.KeyZ},
		{"Greek", greek, ebiten.KeyQ, ebiten.KeyQ},
	} {
		if got := letterKey(test.letter, func(k ebiten.Key) string { return test.names[k] }); got != test.wantedKey {
			t.Errorf("%s: %v is on %v, want %v", test.layout, test.letter, got, test.wantedKey)
		}
	}
}

// On a Mac, one key corrects letters and cuts words. A correction must not cut audio.
func TestMacDeleteKeepsCorrectionsInWord(t *testing.T) {
	e := restartProject(t)()
	at := strings.Index(e.text, "We put")
	for _, test := range []struct {
		name     string
		from, to int
		within   bool
	}{
		{"caret", at + 1, at + 1, true},
		{"part of a word", at + 3, at + 5, true},
		{"one word", at + 3, at + 6, false},
		{"two words", at, at + 6, false},
	} {
		e.from, e.to = test.from, test.to
		if got := e.withinWord(); got != test.within {
			t.Errorf("%s: within a word is %v, want %v", test.name, got, test.within)
		}
	}
}
