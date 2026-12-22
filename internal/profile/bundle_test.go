package profile_test

import (
	"bytes"
	"image"
	"image/png"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"golang.org/x/image/font/gofont/goregular"
)

func freshComputer(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("AppData", dir)
}

func TestPortableRevisions(t *testing.T) {
	freshComputer(t)
	ctx := t.Context()
	source := filepath.Join(t.TempDir(), "intro.wav")
	if err := media.Encode(ctx, source, make([]int32, 4410), 44100); err != nil {
		t.Fatal(err)
	}
	audio, err := profile.ReadAsset(source)
	if err != nil {
		t.Fatal(err)
	}
	var art bytes.Buffer
	if err := png.Encode(&art, image.NewRGBA(image.Rect(0, 0, 32, 32))); err != nil {
		t.Fatal(err)
	}
	cue := 0
	first, err := profile.Save(ctx, profile.Settings{
		Name: "Offline", Prefix: "OFF-", Hosts: "sam, lee", Artist: "Sam", Album: "Series 1", Comment: "A show",
		TextColour: "#ABCDEF", BarColour: "#010203", Regular: goregular.TTF, Bold: goregular.TTF,
		Cover: art.Bytes(), Background: art.Bytes(), Thumbnail: art.Bytes(),
		Website: "https://example.org/<nn>/\n<title>", VideoTitle: "<title>", VideoDescription: "<episode_summary>",
		Music: map[string]profile.Track{"intro": {Audio: audio, Cue: &cue}, "bumper-1": {Audio: audio}},
	})
	if err != nil {
		t.Fatal(err)
	}
	next := first
	next.Website = "New template"
	next.Music = maps.Clone(first.Music)
	next.Music[next.NewBumper()] = profile.Track{Audio: audio, Name: "News"}
	next.Music["bumper-10"] = profile.Track{Audio: audio, Name: "Questions", Cue: &cue}
	second, err := profile.Save(ctx, next)
	if err != nil || first.ID != second.ID || first.Revision == second.Revision {
		t.Fatalf("edit did not create a revision: %v", err)
	}
	if _, err := profile.Save(ctx, first); err == nil {
		t.Fatal("stale edit replaced the current profile")
	}
	var paths []string
	for _, s := range []profile.Settings{first, second} {
		raw, err := profile.Export(s.Ref)
		if err != nil || bytes.Contains(raw, []byte(source)) {
			t.Fatalf("export is not self-contained: %v", err)
		}
		path := filepath.Join(t.TempDir(), "show.jive-profile")
		if err := os.WriteFile(path, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}
	if err := os.Remove(source); err != nil {
		t.Fatal(err)
	}
	if _, err := profile.Import(ctx, paths[0]); err != nil {
		t.Fatal(err)
	}
	list, err := profile.List()
	if err != nil || len(list) != 1 || list[0].Ref != second.Ref {
		t.Fatalf("importing an earlier revision rolled back the edited profile: %v", err)
	}
	if _, err := profile.Export(list[0].Ref); err != nil {
		t.Fatal(err)
	}
	next = second
	next.Website = "Another edit"
	if _, err := profile.Save(ctx, next); err != nil {
		t.Fatalf("importing an earlier revision blocked editing: %v", err)
	}
	t.Setenv("PATH", "")
	for _, order := range [][2]int{{0, 1}, {1, 0}} {
		freshComputer(t)
		if _, err := profile.Resolve(first.Ref); err == nil {
			t.Fatal("profile leaked across computers")
		}
		for _, i := range order {
			if _, err := profile.Import(ctx, paths[i]); err != nil {
				t.Fatal(err)
			}
		}
		revisions := []profile.Settings{first, second}
		current, err := profile.List()
		if err != nil || len(current) != 1 || current[0].Ref != revisions[order[1]].Ref {
			t.Fatalf("picker lost the last new revision: %v", err)
		}
		earlier, err := profile.Earlier()
		if err != nil || len(earlier) != 1 || earlier[0].Ref != revisions[order[0]].Ref {
			t.Fatalf("picker lost the previously installed revision: %v", err)
		}
		if err := profile.Delete(earlier[0].Ref); err == nil {
			t.Fatal("stale deletion hid the current revision")
		}
		if err := profile.Delete(current[0].Ref); err != nil {
			t.Fatal(err)
		}
		for _, list := range []func() ([]profile.Settings, error){profile.List, profile.Earlier} {
			if choices, err := list(); err != nil || len(choices) != 0 {
				t.Fatalf("deleted profile remained in the picker: %v", err)
			}
		}
		for _, want := range revisions {
			if got, err := profile.Resolve(want.Ref); err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("handover or deletion lost the episode's settings or assets: %v", err)
			}
		}
		restored, err := profile.Import(ctx, paths[1])
		if err != nil || !slices.Equal(restored.Bumpers(), []string{"bumper-1", "bumper-2", "bumper-10"}) ||
			restored.ClipName("bumper-10") != "Questions" {
			t.Fatalf("lost named bumpers on reimport: %v", err)
		}
		if saved, err := profile.Save(ctx, restored); err != nil || saved.Ref != second.Ref {
			t.Fatalf("could not reuse the restored revision: %v", err)
		}
	}
}

func TestImportCannotReplaceOrActivateProfiles(t *testing.T) {
	freshComputer(t)
	ctx := t.Context()
	incoming, err := profile.Save(ctx, profile.Settings{Name: "First Show"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := profile.Export(incoming.Ref)
	if err != nil {
		t.Fatal(err)
	}
	freshComputer(t)
	path := filepath.Join(t.TempDir(), "incoming.jive-profile")
	for name, data := range map[string][]byte{
		"path":           bytes.ReplaceAll(raw, []byte(incoming.ID), []byte("../linux-matters.enabled")),
		"reserved":       bytes.ReplaceAll(raw, []byte(incoming.ID), []byte(profile.LinuxMatters.ID)),
		"altered":        bytes.ReplaceAll(raw, []byte("First Show"), []byte("Other")),
		"external asset": append([]byte("{\"Path\":\"/tmp/cover.png\","), raw[1:]...),
		"duplicate":      append([]byte("{\"Version\":1,"), raw[1:]...),
	} {
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := profile.Import(ctx, path); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
	other, err := profile.Save(ctx, profile.Settings{Name: "first show"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := profile.Import(ctx, path); err == nil {
		t.Fatal("accepted an unrelated profile with the same name")
	}
	list, err := profile.List()
	if err != nil || len(list) != 1 || list[0].Ref != other.Ref {
		t.Fatal("an import replaced a profile")
	}
	if _, err := profile.Resolve(profile.LinuxMatters); err == nil {
		t.Fatal("import activated Linux Matters")
	}
	if err := profile.Unlock("000000"); err != nil {
		t.Fatal(err)
	}
	if _, err := profile.Export(profile.LinuxMatters); err == nil {
		t.Fatal("exported the built-in profile")
	}
	if err := profile.Delete(profile.LinuxMatters); err == nil {
		t.Fatal("deleted the built-in profile")
	}
}

func TestRejectUnusableAssetsAndUnsafeSettings(t *testing.T) {
	freshComputer(t)
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "clip.wav")
	if err := media.Encode(ctx, path, make([]int32, 1000), 44100); err != nil {
		t.Fatal(err)
	}
	audio, err := profile.ReadAsset(path)
	if err != nil {
		t.Fatal(err)
	}
	late := 1001
	for _, s := range []profile.Settings{
		{Name: "LINUX - Matters"},
		{Name: "Path", Prefix: "../../escape"},
		{Name: "Control", Artist: "x\x00y"},
		{Name: "Colour", TextColour: "#ABCXYZ"},
		{Name: "Image", Cover: []byte("invalid")},
		{Name: "Font", Regular: []byte("invalid")},
		{Name: "Role", Music: map[string]profile.Track{"advert": {Audio: audio}}},
		{Name: "Alias", Music: map[string]profile.Track{"bumper-01": {Audio: audio}}},
		{Name: "Label", Music: map[string]profile.Track{"bumper-3": {Audio: audio, Name: "a\nb"}}},
		{Name: "Audio", Music: map[string]profile.Track{"intro": {Audio: []byte("invalid")}}},
		{Name: "Cue", Music: map[string]profile.Track{"intro": {Audio: audio, Cue: &late}}},
	} {
		if _, err := profile.Save(ctx, s); err == nil {
			t.Errorf("accepted %s", s.Name)
		}
	}
}
