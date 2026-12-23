package render_test

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	ff "github.com/linuxmatters/ffmpeg-statigo"
	"github.com/linuxmatters/ffmpeg-statigo/av"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
)

// Write one packet of silence with a native FLAC comment or WAV INFO date.
func datedRecording(t *testing.T, path, date string) {
	t.Helper()
	source := filepath.Join(t.TempDir(), filepath.Base(path))
	if err := media.Encode(t.Context(), source, make([]int32, 4410), 44100); err != nil {
		t.Fatal(err)
	}
	in, err := av.Open("file:" + source)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := av.CreateOutput("file:" + path)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	stream := ff.AVFormatNewStream(out.Raw(), nil)
	if _, err := ff.AVCodecParametersCopy(stream.Codecpar(), in.Streams().Get(0).Codecpar()); err != nil {
		t.Fatal(err)
	}
	var tags *ff.AVDictionary
	if err := media.SetTag(&tags, "date", date); err != nil {
		t.Fatal(err)
	}
	out.Raw().SetMetadata(tags)
	packet := ff.AVPacketAlloc()
	defer ff.AVPacketFree(&packet)
	if err := in.ReadPacket(packet); err != nil {
		t.Fatal(err)
	}
	if err := out.WriteHeader(); err != nil {
		t.Fatal(err)
	}
	if err := out.WritePacket(packet); err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(out.WriteTrailer(), out.Close()); err != nil {
		t.Fatal(err)
	}
}

func TestRecordingDateUsesSourceEvidence(t *testing.T) {
	dir := t.TempDir()
	s := &review.Session{}
	if render.Details(s).Date != "" {
		t.Fatal("used the import date without a source")
	}
	for i, name := range []string{"first.flac", "second.wav"} {
		path := filepath.Join(dir, name)
		datedRecording(t, path, []string{"2025-04-11T23:30:00-07:00", "2025-04-12"}[i])
		s.Tracks = append(s.Tracks, review.Track{File: path})
		p := render.Details(s)
		if i == 0 && p.Date != "2025-04-11" {
			t.Fatalf("lost the recorded calendar day: %q", p.Date)
		}
		if i == 1 && (p.Date != "" || !reflect.DeepEqual(p.RecordingDates, []string{"2025-04-11", "2025-04-12"})) {
			t.Fatalf("did not surface conflicting tags: %+v", p)
		}
	}
}

// The new producer's filenames must not override a confirmed show choice.
func TestPublicationFollowsProjectNotRecordingNames(t *testing.T) {
	dir := t.TempDir()
	s := recordings(t, dir, 44100, 44100, make([]int32, 4410), make([]int32, 4410))
	if len(render.Metadata(render.Details(s)).Artwork) != 0 {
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
	day := time.Date(2025, 3, 2, 12, 0, 0, 0, time.Local)
	for _, track := range s.Tracks {
		if err := os.Chtimes(track.File, day, day); err != nil {
			t.Fatal(err)
		}
	}
	p := render.Details(s)
	if p.Date != "2025-03-02" {
		t.Fatal("lost the source file date")
	}
	if p.Number != "98" || p.Show != "" || len(render.Metadata(p).Artwork) != 0 {
		t.Fatal("matching recordings must only suggest the number and profile")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	var art bytes.Buffer
	if err := png.Encode(&art, image.NewRGBA(image.Rect(0, 0, 32, 32))); err != nil {
		t.Fatal(err)
	}
	show, err := profile.Save(t.Context(), profile.Settings{Name: "Garden Chat", Prefix: "GC", Cover: art.Bytes()})
	if err != nil {
		t.Fatal(err)
	}
	p.Show = "Garden Chat"
	if len(render.Metadata(p).Artwork) != 0 {
		t.Fatal("typed name activated branding")
	}
	config, home := os.Getenv("XDG_CONFIG_HOME"), os.Getenv("HOME")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	p.Profile = show.Ref
	if _, err := render.Thumbnail(p); err == nil {
		t.Fatal("another presenter's profile activated branding")
	}
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("HOME", home)
	if p.Base() != "GC98" || len(render.Metadata(p).Artwork) == 0 {
		t.Fatal("profile did not select the artwork and naming")
	}
	p.Profile = profile.Ref{}
	if p.Base() == "GC98" || len(render.Metadata(p).Artwork) != 0 {
		t.Fatal("typed show name selected a profile")
	}
	p.Show, p.Number, p.Title = "Other", "5", "An episode"
	p.Date = "2025-02-26"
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
	if !reflect.DeepEqual(got, p) || got.Base() != "Other-5" || len(render.Metadata(got).Artwork) != 0 || opened.Music.OutputChannels() != 2 {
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
