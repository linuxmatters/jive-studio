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

func TestPortableProfile(t *testing.T) {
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
	if err != nil || first.ID != second.ID || first.Revision == second.Revision || second.Updated.IsZero() {
		t.Fatalf("edit did not change the version: %v", err)
	}
	if _, err := profile.Save(ctx, first); err == nil {
		t.Fatal("stale edit replaced the current profile")
	}
	if list, err := profile.List(); err != nil || len(list) != 1 || list[0].Ref != second.Ref {
		t.Fatalf("listed more than the latest version: %v", err)
	}
	raw, err := second.Encode()
	if err != nil || bytes.Contains(raw, []byte(source)) {
		t.Fatalf("export is not self-contained: %v", err)
	}
	path := filepath.Join(t.TempDir(), "show.jive-profile")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(source); err != nil {
		t.Fatal(err)
	}

	freshComputer(t)
	t.Setenv("PATH", "")
	if _, err := profile.Load(ctx, first.ID); err == nil {
		t.Fatal("profile leaked across computers")
	}
	incoming, err := profile.Read(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := profile.Install(incoming); err != nil {
		t.Fatal(err)
	}
	restored, err := profile.Load(ctx, second.ID)
	if err != nil || !reflect.DeepEqual(restored, second) {
		t.Fatalf("handover lost the settings or assets: %v", err)
	}
	if !slices.Equal(restored.Bumpers(), []string{"bumper-1", "bumper-2", "bumper-10"}) || restored.ClipName("bumper-10") != "Questions" {
		t.Fatal("lost named bumpers on import")
	}
	if saved, err := profile.Save(ctx, restored); err != nil || saved.Ref != second.Ref || !saved.Updated.Equal(second.Updated) {
		t.Fatalf("saving without a change made a new version: %v", err)
	}
	if err := profile.Delete(second.ID); err != nil {
		t.Fatal(err)
	}
	if list, err := profile.List(); err != nil || len(list) != 0 {
		t.Fatalf("deleted profile remained in the list: %v", err)
	}
}

// A profile from before profiles had a spoken language.
const earlierProfile = `{"Version":1,"ID":"user-e77e8be721f89e16f81281803f80d1f6","Revision":"399bcb2d767b6de294ce4aaa05ef6a96c77248baeacacd1e1330ab3427ab9a5a","Updated":"2026-12-24T12:13:45Z","Name":"Garden Chat","Hosts":"sam, lee","Prefix":"GC","Artist":"","Album":"","Comment":"","TextColour":"","BarColour":"","Website":"","VideoTitle":"","VideoDescription":""}`

func TestEarlierProfileStaysTheSame(t *testing.T) {
	freshComputer(t)
	ctx := t.Context()
	s, err := profile.Decode(ctx, []byte(earlierProfile))
	if err != nil {
		t.Fatal(err)
	}
	if err := profile.Install(s); err != nil {
		t.Fatal(err)
	}
	saved, err := profile.Save(ctx, s)
	if err != nil {
		t.Fatal(err)
	}
	if raw, err := saved.Encode(); err != nil || string(raw) != earlierProfile {
		t.Fatalf("an earlier profile changed: %v\n%s", err, raw)
	}
}

func TestImportCannotReplaceProfiles(t *testing.T) {
	freshComputer(t)
	ctx := t.Context()
	incoming, err := profile.Save(ctx, profile.Settings{Name: "First Show"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := incoming.Encode()
	if err != nil {
		t.Fatal(err)
	}
	freshComputer(t)
	path := filepath.Join(t.TempDir(), "incoming.jive-profile")
	for name, data := range map[string][]byte{
		"path":           bytes.ReplaceAll(raw, []byte(incoming.ID), []byte("../first-show")),
		"altered":        bytes.ReplaceAll(raw, []byte("First Show"), []byte("Other")),
		"external asset": append([]byte("{\"Path\":\"/tmp/cover.png\","), raw[1:]...),
		"duplicate":      append([]byte("{\"Version\":1,"), raw[1:]...),
	} {
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := profile.Read(ctx, path); err == nil {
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
	unrelated, err := profile.Read(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := profile.Install(unrelated); err == nil {
		t.Fatal("accepted an unrelated profile with the same name")
	}
	list, err := profile.List()
	if err != nil || len(list) != 1 || list[0].Ref != other.Ref {
		t.Fatal("an import replaced a profile")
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
