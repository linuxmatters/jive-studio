package desktop

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

// A second attempt overlaps a reply on the other microphone.
func restartProject(t *testing.T) func() editor {
	t.Helper()
	dir := t.TempDir()
	s := review.Session{CueFrames: []*int{new(int), new(int)}}
	for _, name := range []string{"Fern", "Moss"} {
		path := filepath.Join(dir, name+".wav")
		if err := media.Encode(t.Context(), path, make([]int32, 6*playbackRate), playbackRate); err != nil {
			t.Fatal(err)
		}
		s.Tracks = append(s.Tracks, review.Track{
			Name: name, File: path,
			Sound: review.Sound{DurationMS: 6000, Levels: make([]float64, 600)},
		})
	}
	add := func(track int, text string, start, end int64) {
		s.Tracks[track].Words = append(s.Tracks[track].Words, transcription.Word{Text: text, StartMS: &start, EndMS: &end})
	}
	for _, start := range []int64{1000, 4200} {
		for _, text := range []string{"We", "put", "it", "in", "the", "box"} {
			add(0, text, start, start+200)
			start += 200
		}
	}
	s.Tracks[1].Words = []transcription.Word{{Text: "untimed"}}
	add(1, "Yes", 4300, 4600)
	add(1, "please", 4600, 4900)
	project := filepath.Join(dir, "edits.jive")
	if err := s.SaveProject(t.Context(), project); err != nil {
		t.Fatal(err)
	}
	return func() editor {
		t.Helper()
		e, err := prepareEditor(t.Context(), []string{project}, func(string) {})
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
}

func TestCorrectionKeepsSourceWordThroughAudioUndo(t *testing.T) {
	open := restartProject(t)
	e := open()
	original := e.text
	start := strings.Index(original, "Yes")
	e.from, e.to = start, start+len("Yes")
	for _, text := range []string{"S", "Sí"} {
		at := start + len(text)
		e.correct(strings.Replace(original, "Yes", text, 1), at, at)
	}
	e.from = start
	e.muteAudio()
	e.history(false)
	if e.text == original || len(e.session.Cuts) != 0 || e.player.OutputTime(e.length) != e.length {
		t.Fatal("undoing the mute lost the correction or changed the clock")
	}
	e.history(false)
	if e.text != original {
		t.Fatal("undo did not restore the original word in one step")
	}
	e.history(true)
	e = open()
	want := review.Correction{Track: 1, Word: 1, Text: "Sí"}
	if !slices.Equal(e.session.Corrections, []review.Correction{want}) || e.session.Tracks[1].Words[1].Text != "Yes" {
		t.Fatal("the correction overwrote or moved away from its original word")
	}
	e.from, e.to = start, start+len("Sí")
	e.cutAudio(false)
	if len(e.session.Cuts) != 0 || e.notice == "" {
		t.Fatal("corrected text bypassed the overlap warning")
	}
}

func TestRestartCutProtectsReplyAndKeepsFirstAttempt(t *testing.T) {
	open := restartProject(t)
	e := open()
	// Both turns start together. A time-only lookup puts Restore on Moss's row.
	e.session.Tracks[1].Words[1].StartMS = new(int64(4200))
	if err := e.session.Save(); err != nil {
		t.Fatal(err)
	}
	e = open()
	rows := e.inlineMarkers(nil)
	i := slices.IndexFunc(rows, func(m inlineMarker) bool { return m.title == "Restart" && m.second })
	if i < 0 {
		t.Fatal("missing second restart action")
	}
	second := rows[i]
	if e.turns[second.row].Speaker != 0 || e.turns[second.row].start() != review.Frame(4200) {
		t.Fatal("second restart action is not beside the repeated words")
	}
	// The waveform selection must not authorise cutting the reply when
	// the producer previews the second attempt and acts on that marker.
	e.selectTime(100, 200, 0)
	e.preview(second.index, true)
	e.actOnMarker(second.marker, false)
	if len(e.session.Cuts) != 0 || len(e.editUndo) != 0 {
		t.Fatal("the restart removed an unselected reply without confirmation")
	}
	e.actOnMarker(second.marker, true)
	want := review.Cut{StartFrame: review.Frame(4200), EndFrame: review.Frame(5400)}
	e = open()
	if got := e.session.Cuts; !slices.Equal(got, []review.Cut{want}) {
		t.Fatalf("expected only the second attempt cut on both microphones, got %v", got)
	}
	if !slices.ContainsFunc(e.markers, func(m marker) bool { return m.applied && m.row == second.row }) {
		t.Fatal("Restore moved from the second attempt to another speaker")
	}
}

func TestInlineCutTargetsFirstWhilePreviewingSecond(t *testing.T) {
	open := restartProject(t)
	e := open()
	i := slices.IndexFunc(e.markers, func(m marker) bool { return m.title == "Restart" })
	if i < 0 {
		t.Fatal("missing restart")
	}
	e.preview(i, true)
	e.actOnMarker(e.markers[i], false)
	want := review.Cut{StartFrame: review.Frame(1000), EndFrame: review.Frame(2200)}
	if got := open().session.Cuts; !slices.Equal(got, []review.Cut{want}) {
		t.Fatalf("cut did not target just the first attempt: %v", got)
	}
}

func TestRestoreMuteKeepsSharedCutAtSameTime(t *testing.T) {
	open := restartProject(t)
	e := open()
	i := slices.IndexFunc(e.markers, func(m marker) bool { return m.title == "Overlap" })
	if i < 0 {
		t.Fatal("missing overlap")
	}
	e.actOnMarker(e.markers[i], false)
	start, end := review.Frame(4300), review.Frame(4900)
	_, speakers := e.player.sourceAt(start)
	if e.player.OutputTime(e.length) != e.length || !slices.Equal(speakers, []int{0}) {
		t.Fatal("muting the reply removed time or changed the other microphone")
	}
	e.selectTime(start, end, 1)
	e.cutAudio(false)
	e.history(false)
	if len(e.session.Cuts) != 1 || e.session.Cuts[0].MuteTrack != 2 {
		t.Fatal("undo did not leave just the mute")
	}
	e.history(true)
	e = open()
	i = slices.IndexFunc(e.markers, func(m marker) bool { return m.applied && m.Speaker == 1 })
	if i < 0 {
		t.Fatal("the mute cannot be restored after reopening")
	}
	e.actOnMarker(e.markers[i], false)
	want := review.Cut{StartFrame: start, EndFrame: end}
	if got := open().session.Cuts; !slices.Equal(got, []review.Cut{want}) {
		t.Fatalf("restoring the mute changed the other edit: %v", got)
	}
}
