package review

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/profile"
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

func TestSoloRecordingNeedsNoSync(t *testing.T) {
	root, a, _ := recordings(t)
	s, err := OpenSession(t.Context(), root, []string{a}, nil)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "solo.jive")
	if err := s.SaveProject(t.Context(), path); err != nil {
		t.Fatal(err)
	}
	got, err := OpenProject(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Synced() || slices.ContainsFunc(got.Markers, func(m Marker) bool { return m.Kind == "Sync" }) {
		t.Fatal("a solo recording asked for a sync point")
	}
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
	s.Publication = &Publication{Profile: profile.Ref{ID: "show", Revision: "1"}, Number: "98", Outputs: []string{".mp3"}}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	cached, err := OpenSession(ctx, root, []string{s.Tracks[0].File, s.Tracks[1].File}, nil)
	if err != nil || !slices.Equal(cached.Corrections, s.Corrections) || !reflect.DeepEqual(cached.Episode, s.Episode) {
		t.Fatalf("cached correction lost or applied to the original analysis: %v", err)
	}
	if !reflect.DeepEqual(cached.Publication, s.Publication) {
		t.Fatal("preparation cache lost the chosen profile")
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
	var saved projectFile
	if _, err := saved.load(path); err != nil || saved.Version < 5 {
		t.Fatalf("prepared project allows an older writer to drop the profile: %d, %v", saved.Version, err)
	}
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
	if !reflect.DeepEqual(got.Publication, s.Publication) {
		t.Fatal("offline handover lost the chosen profile")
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

func musicClip(t *testing.T, path string, channels int) *Clip {
	t.Helper()
	if err := media.EncodeChannels(t.Context(), path, make([]int32, 4801*channels), 48000, channels); err != nil {
		t.Fatal(err)
	}
	c, err := OpenClip(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestMoveAndReuseMusic(t *testing.T) {
	s, root := preparedSession(t)
	ctx := t.Context()
	sting := musicClip(t, filepath.Join(root, "sting.flac"), 2)
	other := musicClip(t, filepath.Join(root, "other.wav"), 1)
	if sting.Rate != 48000 || sting.Frames != 4801 || sting.Cue != -1 || sting.VoiceEntry() != sting.Frames {
		t.Fatalf("lost the end of the native clip: %+v", sting)
	}
	sting.Cue = 3789
	s.Music = Music{Sting: sting, Breaks: []Break{
		{Anchor: 89, Clip: other},
		{Anchor: 89, Advert: true, Clip: other},
		{Anchor: 57, Silent: true},
		{Anchor: 33, Advert: true},
	}}
	if s.Music.OutputChannels() != 1 {
		t.Fatal("an unused stereo sting changed the layout")
	}
	s.Music.Breaks = append(s.Music.Breaks, Break{Anchor: 2701})
	if s.Music.OutputChannels() != 2 {
		t.Fatal("the default sting lost its stereo channels")
	}
	s.Music.Channels = 1
	s.Music.Intro, s.Music.Outro = sting, sting
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	var legacy struct {
		CueFrames []*int
		Cues      []*int64
		Version   int
	}
	if err := readJSON(filepath.Join(s.dir, "session.json"), &legacy); err != nil {
		t.Fatal(err)
	}
	if len(legacy.Cues) != 0 || len(legacy.CueFrames) != 0 {
		t.Fatal("an older editor could load the cache and discard advert assignments on save")
	}
	cached, err := OpenSession(ctx, root, []string{s.Tracks[0].File, s.Tracks[1].File}, nil)
	if err != nil || !reflect.DeepEqual(cached.Music, s.Music) {
		t.Fatalf("lost music in the preparation cache: %v", err)
	}
	if err := cached.SaveProject(ctx, filepath.Join(root, "mix.jive")); err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(t.TempDir(), "episode")
	if err := os.Rename(root, moved); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(moved, "mix.jive")
	if err := readJSON(path, &legacy); err != nil || legacy.Version <= 2 {
		t.Fatalf("an older editor could open the running order as a sting-only mix: %v", err)
	}
	got, err := OpenProject(ctx, path)
	sting.File, other.File = filepath.Join(moved, "sting.flac"), filepath.Join(moved, "other.wav")
	if err != nil || !reflect.DeepEqual(got.Music, s.Music) || got.Music.OutputChannels() != 1 {
		t.Fatalf("moving the project changed the mix: %v", err)
	}
	for _, file := range []string{other.File, got.Tracks[0].File} {
		if err := os.Remove(file); err != nil {
			t.Fatal(err)
		}
	}
	reused, err := ReuseMusic(ctx, path)
	if err != nil || !reflect.DeepEqual(reused, Music{Intro: sting, Sting: sting, Outro: sting}) {
		t.Fatalf("could not reuse just the roles and cues: %v", err)
	}
}

func TestMissingOrChangedMusicKeepsAssignmentForRepair(t *testing.T) {
	s, root := preparedSession(t)
	ctx := t.Context()
	path, music := filepath.Join(root, "mix.jive"), filepath.Join(root, "intro.wav")
	s.Music.Intro = musicClip(t, music, 1)
	if err := s.SaveProject(ctx, path); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(music, music+".original"); err != nil {
		t.Fatal(err)
	}
	got, err := OpenProject(ctx, path)
	if err != nil || !reflect.DeepEqual(got.Music, s.Music) {
		t.Fatalf("could not open the missing clip for repair: %v", err)
	}
	if err := got.Music.Check(ctx); !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), music) {
		t.Fatalf("missing music: %v", err)
	}
	if err := os.Link(s.Tracks[0].File, music); err != nil {
		t.Fatal(err)
	}
	got, err = OpenProject(ctx, path)
	if err != nil || !reflect.DeepEqual(got.Music, s.Music) {
		t.Fatalf("could not open the changed clip for repair: %v", err)
	}
	if err := got.Music.Check(ctx); err == nil || !strings.Contains(err.Error(), music) {
		t.Fatalf("changed music: %v", err)
	}
	got.Music.Channels = 2
	if err := got.Save(); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(music+".original", music); err != nil {
		t.Fatal(err)
	}
	after, err := OpenProject(ctx, path)
	if err != nil || after.Music.Check(ctx) != nil || !reflect.DeepEqual(after.Music, got.Music) {
		t.Fatalf("saving an edit lost the original assignment: %v", err)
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
