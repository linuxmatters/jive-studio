package render_test

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
	"golang.org/x/sys/unix"
)

func exportDestination(t *testing.T) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func exportSession(t *testing.T, outputs ...string) (*review.Session, string) {
	t.Helper()
	s := recordings(t, t.TempDir(), 44100, 44100, make([]int32, 4410), make([]int32, 4410))
	s.Publication = &review.Publication{Show: "Trial", Outputs: outputs}
	return s, exportDestination(t)
}

func TestDeleteRechecksOwnershipAndInputs(t *testing.T) {
	s, dir := exportSession(t, ".wav", ".md")
	if err := render.ExportEpisode(t.Context(), s, dir, false, func(render.Result) {}); err != nil {
		t.Fatal(err)
	}
	files, err := render.ExportedFiles(s, render.Destination(s))
	if err != nil || len(files) != 2 {
		t.Fatalf("could not rediscover exports: %v %v", files, err)
	}
	wav, md := files[0], files[1]
	info, err := os.Stat(wav.Path)
	if err != nil || info.Size() != wav.Bytes || !info.ModTime().Equal(wav.Modified) {
		t.Fatalf("wrong file details: %v %v", wav, err)
	}
	alias := filepath.Join(dir, "clip.wav")
	if err := os.Symlink(wav.Path, alias); err != nil {
		t.Fatal(err)
	}
	s.Music.Breaks = []review.Break{{Clip: &review.Clip{File: alias}}}
	if render.DeleteExport(s, wav) == nil {
		t.Fatal("deleted an assigned clip")
	}
	s.Music.Breaks = nil
	f, err := os.Open(wav.Path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "linux" && render.DeleteExport(s, wav) == nil {
		t.Fatal("deleted an export open for playback without an advisory lock")
	}
	if err := unix.Flock(int(f.Fd()), unix.LOCK_SH); err != nil {
		t.Fatal(err)
	}
	if render.DeleteExport(s, wav) == nil {
		t.Fatal("deleted an export in use")
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := render.DeleteExport(s, md); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(md.Path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("confirmed file was not removed: %v", err)
	}
	if err := os.Rename(wav.Path, md.Path); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(s.Tracks[0].File, wav.Path); err != nil {
		t.Fatal(err)
	}
	if render.DeleteExport(s, wav) == nil {
		t.Fatal("deleted a link to a recording in place of the confirmed export")
	}
	if _, err := os.Lstat(wav.Path); err != nil {
		t.Fatal(err)
	}
	if files, err := render.ExportedFiles(s, dir); err != nil || len(files) != 0 {
		t.Fatalf("stale receipt authorised a different file: %v %v", files, err)
	}
}

func TestMP3MeasurementRejectsSubstitutedFile(t *testing.T) {
	s, dir := exportSession(t, ".mp3")
	if err := render.ExportEpisode(t.Context(), s, dir, false, func(render.Result) {}); err != nil {
		t.Fatal(err)
	}
	path := render.RecordedMP3(s)
	f, ok := render.VerifiedMP3(s, path)
	if !ok {
		t.Fatal("new MP3 has no receipt")
	}
	if err := os.Rename(path, path+".original"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, f.Bytes), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, f.Modified, f.Modified); err != nil {
		t.Fatal(err)
	}
	if _, ok := render.VerifiedMP3(s, path); ok {
		t.Fatal("different file inherited the measurements")
	}
}

func TestReplacementFailurePreservesPreviousFile(t *testing.T) {
	s, dir := exportSession(t, ".mp3")
	if err := render.ExportEpisode(t.Context(), s, dir, false, func(render.Result) {}); err != nil {
		t.Fatal(err)
	}
	files, err := render.ExportedFiles(s, dir)
	if err != nil || len(files) != 1 || files[0].Duration <= 0 {
		t.Fatalf("missing MP3 measurements: %v %v", files, err)
	}
	// A NUL cannot be represented in a muxer tag. Only the compressed
	// output uses this field. The lossless output must still succeed.
	s.Publication.Title = "invalid\x00title"
	s.Publication.Outputs = append(s.Publication.Outputs, ".wav")
	plan, err := render.Preflight(s, dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", "")
	results := make(map[string]render.Result)
	err = plan.Export(t.Context(), s, false, render.Replace, func(r render.Result) { results[r.Suffix] = r })
	if err == nil || results[".mp3"].Err == nil || results[".wav"].Progress != 1 {
		t.Fatalf("wanted only MP3 encode to fail: %v %v", err, results)
	}
	after, err := render.ExportedFiles(s, dir)
	if err != nil || len(after) != 2 || after[0] != files[0] {
		t.Fatalf("lost previous MP3 after failed encode: %v %v", after, err)
	}
}

func TestReplacementDoesNotInheritConsentAfterMixing(t *testing.T) {
	s, dir := exportSession(t, ".md", ".wav")
	if err := render.ExportEpisode(t.Context(), s, dir, false, func(render.Result) {}); err != nil {
		t.Fatal(err)
	}
	s.Publication.Outputs = append(s.Publication.Outputs, ".flac")
	plan, err := render.Preflight(s, dir)
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(dir, s.Publication.Base())
	results := make(map[string]render.Result)
	err = plan.Export(t.Context(), s, false, render.Replace, func(r render.Result) {
		results[r.Suffix] = r
		if r.Suffix == "" && r.Progress == 1 {
			for _, ext := range []string{".md", ".flac"} {
				if err := os.WriteFile(base+ext, []byte("unrelated"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
		}
	})
	if err == nil || !results[".wav"].Replaced {
		t.Fatalf("wanted only WAV replacement to succeed: %v %v", results, err)
	}
	for _, ext := range []string{".md", ".flac"} {
		if data, err := os.ReadFile(base + ext); err != nil || string(data) != "unrelated" || results[ext].Err == nil {
			t.Fatalf("overwrote %s without consent: %v %v", ext, results[ext], err)
		}
	}
}

func TestExportRejectsSwappedParent(t *testing.T) {
	s, parent := exportSession(t, ".wav")
	dir := filepath.Join(parent, "outputs")
	if err := render.ExportEpisode(t.Context(), s, dir, false, func(render.Result) {}); err != nil {
		t.Fatal(err)
	}
	s.Publication.Outputs = append(s.Publication.Outputs, ".md")
	plan, err := render.Preflight(s, dir)
	if err != nil {
		t.Fatal(err)
	}
	original := parent + ".original"
	if err := os.Rename(parent, original); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(original, parent); err != nil {
		t.Fatal(err)
	}
	if err := plan.Export(t.Context(), s, false, render.Replace, func(render.Result) {}); err == nil {
		t.Fatal("replaced through a symlink to the same folder")
	}
	if err := render.DeleteExport(s, plan.Collisions[0]); err == nil {
		t.Fatal("deleted through a symlink to the same folder")
	}
	if err := os.Remove(parent); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := plan.Export(t.Context(), s, false, render.SkipExisting, func(render.Result) {}); err == nil {
		t.Fatal("published into a different folder at the same path")
	}
}
