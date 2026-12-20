package review

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func preparedSession(t *testing.T) (*Session, string) {
	t.Helper()
	root, a, b := preparedRecordings(t)
	s, err := OpenSession(t.Context(), root, []string{a, b}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return s, root
}

func TestMoveProjectWithoutCache(t *testing.T) {
	s, root := preparedSession(t)
	ctx := t.Context()
	for i, point := range []int{1301, 700} {
		next, err := s.WithCue(i, &point)
		if err != nil {
			t.Fatal(err)
		}
		s = next
	}
	s.StartFrame, s.EndFrame = new(1502), new(20803)
	s.Cuts = []Cut{{StartFrame: 310, EndFrame: 901}, {StartFrame: 620, EndFrame: 1751, MuteTrack: 2}}
	s.Corrections = []Correction{{Track: 1, Word: 2, Text: "café"}}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	cached, err := OpenSession(ctx, root, []string{s.Tracks[0].File, s.Tracks[1].File}, nil)
	if err != nil || !slices.Equal(cached.Corrections, s.Corrections) || !reflect.DeepEqual(cached.Episode, s.Episode) {
		t.Fatalf("cached correction lost or applied to the original analysis: %v", err)
	}
	s = cached
	if err := s.SaveProject(ctx, filepath.Join(root, "edit.jive")); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(root, "renders"), filepath.Join(t.TempDir(), "cache")); err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(t.TempDir(), "episode")
	if err := os.Rename(root, moved); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", "")
	path := filepath.Join(moved, "edit.jive")
	got, err := OpenProject(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	s.Tracks[0].File = filepath.Join(moved, "a", "mic.wav")
	s.Tracks[1].File = filepath.Join(moved, "b", "mic.wav")
	if got.ProjectPath() != path || got.Title != s.Title || !reflect.DeepEqual(got.Episode, s.Episode) ||
		!reflect.DeepEqual(got.CueFrames, s.CueFrames) || !reflect.DeepEqual(got.StartFrame, s.StartFrame) ||
		!reflect.DeepEqual(got.EndFrame, s.EndFrame) || !slices.Equal(got.Cuts, s.Cuts) {
		t.Fatal("moving the project changed the recordings, analysis or edit")
	}
	got.Cuts = got.Cuts[1:]
	if err := got.Save(); err != nil {
		t.Fatal(err)
	}
	after, err := OpenProject(ctx, path)
	if err != nil || !slices.Equal(after.Cuts, s.Cuts[1:]) || !slices.Equal(after.Corrections, s.Corrections) {
		t.Fatalf("restoring the cut did not preserve the mute and correction: %v", err)
	}
}

func TestRejectInvalidCorrections(t *testing.T) {
	s, _ := preparedSession(t)
	for _, edits := range [][]Correction{
		{{Track: -1, Text: "missing"}},
		{{Word: 3, Text: "missing"}},
		{{Word: 1, Text: "untimed"}},
		{{Text: "first"}, {Text: "second"}},
		{{Text: ""}},
		{{Text: "two\nlines"}},
		{{Text: "two\u00a0words"}},
	} {
		s.Corrections = edits
		if err := s.Save(); err == nil {
			t.Errorf("saved invalid correction: %+v", edits)
		}
	}
}

func TestProjectRejectsMissingAndReplacedAudio(t *testing.T) {
	s, root := preparedSession(t)
	a, b := s.Tracks[0].File, s.Tracks[1].File
	ctx := t.Context()
	path := filepath.Join(root, "edit.jive")
	if err := s.SaveProject(ctx, path); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(a); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenProject(ctx, path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing recording: %v", err)
	}
	other, err := os.ReadFile(b)
	if err != nil {
		t.Fatal(err)
	}
	// #nosec G703 -- Both files belong to this test's temporary directory.
	if err := os.WriteFile(a, other, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenProject(ctx, path); err == nil || !strings.Contains(err.Error(), a) {
		t.Fatalf("did not identify the changed recording: %v", err)
	}
	if err := s.SaveProject(ctx, path); err == nil {
		t.Fatal("reassigned saved timings to a replacement recording")
	}
}

func TestFailedSaveKeepsLastProject(t *testing.T) {
	s, root := preparedSession(t)
	ctx := t.Context()
	path := filepath.Join(root, "edit.jive")
	if err := s.SaveProject(ctx, path); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(root, "other.jive")
	if err := os.Link(s.Tracks[0].File, other); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveProject(ctx, other); !errors.Is(err, os.ErrExist) || s.ProjectPath() != path {
		t.Fatalf("saved over a recording or switched project after a failed save: %v", err)
	}
	s.Cuts = []Cut{{EndFrame: 50, MuteTrack: 3}}
	if err := s.Save(); err == nil {
		t.Fatal("saved a mute for a missing microphone")
	}
	got, err := OpenProject(ctx, path)
	if err != nil || len(got.Cuts) != 0 {
		t.Fatalf("lost the last valid save: %v", err)
	}
	got.Corrections = []Correction{{Track: 0, Word: 0, Text: "zero"}}
	if err := got.Save(); err != nil {
		t.Fatal(err)
	}
	s.Cuts = nil
	if err := s.Save(); err == nil {
		t.Fatal("an older session overwrote a newer save")
	}
}
