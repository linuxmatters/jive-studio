package desktop

import (
	"runtime"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// letterKey finds the key that types a letter in the current keyboard layout.
// The letter is given as its key on a United States keyboard, because Ebitengine
// names a key by that position. A layout without Latin letters, such as Greek,
// keeps the position.
func letterKey(letter ebiten.Key, name func(ebiten.Key) string) ebiten.Key {
	types := func(k ebiten.Key) bool { return strings.EqualFold(name(k), letter.String()) }
	if types(letter) {
		return letter
	}
	for k := ebiten.Key(0); k <= ebiten.KeyMax; k++ {
		if types(k) {
			return k
		}
	}
	return letter
}

func letterPressed(letter ebiten.Key) bool {
	return len(inpututil.AppendJustPressedKeys(nil)) > 0 &&
		inpututil.IsKeyJustPressed(letterKey(letter, ebiten.KeyName))
}

func letterHeld(letter ebiten.Key) bool {
	return ebiten.IsKeyPressed(letterKey(letter, ebiten.KeyName))
}

// deleteKey reports whether the key that cuts the selected audio is down. The
// delete key of a Mac laptop is Backspace, which also corrects letters in a word.
func (e *editor) deleteKey(down func(ebiten.Key) bool) bool {
	return down(ebiten.KeyDelete) || runtime.GOOS == "darwin" && down(ebiten.KeyBackspace) && !e.withinWord()
}

// withinWord reports whether the text selection is a caret or a part of one word.
func (e *editor) withinWord() bool {
	if e.window.start < e.window.end {
		return false
	}
	if e.from == e.to {
		return true
	}
	for _, s := range e.spans[e.textRow()] {
		if s.start <= e.from && e.to <= s.end {
			return s != span{e.from, e.to}
		}
	}
	return false
}
