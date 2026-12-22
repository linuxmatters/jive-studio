package desktop

import (
	"slices"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

func TestShortenProtectsQuietReplyAndSpeechEdges(t *testing.T) {
	open := restartProject(t)
	e := open()
	for i := range e.session.Tracks {
		track := &e.session.Tracks[i]
		track.Words = nil
		for j := range track.Sound.Levels {
			track.Sound.Levels[j] = -100
		}
	}
	// Eight short gaps establish the pace. Both longer gaps look quiet,
	// but the second contains a timed reply on the other microphone.
	voice := &e.session.Tracks[0]
	for _, at := range []int64{0, 300, 600, 900, 1200, 1500, 1800, 2100, 2400, 4000, 5600} {
		voice.Words = append(voice.Words, transcription.Word{Text: "Yes", StartMS: &at, EndMS: new(at + 100)})
		for j := at / 10; j < at/10+10; j++ {
			voice.Sound.Levels[j] = -20
		}
	}
	e.session.Tracks[1].Words = []transcription.Word{{Text: "No", StartMS: new(int64(4700)), EndMS: new(int64(4900))}}
	if err := e.session.Save(); err != nil {
		t.Fatal(err)
	}
	e = open()
	first := slices.IndexFunc(e.markers, func(m marker) bool { return m.title == "Pause" })
	last := slices.IndexFunc(e.markers, func(m marker) bool { return m.title == "Pause" && m.Start > review.Frame(4000) })
	if first < 0 || last <= first {
		t.Fatal("expected two measured pauses")
	}
	if action, _, _ := e.markerAction(e.markers[last]); action != "" {
		t.Fatal("offered an action over a quiet reply")
	}
	pause := e.markers[first]
	e.actOnMarker(pause, false)
	e = open()
	if got := e.session.Cuts; len(got) != 1 || got[0].MuteTrack != 0 ||
		got[0].StartFrame <= review.Frame(2500) || got[0].EndFrame >= review.Frame(4000) {
		t.Fatalf("expected one shared cut inside the first pause, got %v", got)
	}
	onRow := func(m marker) bool { return m.row == pause.row }
	i := slices.IndexFunc(e.markers, onRow)
	if i < 0 || !e.markers[i].applied || slices.ContainsFunc(e.markers[i+1:], onRow) {
		t.Fatal("expected only Restore beside the shortened pause")
	}
	e.actOnMarker(e.markers[i], false)
	if len(e.session.Cuts) != 0 || !slices.Contains(e.markers, pause) {
		t.Fatal("restoring the pause did not reinstate the gap")
	}
}
