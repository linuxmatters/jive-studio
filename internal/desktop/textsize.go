package desktop

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/transcription"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// Transcript text sizes in layout units. The largest still fits the line
// height that the review buttons need, so a larger size only wraps sooner.
var textSizes = [...]float64{0.625, 0.68, 0.74, 0.8}

func textSizePath() (string, error) {
	root, err := transcription.StudioRoot()
	return filepath.Join(root, "text-size"), err
}

// The size belongs to this computer, not to a project. Fall back to the
// default when nothing usable is saved.
func savedTextSize() int {
	path, err := textSizePath()
	if err != nil {
		return 0
	}
	data, _ := os.ReadFile(path)
	size, err := strconv.Atoi(string(data))
	if err != nil || size < 0 || size >= len(textSizes) {
		return 0
	}
	return size
}

func (r *studio) setTextSize(size int) {
	size = max(0, min(size, len(textSizes)-1))
	if size == r.page.size {
		return
	}
	r.page.size, r.page.wrapWidth = size, 0
	path, err := textSizePath()
	if err == nil {
		err = os.MkdirAll(filepath.Dir(path), 0o700)
	}
	if err == nil {
		err = os.WriteFile(path, []byte(strconv.Itoa(size)), 0o600)
	}
	if err != nil {
		r.notice = locale.Say(i18n.Message{ID: "text-size-not-saved", Other: "Text size not saved: {{.Error}}"}, locale.With{"Error": err})
	}
}

// Accept Shift too, because many keyboards need it to type a plus sign.
func (r *studio) textSizeKeys() bool {
	pressed := func(keys ...ebiten.Key) bool { return slices.ContainsFunc(keys, inpututil.IsKeyJustPressed) }
	switch {
	case pressed(ebiten.KeyEqual, ebiten.KeyNumpadAdd):
		r.setTextSize(r.page.size + 1)
	case pressed(ebiten.KeyMinus, ebiten.KeyNumpadSubtract):
		r.setTextSize(r.page.size - 1)
	case pressed(ebiten.KeyDigit0, ebiten.KeyNumpad0):
		r.setTextSize(0)
	default:
		return false
	}
	return true
}
