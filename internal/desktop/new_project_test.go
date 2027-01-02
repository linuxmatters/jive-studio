package desktop

import (
	"testing"

	"github.com/linuxmatters/jive-studio/internal/review"
)

// A new transcript replaces unsaved edits, so only the producer can choose it.
func TestOutdatedTranscriptKeepsUnsavedEdits(t *testing.T) {
	p := newProject{root: &importer{}, cached: review.Cached{Transcripts: true, Model: "cohere", Outdated: true}}
	p.root.catalogue.active = "cohere"
	if p.reuses() {
		t.Error("an outdated transcript is the default")
	}
	p.cached.Review = true
	if !p.reuses() {
		t.Error("unsaved edits are replaced without a choice")
	}
}
