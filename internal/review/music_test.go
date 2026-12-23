package review

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/profile"
)

func TestProfileMusicKeepsAssignmentsWithoutBranding(t *testing.T) {
	s, root := preparedSession(t)
	ctx := t.Context()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("AppData", t.TempDir())
	if err := profile.Unlock("000000"); err != nil {
		t.Fatal(err)
	}
	clip := func(role string) *Clip {
		c, err := OpenProfileClip(ctx, profile.LinuxMatters, role)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	other := clip("bumper-2")
	s.Music = Music{
		Intro: clip("intro"), Sting: clip("bumper-1"), Outro: clip("outro"),
		Breaks: []Break{{Anchor: 101}, {Anchor: 302}, {Anchor: 501, Clip: other}},
	}
	if err := s.Music.Check(ctx); err != nil {
		t.Fatal(err)
	}
	s.Music.Intro.Cue, s.Music.Sting.Cue, other.Cue = 67001, -1, other.Frames
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(s.dir, "session.json")
	path := filepath.Join(root, "mix.jive")
	if err := s.SaveProject(ctx, path); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{cache, path} {
		var saved struct{ Version int }
		if err := readJSON(file, &saved); err != nil || saved.Version < 5 {
			t.Fatalf("an older writer could discard profile music in %s: %v", file, err)
		}
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("AppData", t.TempDir())
	got, err := OpenProject(ctx, path)
	if err != nil || !reflect.DeepEqual(got.Music, s.Music) {
		t.Fatalf("opening a locked project changed the music: %v", err)
	}
	if got.Music.Check(ctx) == nil {
		t.Fatal("reopening transferred the unlock")
	}
	if err := profile.Unlock("000000"); err != nil {
		t.Fatal(err)
	}
	if err := got.Music.Check(ctx); err != nil {
		t.Fatal(err)
	}
	if got.Music.Sting.Cue != -1 || got.Music.Sting.VoiceEntry() != got.Music.Sting.Frames ||
		got.Music.Breaks[2].Clip.Cue != other.Frames {
		t.Fatal("handover lost the distinction between automatic and confirmed end")
	}
	reused, err := ReuseMusic(ctx, path)
	if err != nil || !reflect.DeepEqual(reused.Sting, s.Music.Sting) || len(reused.Breaks) != 0 {
		t.Fatalf("reuse changed the default or copied an override: %v", err)
	}
	got.Music.Sting.Profile.Revision = "missing"
	if got.Music.Check(ctx) == nil {
		t.Fatal("substituted a different profile revision")
	}
	got.Music.Sting.Profile = profile.LinuxMatters
	got.Music.Sting.SHA256 = other.SHA256
	if got.Music.Check(ctx) == nil {
		t.Fatal("substituted a different bumper")
	}
}
