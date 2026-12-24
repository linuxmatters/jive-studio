package review

import (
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

func TestProjectKeepsItsProfile(t *testing.T) {
	s, root := preparedSession(t)
	ctx := t.Context()
	freshComputer(t)
	settings := profile.Settings{Name: "Garden Chat", Prefix: "GC", Language: "de", Music: map[string]profile.Track{}}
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
	clip := func(role string) *Clip {
		c, err := OpenProfileClip(ctx, show, role)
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
	s.Music.Intro.Cue, s.Music.Sting.Cue, other.Cue = 67001, -1, other.Frames
	s.Publication = &Publication{Profile: show, Number: "7"}
	path := filepath.Join(root, "mix.jive")
	if err := s.SaveProject(ctx, path); err != nil {
		t.Fatal(err)
	}
	var stored int
	if err := s.store.db.QueryRowContext(ctx, "SELECT count(DISTINCT hash) FROM assets").Scan(&stored); err != nil || stored != 2 {
		t.Fatalf("stored the profile's clips twice: %d assets, %v", stored, err)
	}
	closeSession(t, s)

	// Change the installed profile, delete it, then move to another computer.
	changed := show
	changed.Prefix, changed.Music = "NEW", nil
	if changed, err = profile.Save(ctx, changed); err != nil {
		t.Fatal(err)
	}
	for _, step := range []func(){
		func() {},
		func() {
			if err := profile.Delete(changed.ID); err != nil {
				t.Fatal(err)
			}
		},
		func() { freshComputer(t) },
	} {
		step()
		got := openProject(t, path)
		if !reflect.DeepEqual(got.Music, s.Music) || !reflect.DeepEqual(got.Publication, s.Publication) || got.Publication.Base() != "GC7" {
			t.Fatal("the installed profile changed the episode")
		}
		if got.Music.Sting.Cue != -1 || got.Music.Sting.VoiceEntry() != got.Music.Sting.Frames || got.Music.Breaks[2].Clip.Cue != other.Frames {
			t.Fatal("handover lost the distinction between automatic and confirmed end")
		}
		closeSession(t, got)
	}
	// The clips stay when the producer chooses no profile.
	got := openProject(t, path)
	got.Publication = &Publication{}
	if err := got.Save(); err != nil {
		t.Fatal(err)
	}
	closeSession(t, got)
	if got = openProject(t, path); !reflect.DeepEqual(got.Music, s.Music) || got.Publication.Profile.ID != "" {
		t.Fatal("removing the profile changed the assigned clips")
	}
}
