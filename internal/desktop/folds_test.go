package desktop

import (
	"strings"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

func TestReopenFoldsSyncWithoutRevealingIt(t *testing.T) {
	open := restartProject(t)
	e := open()
	e.session.StartFrame = new(review.Frame(5500))
	if err := e.session.Save(); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		r := studio{editor: open()}
		r.openTranscript()
		r.page.editor = &r.editor
		r.page.projectText()
		if r.reviewIndex < 0 || r.markers[r.reviewIndex].title != "Sync" || r.reveal || !r.page.folded(r.currentRow) {
			t.Fatal("opening should position at Sync without revealing the preamble")
		}
		r.page.toggleFold(r.page.foldAt(r.currentRow))
		r.page.projectText()
		if r.page.view.value != r.text {
			t.Fatal("expanding the preamble did not reveal the count-in")
		}
	}
}

// A partial turn between two fully cut contributions must split the run.
// Otherwise folding the interruption also conceals the retained reply.
func TestFoldKeepsPartialAndRestoredSpeechVisible(t *testing.T) {
	e := restartProject(t)()
	p := transcript{editor: &e}
	e.selectTime(review.Frame(1000), review.Frame(4900), 0)
	e.cutAudio(false)
	p.projectText()
	if len(p.view.folds) != 0 {
		t.Fatal("a cut through the second attempt offered to hide it")
	}
	e.history(false)
	e.selectTime(review.Frame(1000), review.Frame(5400), 0)
	e.cutAudio(false)
	p.projectText()
	if len(p.view.folds) != 1 || p.view.value != e.text {
		t.Fatal("a complete cut should offer one expanded passage")
	}
	p.toggleFold(&p.view.folds[0])
	p.projectText()
	if strings.Contains(p.view.value, "please") || len(e.editUndo) != 1 {
		t.Fatal("folding did not hide the reply or changed the edit history")
	}
	e.history(false)
	p.projectText()
	if p.view.value != e.text || !strings.Contains(p.view.value, "please") || len(p.view.folds) != 0 {
		t.Fatal("undo left restored speech hidden")
	}
}

func TestFoldKeepsSourceWordsForSelectionAndCorrection(t *testing.T) {
	open := restartProject(t)
	e := open()
	e.session.Tracks[0].Words = []transcription.Word{
		{Text: "Before.", StartMS: new(int64(100)), EndMS: new(int64(300))},
		{Text: "One.", StartMS: new(int64(1400)), EndMS: new(int64(1600))},
		{Text: "Two.", StartMS: new(int64(2900)), EndMS: new(int64(3100))},
	}
	if err := e.session.Save(); err != nil {
		t.Fatal(err)
	}
	e = open()
	e.selectTime(review.Frame(1400), review.Frame(3100), 0)
	e.cutAudio(false)
	p := transcript{editor: &e}
	p.projectText()
	if len(p.view.folds) != 1 {
		t.Fatal("missing fold for a two-turn cut")
	}
	p.toggleFold(&p.view.folds[0])
	p.projectText()
	yes := strings.Index(p.view.value, "Yes")
	// Extending a selection whose anchor is hidden must not add the
	// earlier word to an eventual cut.
	e.from, e.to = strings.Index(e.text, "Two"), strings.Index(e.text, "Yes")
	if a, _ := p.sourceSelection(p.visibleByte(e.from), yes+3); a != e.from {
		t.Fatal("extending the selection moved its hidden anchor")
	}
	e.from, e.to = p.sourceSelection(0, yes+3)
	if a, _, _, _ := e.selectedAudio(); a.Start != review.Frame(100) || a.End != review.Frame(4600) {
		t.Fatalf("selection across the cut targeted the wrong audio: %+v", a)
	}
	e.from, e.to = p.sourceSelection(yes, yes+3)
	at := yes + len("Voilà")
	p.correctVisible(strings.Replace(p.view.value, "Yes", "Voilà", 1), at, at)
	if err := e.flushCorrections(); err != nil {
		t.Fatal(err)
	}
	want := review.Correction{Track: 1, Word: 1, Text: "Voilà"}
	if c := open().session.Corrections; len(c) != 1 || c[0] != want {
		t.Fatalf("correction after a folded cut changed another word: %v", c)
	}
}
