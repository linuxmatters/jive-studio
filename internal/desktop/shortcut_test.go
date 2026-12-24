package desktop

import (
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
