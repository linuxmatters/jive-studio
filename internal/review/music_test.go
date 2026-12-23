package review

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/profile"
)

func freshComputer(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"XDG_CONFIG_HOME", "HOME", "AppData"} {
		t.Setenv(name, dir)
	}
}

func TestProfileMusicKeepsAssignmentsWithoutBranding(t *testing.T) {
	s, root := preparedSession(t)
	ctx := t.Context()
	freshComputer(t)
	settings := profile.Settings{Name: "Garden Chat", Music: map[string]profile.Track{}}
	for i, role := range []string{"intro", "bumper-1", "bumper-2", "outro"} {
		wav := filepath.Join(t.TempDir(), "clip.wav")
		if err := media.Encode(ctx, wav, make([]int32, 88200+i), 44100); err != nil {
			t.Fatal(err)
		}
		audio, err := profile.ReadAsset(wav)
		if err != nil {
			t.Fatal(err)
		}
		settings.Music[role] = profile.Track{Audio: audio, Cue: new(44100)}
	}
	show, err := profile.Save(ctx, settings)
	if err != nil {
		t.Fatal(err)
	}
	data, err := profile.Export(show.Ref)
	if err != nil {
		t.Fatal(err)
	}
	shared := filepath.Join(t.TempDir(), "show.jive-profile")
	if err := os.WriteFile(shared, data, 0o600); err != nil {
		t.Fatal(err)
	}
	clip := func(role string) *Clip {
		c, err := OpenProfileClip(ctx, show.Ref, role)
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
	freshComputer(t)
	got, err := OpenProject(ctx, path)
	if err != nil || !reflect.DeepEqual(got.Music, s.Music) {
		t.Fatalf("opening a project without its profile changed the music: %v", err)
	}
	if got.Music.Check(ctx) == nil {
		t.Fatal("found music from a missing profile")
	}
	if _, err := profile.Import(ctx, shared); err != nil {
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
	got.Music.Sting.Profile = show.Ref
	got.Music.Sting.SHA256 = other.SHA256
	if got.Music.Check(ctx) == nil {
		t.Fatal("substituted a different bumper")
	}
}
