package review

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

func TestMain(m *testing.M) {
	if len(os.Args) < 2 || os.Args[1] != transcription.WorkerFlag {
		os.Exit(m.Run())
	}
	mode := os.Getenv("STUDIO_TEST_WORKER")
	if mode == "unavailable" {
		os.Exit(1)
	}
	if os.Args[2] != "prepare" {
		return
	}
	for i := range os.Args[5:] {
		data := fmt.Sprintf(`{"Track":"mic.wav","Preparation":{"Model":"%s"},"DurationMS":1000,"Words":[{"Text":"%d","StartMS":20,"EndMS":100},{"Text":"untimed"},{"Text":"cafe","StartMS":200,"EndMS":600}]}`, os.Args[3], i)
		// #nosec G703 -- OpenSession passes the test's private preparation directory.
		if err := os.WriteFile(filepath.Join(os.Args[4], fmt.Sprintf("%d.json", i)), []byte(data), 0o600); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(i)
		if mode == "interrupt" {
			<-time.After(10 * time.Second)
			os.Exit(1)
		}
	}
}

func recordings(t *testing.T) (root, a, b string) {
	t.Helper()
	root = t.TempDir()
	file := func(name string) string {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		return path
	}
	a, b = file("a/mic.wav"), file("b/mic.wav")
	for i, path := range []string{a, b} {
		pcm := make([]int32, 44100)
		pcm[i] = 1 << 24
		if err := media.Encode(t.Context(), path, pcm, 44100); err != nil {
			t.Fatal(err)
		}
	}
	return root, a, b
}

func preparedRecordings(t *testing.T) (root, a, b string) {
	t.Helper()
	root, a, b = recordings(t)
	if _, err := OpenSession(t.Context(), root, []string{a, b}, nil); err != nil {
		t.Fatal(err)
	}
	t.Setenv("STUDIO_TEST_WORKER", "unavailable")
	return root, a, b
}

func TestInterruptedImportDoesNotPublishPartialSession(t *testing.T) {
	root, a, b := recordings(t)
	paths := []string{a, b}
	t.Setenv("STUDIO_TEST_WORKER", "interrupt")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	_, err := OpenSession(ctx, root, paths, func(progress string) {
		if strings.HasPrefix(progress, "Transcribed 1/") {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("interrupt after the first track: %v", err)
	}
	files, err := os.ReadDir(filepath.Join(root, "renders", "prepared", "sessions"))
	if err != nil || len(files) != 0 {
		t.Fatalf("interrupted preparation left a partial session: %v, %v", files, err)
	}
	t.Setenv("STUDIO_TEST_WORKER", "")
	if _, err := OpenSession(t.Context(), root, paths, nil); err != nil {
		t.Fatal(err)
	}
}

func TestModelChoiceAppliesOnlyToFreshImports(t *testing.T) {
	root, a, b := preparedRecordings(t)
	ctx := t.Context()
	s, err := OpenSession(ctx, root, []string{a, b}, nil)
	if err != nil {
		t.Fatal(err)
	}
	s.Corrections = []Correction{{Track: 0, Word: 2, Text: "café"}}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "models"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "models", "active"), []byte("nano"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("STUDIO_TEST_WORKER", "")
	dir := filepath.Join(root, "c")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	c := filepath.Join(dir, "mic.wav")
	if err := os.Link(b, c); err != nil {
		t.Fatal(err)
	}
	fresh, err := OpenSession(ctx, root, []string{a, c}, nil)
	if err != nil || fresh.Tracks[0].Preparation.Model != "nano" {
		t.Fatalf("did not use Nano on a fresh recording: %v", err)
	}
	cached, err := OpenSession(ctx, root, []string{a, b}, nil)
	if err != nil || cached.Tracks[0].Preparation.Model != "cohere" || len(cached.Corrections) != 1 {
		t.Fatalf("model switch replaced an edited session: %v", err)
	}
}

func TestSessionRejectsReplacedRecording(t *testing.T) {
	root, a, b := preparedRecordings(t)
	s, err := OpenSession(t.Context(), root, []string{b, a}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if s.Tracks[0].File != a || s.Tracks[0].Words[0].Text != "0" || s.Tracks[1].Words[0].Text != "1" {
		t.Fatal("recordings with the same basename lost their transcripts")
	}
	other, err := os.ReadFile(b)
	if err != nil {
		t.Fatal(err)
	}
	// #nosec G703 -- Both files belong to this test's temporary directory.
	if err := os.WriteFile(a, other, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.CheckRecordings(t.Context()); err == nil {
		t.Fatal("returned stale words after a recording changed while loading")
	}
	if _, err := OpenSession(t.Context(), root, []string{a, b}, nil); err == nil {
		t.Fatal("reused timings after a same-length replacement without a recogniser")
	}
}

func TestSavedCutStaysOnUnchangedMicrophone(t *testing.T) {
	root, a, b := preparedRecordings(t)
	open := func() *Session {
		t.Helper()
		s, err := OpenSession(t.Context(), root, []string{b, a}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	s := open()
	for i, ms := range []int64{300, 100} {
		next, err := s.WithCue(i, new(Frame(ms)))
		if err != nil {
			t.Fatal(err)
		}
		s = next
	}
	s.Cuts = []Cut{{StartFrame: 2205, EndFrame: 2206}}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	s, err := open().WithCue(0, new(Frame(510)))
	if err != nil {
		t.Fatal(err)
	}
	offset := s.OriginFrame - s.Tracks[1].PaddingFrames
	if len(s.Cuts) != 1 || s.Cuts[0].StartFrame+offset != 6615 || s.Cuts[0].EndFrame+offset != 6616 {
		t.Fatal("reopening and correcting the first mic lost or moved the cut on the second")
	}
}

func TestLegacySessionKeepsRoundedDelayAndCut(t *testing.T) {
	root, a, b := preparedRecordings(t)
	open := func() *Session {
		t.Helper()
		s, err := OpenSession(t.Context(), root, []string{a, b}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	path := filepath.Join(open().dir, "session.json")
	legacy := `{"Cues":[300,90],"OriginMS":300,"StartMS":305,"EndMS":860,"Cuts":[{"StartMS":10,"EndMS":210}]}`
	if err := os.WriteFile(path, []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	s := open()
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	s = open()
	// Rounding the two cues separately would move the second mic by a frame.
	if s.Tracks[1].PaddingFrames != 9262 || *s.StartFrame != 13450 || *s.EndFrame != 37926 ||
		len(s.Cuts) != 1 || s.Cuts[0].StartFrame+s.OriginFrame != 13672 || s.Cuts[0].EndFrame+s.OriginFrame != 22492 {
		t.Fatal("the frame-based session changed a millisecond edit")
	}
}

func TestOlderFramesConvertOnce(t *testing.T) {
	root, a, b := preparedRecordings(t)
	s, err := OpenSession(t.Context(), root, []string{a, b}, nil)
	if err != nil {
		t.Fatal(err)
	}
	edits := `{"CueFrames":[1001,503],"OriginFrame":1001,"StartFrame":1201,"EndFrame":9001,` +
		`"FrameCuts":[{"StartFrame":-51,"EndFrame":75}],"Music":{"Breaks":[{"Anchor":777}]}}`
	if err := os.WriteFile(filepath.Join(s.dir, "session.json"), []byte(`{"Version":6,"Edits":`+edits+`}`), 0o600); err != nil {
		t.Fatal(err)
	}
	check := func(s *Session, err error, scale int) *Session {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		if *s.CueFrames[0] != 1001*scale || *s.CueFrames[1] != 503*scale || s.OriginFrame != 1001*scale ||
			*s.StartFrame != 1201*scale || *s.EndFrame != 9001*scale ||
			s.Cuts[0] != (Cut{StartFrame: -51 * scale, EndFrame: 75 * scale}) || s.Music.Breaks[0].Anchor != 777*scale {
			t.Fatalf("edits are not at %d times the old frame count", scale)
		}
		return s
	}
	s, err = OpenSession(t.Context(), root, []string{a, b}, nil)
	s = check(s, err, 2)
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	s, err = OpenSession(t.Context(), root, []string{a, b}, nil)
	s = check(s, err, 2)
	path := filepath.Join(root, "old.jive")
	if err := s.SaveProject(t.Context(), path); err != nil {
		t.Fatal(err)
	}
	s, err = OpenProject(t.Context(), path)
	check(s, err, 2)
	// Projects carry their own version. Relabel this one as the old format.
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data = bytes.Replace(data, []byte(`"Version":7`), []byte(`"Version":6`), 1)
	// #nosec G703 -- The path is inside the test's temporary directory.
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	s, err = OpenProject(t.Context(), path)
	check(s, err, 4)
}

func TestProgrammeStaysRelativeToSync(t *testing.T) {
	s := &Session{Episode: Episode{Tracks: []Track{
		{Sound: Sound{DurationMS: 20000}}, {Sound: Sound{DurationMS: 20000}},
	}}, CueFrames: make([]*int, 2)}
	set := func(mic int, cue *int) {
		t.Helper()
		next, err := s.WithCue(mic, cue)
		if err != nil {
			t.Fatal(err)
		}
		s = next
	}
	set(0, new(Frame(8000)))
	set(1, new(Frame(4000)))
	s.StartFrame, s.EndFrame = new(Frame(10000)+1), new(Frame(12000)-1)
	set(0, nil)
	set(0, new(Frame(5010)+3))
	if *s.StartFrame-s.Tracks[1].PaddingFrames != Frame(6000)+1 || *s.EndFrame-s.Tracks[1].PaddingFrames != Frame(8000)-1 {
		t.Fatal("changing the first cue moved the programme on the unchanged microphone")
	}
}
