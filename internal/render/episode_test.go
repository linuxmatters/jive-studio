package render_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
)

// The new producer's filenames must not override a confirmed show choice.
func TestPublicationFollowsProjectNotRecordingNames(t *testing.T) {
	dir := t.TempDir()
	s := recordings(t, dir, 44100, 44100, make([]int32, 4410), make([]int32, 4410))
	if len(render.Metadata(render.Details(s)).Cover()) != 0 {
		t.Fatal("applied branding to unrelated recordings")
	}
	rename := func(i int, name string) {
		t.Helper()
		next := filepath.Join(dir, name)
		if err := os.Rename(s.Tracks[i].File, next); err != nil {
			t.Fatal(err)
		}
		s.Tracks[i].File = next
	}
	rename(0, "LMP-98-Sam.wav")
	rename(1, "LMP-99-Lee.flac")
	if render.Details(s).Show != "" {
		t.Fatal("applied a preset to conflicting episode numbers")
	}
	rename(1, "LMP-98-Lee-LUFS-16-processed.flac")
	p := render.Details(s)
	if p.Number != "98" || p.Show != "" || len(render.Metadata(p).Cover()) != 0 {
		t.Fatal("matching recordings must only suggest the number and profile")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	p.Show = "Linux Matters"
	if profile.Unlock("999999") == nil || len(render.Metadata(p).Cover()) != 0 {
		t.Fatal("wrong PIN or typed name activated branding")
	}
	p.Profile = profile.LinuxMatters
	if _, err := render.Thumbnail(p); err == nil {
		t.Fatal("another presenter's profile activated branding")
	}
	if err := profile.Unlock("000000"); err != nil {
		t.Fatal(err)
	}
	if p.Base() != "LMP98" || len(render.Metadata(p).Cover()) == 0 {
		t.Fatal("profile did not select the artwork and naming")
	}
	p.Profile = profile.Ref{}
	if p.Base() == "LMP98" || len(render.Metadata(p).Cover()) != 0 {
		t.Fatal("typed show name selected an unlocked profile")
	}
	p.Show, p.Number, p.Title = "Other", "5", "An episode"
	p.Outputs = []string{".opus"}
	s.Music.Channels = 2
	s.Publication = &p
	if err := s.SaveProject(t.Context(), filepath.Join(dir, "edit.jive")); err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(t.TempDir(), "offline")
	if err := os.Rename(dir, moved); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", "")
	opened, err := review.OpenProject(t.Context(), filepath.Join(moved, "edit.jive"))
	if err != nil {
		t.Fatal(err)
	}
	got := render.Details(opened)
	if !reflect.DeepEqual(got, p) || got.Base() != "Other-5" || len(render.Metadata(got).Cover()) != 0 || opened.Music.OutputChannels() != 2 {
		t.Fatal("reopening replaced the saved publication details")
	}
}

// A saved thumbnail request is not consent to produce a video or to
// substitute the new default set of files.
func TestLegacyThumbnailDoesNotStartVideo(t *testing.T) {
	dir := t.TempDir()
	s := recordings(t, dir, 44100, 44100, make([]int32, 4410), make([]int32, 4410))
	s.Publication = &review.Publication{Outputs: []string{".png"}}
	out := filepath.Join(dir, "export")
	if err := render.ExportEpisode(t.Context(), s, out, false, func(render.Result) {}); err == nil {
		t.Fatal("exported files for an obsolete selection")
	}
	if _, err := os.Stat(out); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("started an export without a current selection")
	}
}

// A collision must not overwrite a recording or suppress unrelated files.
func TestEpisodeReportsCollisionWithoutReplacingFile(t *testing.T) {
	dir := exportDestination(t)
	s := recordings(t, dir, 44100, 44100, make([]int32, 4410), make([]int32, 4410))
	s.Publication = &review.Publication{Show: "first", Outputs: []string{".wav", ".flac"}}
	before, err := os.Stat(s.Tracks[0].File)
	if err != nil {
		t.Fatal(err)
	}
	results := make(map[string]render.Result)
	err = render.ExportEpisode(t.Context(), s, dir, false, func(r render.Result) { results[r.Suffix] = r })
	if !errors.Is(err, os.ErrExist) || !errors.Is(results[".wav"].Err, os.ErrExist) || results[".flac"].Progress != 1 {
		t.Fatalf("expected just the WAV to fail, got %v, %v", err, results)
	}
	after, err := os.Stat(s.Tracks[0].File)
	if err != nil || !os.SameFile(before, after) {
		t.Fatal("export replaced a microphone recording")
	}
}
