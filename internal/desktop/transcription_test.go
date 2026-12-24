//go:build crispasr && cgo

package desktop

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/linuxmatters/jive-studio/internal/transcription"
)

// TestCountIn catches a lost or double-applied chunk offset. The same source
// position should select the count-in in the editor, not the earlier "four".
func TestCountIn(t *testing.T) {
	dir := os.Getenv("JIVE_STUDIO_RECORDINGS")
	if dir == "" {
		t.Skip("set JIVE_STUDIO_RECORDINGS to the processed episode recordings")
	}
	path := filepath.Join(dir, "LMP-98-martin-LUFS-16-processed.flac")
	for _, m := range transcription.DesktopModels {
		t.Run(m.ID, func(t *testing.T) {
			engine, err := transcription.Open(m, 8, func(string) {})
			if errors.Is(err, os.ErrNotExist) {
				t.Skip(err)
			}
			if err != nil {
				t.Fatal(err)
			}
			defer engine.Close()
			track, _, err := engine.Transcribe(t.Context(), path, "en", 90*time.Second, func(float64, []transcription.Word) {})
			if err != nil {
				t.Fatal(err)
			}
			var row turn
			for _, w := range track.Words {
				if w.StartMS != nil && w.EndMS != nil {
					row.Words = append(row.Words, word{
						Text:  w.Text,
						Start: int(*w.StartMS * playbackRate / 1000),
						End:   int(*w.EndMS * playbackRate / 1000),
					})
				}
			}
			if len(row.Words) == 0 {
				t.Fatal("no timed words")
			}
			e := editor{turns: []turn{row}}
			e.document = newDocument("en", e.turns)
			e.contributions(nil)
			at := e.caretAt(64950*playbackRate/1000, 0)
			if !strings.HasPrefix(strings.ToLower(e.text[at:]), "four") {
				t.Fatal("the caret at 64.95 s missed the count-in")
			}
		})
	}
}
