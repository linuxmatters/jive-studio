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

// A second attempt overlaps a reply on the other microphone. Preparation
// fixes the words and levels, so change those before the first save.
func restartProject(t *testing.T, prepare ...func([]review.Track)) func() editor {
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
	for _, change := range prepare {
		change(s.Tracks)
	}
	for _, track := range s.Tracks {
		if slices.Min(track.Sound.Levels) < 0 {
			continue // The test set the levels.
		}
		for i := range track.Sound.Levels {
			track.Sound.Levels[i] = -31 // Too loud for a pause, too quiet for a sound.
		}
		for _, w := range track.Words {
			if w.StartMS != nil {
				for i := *w.StartMS / 10; i < *w.EndMS/10; i++ {
					track.Sound.Levels[i] = -20
				}
			}
		}
	}
	project := filepath.Join(dir, "edits.jive")
	if err := s.SaveProject(t.Context(), project); err != nil {
		t.Fatal(err)
	}
	// Only one Studio can hold the project, so close it before opening again.
	last := &s
	t.Cleanup(func() { _ = last.Close() })
	return func() editor {
		t.Helper()
		if err := last.Close(); err != nil {
			t.Fatal(err)
		}
		e, err := openProject(t.Context(), project)
		if err != nil {
			t.Fatal(err)
		}
		last = e.session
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

// Undo once skipped Start and moved the sync, which put every edit on other words.
func TestUndoTakesBackStartBeforeSync(t *testing.T) {
	open := restartProject(t)
	r := studio{editor: open()}
	r.setCueAt(1, false, playbackRate/2)
	if r.syncLocked() {
		t.Fatal("locked sync before the first edit")
	}
	r.placeBoundary(true, false, 2*playbackRate)
	want := r.decisions()
	if want.start == nil || !r.syncLocked() {
		t.Fatalf("Start did not lock sync: %s", r.notice)
	}
	r.editor.history(false)
	if d := r.decisions(); d.start != nil || *d.cues[1] != playbackRate/2 {
		t.Fatal("undo moved the sync before it cleared Start")
	}
	r.editor.history(false)
	if d := r.decisions(); *d.cues[1] != 0 || r.session.OriginFrame != 0 || len(r.editUndo) != 0 {
		t.Fatal("undo did not restore the sync")
	}
	r.editor.history(true)
	r.editor.history(true)
	r = studio{editor: open()}
	if got := r.decisions(); *got.cues[1] != *want.cues[1] || !sameFrame(got.start, want.start) {
		t.Fatal("redo did not save the sync and Start")
	}
}

func TestCorrectionDeleteStaysInField(t *testing.T) {
	r := studio{editor: restartProject(t)()}
	r.from = strings.Index(r.text, "We put")
	r.to = r.from + len("We put")
	selected, ok := r.selectedPhrase()
	if !ok {
		t.Fatal("cannot select the phrase")
	}
	p := &r.points.correct
	p.open(&r.editor, selected)
	p.input.SelectAll()
	if !p.deleteSelection() || p.input.HasValue() || !r.points.blocked() {
		t.Fatal("Delete must clear the selected wording and block the audio shortcut")
	}
	if r.text[r.from:r.to] != "We put" || len(r.session.Cuts) != 0 || len(r.editUndo) != 0 {
		t.Fatal("deleting the draft changed the project")
	}
}

func TestBatchCorrectionKeepsOriginalRanges(t *testing.T) {
	open := restartProject(t, func(tracks []review.Track) {
		tracks[0].Words[7].Text = "put,"
	})
	e := open()
	original := e.text
	e.from = strings.LastIndex(e.text, "We put")
	e.to = e.from + len("We put")
	audio, _, _, _ := e.selectedAudio()
	selected, ok := e.selectedPhrase()
	if !ok || !e.replace(e.matches(selected), "We've") {
		t.Fatalf("could not replace the repeated phrase: %s", e.notice)
	}
	want := []review.Correction{{Word: 0, EndWord: 2, Text: "We've"}, {Word: 6, EndWord: 8, Text: "We've,"}}
	if got, _, _, _ := e.selectedAudio(); got != audio || e.caretWord().End != audio.End || !slices.Equal(e.session.Corrections, want) {
		t.Fatalf("the correction moved the selection or its original words: %v %v", got, e.session.Corrections)
	}
	e.history(false)
	if e.text != original || len(e.session.Corrections) != 0 {
		t.Fatal("Undo did not restore the complete batch")
	}
	e.history(true)
	e = open()
	if !slices.Equal(e.session.Corrections, want) || e.text != strings.ReplaceAll(original, "We put", "We've") {
		t.Fatal("Redo lost a source range or duplicated a replacement on reopen")
	}
	e.from = strings.Index(e.text, "We've")
	e.to = e.from + len("We've")
	selected, ok = e.selectedPhrase()
	if !ok || !e.replace(e.matches(selected), "We have put") || strings.Count(e.text, "We have put") != 2 {
		t.Fatal("the next batch did not match the displayed wording")
	}
	e.selectTime(review.Frame(1000), review.Frame(1200), 0)
	e.cutAudio(false)
	if e.correctionIssue() == "" {
		t.Fatal("a partial cut left a complete phrase without a review warning")
	}
}

// Nothing separates two Japanese words, so a word starts where the last ends.
func TestCorrectionWithoutSpacesKeepsWordTimes(t *testing.T) {
	e := restartProject(t, func(tracks []review.Track) {
		tracks[0].Preparation.Language = "ja"
		for i, text := range []string{"東", "京", "に", "行", "く", "。"} {
			tracks[0].Words[i].Text = text
		}
	})()
	at := strings.Index(e.text, "京に")
	if at < 0 {
		t.Fatalf("spaces between Japanese words: %q", e.text)
	}
	e.from, e.to = at, at+len("京")
	e.correct(e.text[:at]+"北沢"+e.text[at+len("京"):], at+len("北沢"), at+len("北沢"))
	e.from = strings.Index(e.text, "に")
	e.to = e.from + len("に行")
	audio, _, _, ok := e.selectedAudio()
	want := []review.Correction{{Word: 1, Text: "北沢"}}
	if !ok || !slices.Equal(e.session.Corrections, want) || audio.Start != review.Frame(1400) || audio.End != review.Frame(1800) {
		t.Fatalf("the correction moved the next words: %v %v %q", audio, e.session.Corrections, e.text)
	}
}

func TestRestartCutProtectsReplyAndKeepsFirstAttempt(t *testing.T) {
	open := restartProject(t, func(tracks []review.Track) {
		// Both turns start together. A time-only lookup puts Restore on Moss's row.
		tracks[1].Words[1].StartMS = new(int64(4200))
	})
	e := open()
	rows := e.inlineMarkers(nil)
	i := slices.IndexFunc(rows, func(m inlineMarker) bool { return m.kind == review.RestartMarker && m.second })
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
	i := slices.IndexFunc(e.markers, func(m marker) bool { return m.kind == review.RestartMarker })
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
	i := slices.IndexFunc(e.markers, func(m marker) bool { return m.kind == review.OverlapMarker })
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

func TestReviewPlaysOnlyTheEditedTurn(t *testing.T) {
	e := restartProject(t)()
	// Remove two words in the middle of the first turn.
	e.selectTime(review.Frame(1400), review.Frame(1800), 0)
	e.cutAudio(false)
	if e.player.Playing() || e.reviewIndex < 0 {
		t.Fatal("a paused cut should leave Review available without starting playback")
	}
	e.preview(e.reviewIndex, false)
	defer e.player.Pause()
	if got := e.player.Position(); got != review.Frame(1000) {
		t.Fatalf("Review started at frame %d instead of the turn start", got)
	}
	if got := e.player.stream.Size() / 8; got != int64(review.Frame(1800)) {
		t.Fatalf("Review stopped at output frame %d instead of the edited turn end", got)
	}
}

func TestTranscriptEditKeepsItsPlace(t *testing.T) {
	e := restartProject(t)()
	start := strings.Index(e.text, "put")
	e.from, e.to = start, start+len("put it")
	e.cutAudio(false)
	check := func(action string) {
		t.Helper()
		if e.reveal || e.from != start || e.to != start {
			t.Fatalf("%s moved the transcript: reveal=%t, caret=%d:%d, want %d", action, e.reveal, e.from, e.to, start)
		}
	}
	check("cut")
	if e.reviewIndex < 0 || !e.markers[e.reviewIndex].applied {
		t.Fatal("the cut lost its Review and Restore actions")
	}
	e.actOnMarker(e.markers[e.reviewIndex], false)
	check("restore")
	e.from, e.to = start, start+len("put it")
	e.muteAudio()
	check("mute")
	e.history(false)
	check("undo")
	e.history(true)
	check("redo")
}

func TestReviewRemovedTurnReachesSpeechAcrossSilence(t *testing.T) {
	open := restartProject(t, func(tracks []review.Track) {
		// The preceding speech lies outside the usual three-second preview search.
		tracks[0].Words = []transcription.Word{
			{Text: "Before", StartMS: new(int64(100)), EndMS: new(int64(300))},
			{Text: "Sorry", StartMS: new(int64(3600)), EndMS: new(int64(3800))},
		}
	})
	e := open()
	e.selectTime(review.Frame(3600), review.Frame(3800), 0)
	e.cutAudio(false)
	e.preview(e.reviewIndex, false)
	defer e.player.Pause()
	if e.player.Position() >= review.Frame(300) || e.previewEnd <= review.Frame(4300) {
		t.Fatalf("Review missed speech beside the removed turn: %d to %d", e.player.Position(), e.previewEnd)
	}
}

func TestPlayingMarkerEditAndRestoreReplayThroughProgrammeEnd(t *testing.T) {
	e := restartProject(t)()
	e.session.EndFrame = new(review.Frame(5700))
	i := slices.IndexFunc(e.markers, func(m marker) bool { return m.kind == review.OverlapMarker })
	if i < 0 {
		t.Fatal("missing overlap")
	}
	m := e.markers[i]
	e.player.Seek(review.Frame(4700))
	e.toggle()
	defer e.player.Pause()
	for _, action := range []string{"mute", "restore"} {
		e.actOnMarker(m, false)
		if !e.player.Playing() || e.player.Position() != e.turns[m.row].start() ||
			e.player.stream.Size()/8 != int64(*e.session.EndFrame) {
			t.Fatalf("%s: playing=%t, start=%d, end=%d", action, e.player.Playing(), e.player.Position(), e.player.stream.Size()/8)
		}
		if action == "mute" {
			m = e.markers[e.reviewIndex]
			e.player.Seek(review.Frame(4800))
		}
	}
}

func TestAutoEditProtectsRepliesAndRestoredWords(t *testing.T) {
	open := restartProject(t, func(tracks []review.Track) {
		word := func(text string, start, end int64) transcription.Word {
			return transcription.Word{Text: text, StartMS: &start, EndMS: &end}
		}
		// The third filler runs over a reply.
		tracks[0].Words = []transcription.Word{
			word("So", 500, 700), word("um,", 1000, 1200), word("we", 1300, 1500), word("uh,", 2000, 2200),
			word("put", 2300, 2500), word("er,", 3000, 3400), word("it", 3500, 3700),
		}
		tracks[1].Words = []transcription.Word{word("Yes", 3100, 3300)}
	})
	e := open()
	cut := func(start, end int64) review.Cut {
		return review.Cut{StartFrame: review.Frame(start), EndFrame: review.Frame(end)}
	}
	want := []review.Cut{cut(1000, 1200), cut(2000, 2200)}
	e.autoEdit()
	if !slices.Equal(e.session.Cuts, want) {
		t.Fatalf("expected only the fillers that nobody else spoke over, got %v", e.session.Cuts)
	}
	e.history(false)
	if len(e.session.Cuts) != 0 {
		t.Fatal("one Undo did not reverse the automatic edits")
	}
	e.history(true)
	i := slices.IndexFunc(e.markers, func(m marker) bool { return m.applied })
	e.actOnMarker(e.markers[i], false)
	e = open()
	e.autoEdit()
	if !slices.Equal(e.session.Cuts, want[1:]) {
		t.Fatalf("the automatic edit reversed a Restore: %v", e.session.Cuts)
	}
}

func TestAutoEditKeepsARestoredPause(t *testing.T) {
	open := restartProject(t, func(tracks []review.Track) {
		word := func(text string, start, end int64) transcription.Word {
			return transcription.Word{Text: text, StartMS: &start, EndMS: &end}
		}
		tracks[0].Words = []transcription.Word{word("So", 500, 700), word("um,", 1000, 1200), word("we", 1700, 1900)}
		tracks[1].Words = []transcription.Word{{Text: "untimed"}}
		for i := range tracks {
			for j := range tracks[i].Sound.Levels {
				tracks[i].Sound.Levels[j] = -120
			}
		}
		for _, w := range tracks[0].Words {
			for j := *w.StartMS / 10; j < *w.EndMS/10; j++ {
				tracks[0].Sound.Levels[j] = -20
			}
		}
	})
	e := open()
	at := review.Frame
	e.autoEdit()
	// The pause before is 300 ms and the pause after is 500 ms.
	want := []review.Cut{{StartFrame: at(720), EndFrame: at(1200)}}
	if !slices.Equal(e.session.Cuts, want) {
		t.Fatalf("got %v, want one pause: %v", e.session.Cuts, want)
	}
	i := slices.IndexFunc(e.markers, func(m marker) bool { return m.applied })
	e.actOnMarker(e.markers[i], false)
	e = open()
	e.autoEdit()
	if len(e.session.Cuts) != 0 {
		t.Fatalf("Magic Edit repeated a restored cut: %v", e.session.Cuts)
	}
}

func TestAutoEditLeavesSoundWithoutWords(t *testing.T) {
	e := restartProject(t, func(tracks []review.Track) {
		for i := range tracks {
			tracks[i].Words = []transcription.Word{{Text: "Hello", StartMS: new(int64(500)), EndMS: new(int64(900))}}
			for j := range tracks[i].Sound.Levels {
				tracks[i].Sound.Levels[j] = -120
				if j >= 50 && j < 90 || i == 1 && j >= 200 && j < 260 { // The second presenter laughs.
					tracks[i].Sound.Levels[j] = -20
				}
			}
		}
	})()
	checkMarkerTitles(t, e.markers, "Sync", "Sound")
	e.autoEdit()
	if len(e.session.Cuts) != 0 {
		t.Fatalf("Magic Edit changed a sound without words: %v", e.session.Cuts)
	}
}

func TestAutoEditProtectsEarlierManualEdits(t *testing.T) {
	open := restartProject(t, func(tracks []review.Track) {
		tracks[0].Words = nil
		for i, text := range []string{"So", "I,", "I", "think", "um,", "yes", "uh,", "well"} {
			start := int64(500 + 400*i)
			tracks[0].Words = append(tracks[0].Words,
				transcription.Word{Text: text, StartMS: &start, EndMS: new(start + 200)})
		}
		tracks[1].Words = []transcription.Word{{Text: "untimed"}}
		// "um," was a misheard word.
	})
	e := open()
	e.session.Corrections = []review.Correction{{Word: 4, Text: "Arm"}}
	if err := e.session.Save(); err != nil {
		t.Fatal(err)
	}
	e = open()
	at := review.Frame
	repeat, filler := edit{at(1300), at(1500), -1}, edit{at(2900), at(3100), -1}
	for _, step := range []struct {
		a       edit
		restore bool
	}{{repeat, false}, {filler, false}, {filler, true}} {
		if !e.changePassage(step.a, step.restore) {
			t.Fatal(e.notice)
		}
	}
	// Move the microphone by 10 ms, so that no saved range matches exactly.
	s, err := e.session.WithCue(0, new(at(10)))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	e = open()
	checkMarkerTitles(t, e.markers, "Sync", "Cut", "Hesitation", "Hesitation")
	e.autoEdit()
	if len(e.session.Cuts) != 1 {
		t.Fatalf("expected only the manual cut, got %v", e.session.Cuts)
	}
	i := slices.IndexFunc(e.markers, func(m marker) bool { return m.applied })
	e.actOnMarker(e.markers[i], false)
	checkMarkerTitles(t, e.markers, "Sync", "Repetition", "Hesitation", "Hesitation")
}

func TestSpaceLeavesCorrectionsAlone(t *testing.T) {
	e := restartProject(t)()
	e.from = strings.Index(e.text, "We put")
	e.to = e.from + len("We put")
	selected, ok := e.selectedPhrase()
	if !ok || !e.replace(e.matches(selected), "New York") {
		t.Fatal("cannot correct the phrase")
	}
	// Replacing " Yo" with a space would leave two words, a valid correction.
	e.from = strings.Index(e.text, " York")
	e.to = e.from + len(" Yo")
	want, value := e.text, e.text[:e.from]+" "+e.text[e.to:]
	e.correct(value, e.from+1, e.from+1)
	if e.text != want || e.notice != "" {
		t.Fatalf("Space changed the wording or complained: %q", e.notice)
	}
}
