package review

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

func TestMain(m *testing.M) {
	if path := os.Getenv("STUDIO_TEST_SAVE"); path != "" {
		fmt.Fprintln(os.Stderr, saveUntilKilled(path))
		os.Exit(1)
	}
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
	for i := range os.Args[6:] {
		data := fmt.Sprintf(`{"Track":"mic.wav","Preparation":{"Model":"%s","Language":"%s"},"DurationMS":1000,"Words":[{"Text":"%d","StartMS":20,"EndMS":100},{"Text":"untimed"},{"Text":"cafe","StartMS":200,"EndMS":600}]}`, os.Args[3], os.Args[4], i)
		// #nosec G703 -- OpenSession passes the test's private preparation directory.
		if err := os.WriteFile(filepath.Join(os.Args[5], fmt.Sprintf("%d.json", i)), []byte(data), 0o600); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("{\"Track\":%d,\"Done\":1}\n", i)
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
	closeSession(t, openSession(t, root, a, b))
	t.Setenv("STUDIO_TEST_WORKER", "unavailable")
	return root, a, b
}

func TestInterruptedImportDoesNotPublishPartialSession(t *testing.T) {
	root, a, b := recordings(t)
	paths := []string{a, b}
	t.Setenv("STUDIO_TEST_WORKER", "interrupt")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	_, err := OpenSession(ctx, root, imported("en", paths...), func(p Progress) {
		if len(p.Tracks) != 0 && p.Tracks[0].Done == 1 {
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
	openSession(t, root, paths...)
}

func TestModelChoiceAppliesOnlyToFreshImports(t *testing.T) {
	root, a, b := preparedRecordings(t)
	s := openSession(t, root, a, b)
	s.Corrections = []Correction{{Track: 0, Word: 2, Text: "café"}}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	closeSession(t, s)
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
	if fresh := openSession(t, root, a, c); fresh.Tracks[0].Preparation.Model != "nano" {
		t.Fatal("did not use Nano on a fresh recording")
	}
	if cached := openSession(t, root, a, b); cached.Tracks[0].Preparation.Model != "cohere" || len(cached.Corrections) != 1 {
		t.Fatal("model switch replaced an edited session")
	}
}

// Without this, a better version of Studio gives the old words again.
func TestTranscriptFromEarlierRulesIsOutdated(t *testing.T) {
	root, a, b := preparedRecordings(t)
	if c := FindCached(t.Context(), root, []string{a, b}, "en"); !c.Transcripts || !c.Outdated {
		t.Fatalf("a transcript without rules counts as new: %+v", c)
	}
}

func TestNoProfileIgnoresTheLastOne(t *testing.T) {
	freshComputer(t)
	last, err := profile.Save(t.Context(), profile.Settings{Name: "Another show"})
	if err != nil {
		t.Fatal(err)
	}
	if err := profile.Remember(last.ID); err != nil {
		t.Fatal(err)
	}
	root, a, b := recordings(t)
	if s := openSession(t, root, a, b); s.Publication.Profile.ID != "" {
		t.Fatalf("a project without a profile uses %q", s.Publication.Profile.Name)
	}
}

func TestSecondLanguageHasItsOwnTranscript(t *testing.T) {
	root, a, b := recordings(t)
	closeSession(t, openSession(t, root, a, b))
	s, err := OpenSession(t.Context(), root, imported("de", a, b), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer closeSession(t, s)
	if err := s.CheckRecordings(t.Context()); err != nil || s.Language() != "de" {
		t.Fatalf("a German import opened the transcript in %s: %v", s.Language(), err)
	}
}

func TestSessionRejectsReplacedRecording(t *testing.T) {
	root, a, b := preparedRecordings(t)
	s := openSession(t, root, b, a)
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
	if _, err := OpenSession(t.Context(), root, imported("en", a, b), nil); err == nil {
		t.Fatal("reused timings after a same-length replacement without a recogniser")
	}
}

func TestSavedCutStaysOnUnchangedMicrophone(t *testing.T) {
	root, a, b := preparedRecordings(t)
	s := openSession(t, root, b, a)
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
	closeSession(t, s)
	s, err := openSession(t, root, b, a).WithCue(0, new(Frame(510)))
	if err != nil {
		t.Fatal(err)
	}
	offset := s.OriginFrame - s.Tracks[1].PaddingFrames
	if len(s.Cuts) != 1 || s.Cuts[0].StartFrame+offset != 6615 || s.Cuts[0].EndFrame+offset != 6616 {
		t.Fatal("reopening and correcting the first mic lost or moved the cut on the second")
	}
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

func TestFirstSaveKeepsOnlyTheTranscripts(t *testing.T) {
	root, a, b := preparedRecordings(t) // No recogniser from here on.
	s := openSession(t, root, a, b)
	s.Corrections = []Correction{{Track: 0, Word: 2, Text: "café"}}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveProject(t.Context(), filepath.Join(root, "episode.jive")); err != nil {
		t.Fatal(err)
	}
	if next := openSession(t, root, a, b); next.Resumed || len(next.Corrections) != 0 {
		t.Fatal("a new import brought back the edits from before the first save")
	}
}

func TestTranscribeAgainKeepsEarlierWorkUntilComplete(t *testing.T) {
	root, a, b := preparedRecordings(t)
	s := openSession(t, root, a, b)
	s.Corrections = []Correction{{Track: 0, Word: 2, Text: "café"}}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	closeSession(t, s)
	again := imported("en", a, b)
	again.Fresh = true
	if _, err := OpenSession(t.Context(), root, again, nil); err == nil {
		t.Fatal("transcribed without a recogniser")
	}
	kept := openSession(t, root, a, b)
	if len(kept.Corrections) != 1 {
		t.Fatal("a failed transcription destroyed the earlier work")
	}
	closeSession(t, kept)
	t.Setenv("STUDIO_TEST_WORKER", "")
	next, err := OpenSession(t.Context(), root, again, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer closeSession(t, next)
	if len(next.Corrections) != 0 {
		t.Fatal("the new transcript kept corrections to the old words")
	}
}
