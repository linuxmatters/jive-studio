package render_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/render"
)

func TestLocatingMP3NeverAuthorisesReplacement(t *testing.T) {
	s, dir := exportSession(t, ".mp3")
	if err := render.ExportEpisode(t.Context(), s, dir, false, func(render.Result) {}); err != nil {
		t.Fatal(err)
	}
	source := render.ResolveMP3(s, dir)
	if !source.Verified || source.Measurement.Bytes <= 0 {
		t.Fatalf("no verified measurement: %+v", source)
	}
	s.Publication.MP3 = source.Measurement
	path := filepath.Join(dir, source.Name)
	// A second computer has the same named file and no local receipts.
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if got := render.ResolveMP3(s, dir); got.Verified || got.Measurement != source.Measurement {
		t.Fatalf("lost or trusted portable measurements: %+v", got)
	}
	if _, err := render.MeasureMP3(t.Context(), s, s.Tracks[0].File); err == nil {
		t.Fatal("accepted a recording in a different audio format")
	}
	m, err := render.MeasureMP3(t.Context(), s, path)
	if err != nil || m.Bytes != source.Measurement.Bytes || m.Duration != source.Measurement.Duration {
		t.Fatalf("wrong selected measurements: %+v, %v", m, err)
	}
	s.Publication.MP3 = m
	if got := render.ResolveMP3(s, dir); got.Verified || got.Measurement != m {
		t.Fatalf("lost or trusted selected file: %+v", got)
	}
	if files, err := render.ExportedFiles(s, dir); err != nil || len(files) != 0 {
		t.Fatalf("measurement authorised replacement: %v, %v", files, err)
	}
	if err := os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	if got := render.ResolveMP3(s, dir); got.Measurement.Bytes != 0 {
		t.Fatal("used a missing selection")
	}
}
