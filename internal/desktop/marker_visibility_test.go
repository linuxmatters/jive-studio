package desktop

import (
	"slices"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/review"
)

func checkMarkerTitles(t *testing.T, markers []marker, want ...string) {
	t.Helper()
	var got []string
	for _, m := range markers {
		got = append(got, m.kind)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("visible markers %v, want %v", got, want)
	}
}

func TestProgrammeBoundsHideIncompleteSuggestions(t *testing.T) {
	open := restartProject(t)
	r := studio{editor: open()}
	r.seekMarker(slices.IndexFunc(r.markers, func(m marker) bool { return m.kind == review.OverlapMarker }))
	r.placeBoundary(true, false, review.Frame(4300))
	checkMarkerTitles(t, r.markers, "Sync", "Overlap")
	if r.reviewIndex != 1 || r.adjacentMarker(-1) != 0 {
		t.Fatal("removing the restart lost the selected overlap or left a hidden navigation step")
	}
	r.placeBoundary(true, false, review.Frame(4600))
	checkMarkerTitles(t, r.markers, "Sync")
	if r.reviewIndex != -1 {
		t.Fatal("Enter still targets a marker after Start moved through the overlap")
	}
	r.placeBoundary(true, false, review.Frame(5000))
	r.editor = open()
	checkMarkerTitles(t, r.markers, "Sync")
	r.placeBoundary(true, true, 0)
	r.placeBoundary(false, false, review.Frame(4900))
	checkMarkerTitles(t, r.markers, "Sync", "Overlap")
	r.placeBoundary(false, false, review.Frame(4600))
	checkMarkerTitles(t, r.markers, "Sync")
	r.placeBoundary(false, false, review.Frame(3000))
	checkMarkerTitles(t, r.markers, "Sync")
	r.placeBoundary(false, true, 0)
	checkMarkerTitles(t, r.markers, "Sync", "Restart", "Overlap")
}

func TestSharedCutHidesPartlyRemovedSuggestions(t *testing.T) {
	e := restartProject(t)()
	e.selectTime(review.Frame(4500), review.Frame(4700), 0)
	e.cutAudio(true)
	checkMarkerTitles(t, e.markers, "Sync", "Cut")
	e.history(false)
	checkMarkerTitles(t, e.markers, "Sync", "Restart", "Overlap")
}

func TestRestoreOuterCutRevealsNestedEdits(t *testing.T) {
	open := restartProject(t)
	e := open()
	e.selectTime(review.Frame(4300), review.Frame(4900), 1)
	e.muteAudio()
	checkMarkerTitles(t, e.markers, "Sync", "Restart", "Mute")
	e.selectTime(review.Frame(3000), review.Frame(3200), 0)
	e.cutAudio(true)
	checkMarkerTitles(t, e.markers, "Sync", "Restart", "Cut", "Mute")
	edits := slices.Clone(e.session.Cuts)
	e.selectTime(review.Frame(2800), review.Frame(5000), 0)
	e.cutAudio(true)
	checkMarkerTitles(t, e.markers, "Sync", "Cut")
	if e.reviewIndex < 0 || e.markers[e.reviewIndex].Start != review.Frame(2800) {
		t.Fatal("Review did not target the outer cut")
	}
	e.actOnMarker(e.markers[e.reviewIndex], false)
	checkMarkerTitles(t, e.markers, "Sync", "Restart", "Cut", "Mute")
	if got := open().session.Cuts; !slices.Equal(got, edits) {
		t.Fatalf("restoring the outer cut changed the nested edits: got %v, want %v", got, edits)
	}
}

func TestIgnoredSuggestionStaysHiddenAfterReopening(t *testing.T) {
	open := restartProject(t)
	e := open()
	e.preview(1, false)
	e.player.Pause()
	e.ignoreMarker(e.markers[1], true)
	checkMarkerTitles(t, e.markers, "Sync", "Overlap")
	if next := e.adjacentMarker(1); next != 1 {
		t.Fatalf("next marker %d skipped the overlap", next)
	}
	e = open()
	checkMarkerTitles(t, e.markers, "Sync", "Overlap")
	e.ignoreMarker(e.ignored[0], false)
	checkMarkerTitles(t, e.markers, "Sync", "Restart", "Overlap")
	e.history(false)
	checkMarkerTitles(t, e.markers, "Sync", "Overlap")
}
