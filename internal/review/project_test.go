package review

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/linuxmatters/jive-studio/internal/media"
)

func closeSession(t *testing.T, s *Session) {
	t.Helper()
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
}

func openProject(t *testing.T, path string) *Session {
	t.Helper()
	s, err := OpenProject(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func imported(language string, paths ...string) Import {
	in := Import{Language: language}
	for _, path := range paths {
		in.Recordings = append(in.Recordings, Recording{Path: path})
	}
	return in
}

func openSession(t *testing.T, root string, paths ...string) *Session {
	t.Helper()
	s, err := OpenSession(t.Context(), root, imported("en", paths...), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func preparedSession(t *testing.T) (*Session, string) {
	t.Helper()
	root, a, b := preparedRecordings(t)
	return openSession(t, root, a, b), root
}

func TestSoloRecordingNeedsNoSync(t *testing.T) {
	root, a, _ := recordings(t)
	s := openSession(t, root, a)
	path := filepath.Join(root, "solo.jive")
	if err := s.SaveProject(t.Context(), path); err != nil {
		t.Fatal(err)
	}
	closeSession(t, s)
	got := openProject(t, path)
	if !got.Synced() || slices.ContainsFunc(got.Markers, func(m Marker) bool { return m.Kind == SyncMarker }) {
		t.Fatal("a solo recording asked for a sync point")
	}
}

func decoded(t *testing.T, src media.Source) [][]float32 {
	t.Helper()
	audio, _, err := media.DecodeChannels(t.Context(), src)
	if err != nil {
		t.Fatal(err)
	}
	return audio
}

func musicClip(t *testing.T, path string, channels int) *Clip {
	t.Helper()
	pcm := make([]int32, 4801*channels)
	pcm[len(pcm)-1] = 77 << 8
	if err := media.EncodeChannels(t.Context(), path, pcm, 48000, channels); err != nil {
		t.Fatal(err)
	}
	c, err := OpenClip(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// A producer sends one file. Nothing else from their computer goes with it.
func TestProjectHoldsTheWholeEpisode(t *testing.T) {
	s, root := preparedSession(t)
	ctx := t.Context()
	var audio [][][]float32
	for _, track := range s.Tracks {
		audio = append(audio, decoded(t, track.Source()))
	}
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
	s.Publication = &Publication{Number: "98", Outputs: []string{".mp3"}}
	sting := musicClip(t, filepath.Join(root, "sting.flac"), 2)
	other := musicClip(t, filepath.Join(root, "other.wav"), 1)
	if sting.Rate != 48000 || sting.Frames != 4801 || sting.Cue != -1 || sting.VoiceEntry() != sting.Frames {
		t.Fatalf("lost the end of the native clip: %+v", sting)
	}
	sting.Cue = 3789
	s.Music = Music{Channels: 1, Intro: sting, Sting: sting, Outro: sting, Breaks: []Break{
		{Anchor: 89, Clip: other}, {Anchor: 89, Advert: true, Clip: other}, {Anchor: 57, Silent: true}, {Anchor: 2701},
	}}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	closeSession(t, s)
	cached := openSession(t, root, s.Tracks[0].File, s.Tracks[1].File)
	if !reflect.DeepEqual(cached.edits(), s.edits()) || !reflect.DeepEqual(cached.Markers, s.Markers) {
		t.Fatal("the preparation cache changed the edit")
	}
	s = cached
	if err := s.SaveProject(ctx, filepath.Join(root, "edit.jive")); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenProject(ctx, s.ProjectPath()); !errors.Is(err, errInUse) {
		t.Fatalf("a second Studio opened the project: %v", err)
	}
	closeSession(t, s)
	path := filepath.Join(t.TempDir(), "handover #1?.jive")
	if err := os.Rename(filepath.Join(root, "edit.jive"), path); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", "")

	got := openProject(t, path)
	if got.ProjectPath() != path || got.Title != s.Title || !reflect.DeepEqual(got.edits(), s.edits()) {
		t.Fatal("moving the project changed the edit")
	}
	for i, track := range got.Tracks {
		if !reflect.DeepEqual(track.Words, s.Tracks[i].Words) || track.Name != s.Tracks[i].Name || !slices.Equal(track.Sound.Levels, s.Tracks[i].Sound.Levels) {
			t.Fatal("moving the project changed the analysis")
		}
		if !reflect.DeepEqual(decoded(t, track.Source()), audio[i]) {
			t.Fatal("the project does not hold the original samples")
		}
	}
	for i, clip := range got.Music.Clips() {
		if want := s.Music.Clips()[i]; clip != nil && !reflect.DeepEqual(decoded(t, media.Memory{Data: clip.data}), decoded(t, media.Memory{Data: want.data})) {
			t.Fatal("the project does not hold the original clips")
		}
	}
	reused, err := ReuseMusic(ctx, path)
	if err != nil || !reflect.DeepEqual(reused, Music{Intro: sting, Sting: sting, Outro: sting}) {
		t.Fatalf("could not reuse just the roles and cues: %v", err)
	}
	// Remove the music, save, and undo. The clip must survive its last copy.
	music := got.Music
	got.Music, got.Cuts = Music{Channels: 1}, got.Cuts[1:]
	for range 2 {
		if err := got.Save(); err != nil {
			t.Fatal(err)
		}
		got.Music = music
	}
	closeSession(t, got)
	after := openProject(t, path)
	if !slices.Equal(after.Cuts, s.Cuts[1:]) || !slices.Equal(after.Corrections, s.Corrections) || !reflect.DeepEqual(after.Music, s.Music) {
		t.Fatal("restoring the cut and the music changed the rest of the edit")
	}
	if files, err := os.ReadDir(filepath.Dir(path)); err != nil || len(files) != 1 {
		t.Fatalf("expected only the project: %v, %v", files, err)
	}
}

// SaveUntilKilled is the body of the child process in the next test.
func saveUntilKilled(path string) error {
	s, err := OpenProject(context.Background(), path)
	if err != nil {
		return err
	}
	for n := len(s.Cuts) + 1; ; n++ {
		s.Cuts = slices.Repeat([]Cut{{StartFrame: n, EndFrame: n + 1}}, n)
		if err := s.Save(); err != nil {
			return err
		}
		fmt.Println(n)
	}
}

func TestInterruptedSaveKeepsAWholeEdit(t *testing.T) {
	s, root := preparedSession(t)
	path := filepath.Join(root, "edit.jive")
	if err := s.SaveProject(t.Context(), path); err != nil {
		t.Fatal(err)
	}
	closeSession(t, s)
	for round := range 12 {
		// #nosec G204 G702 -- The test runs itself.
		cmd := exec.CommandContext(t.Context(), os.Args[0])
		cmd.Env = append(os.Environ(), "STUDIO_TEST_SAVE="+path)
		var problem bytes.Buffer
		cmd.Stderr = &problem
		out, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		// Stop at a different point in a later save each time.
		var reported []byte
		block := make([]byte, 1+round)
		for bytes.Count(reported, []byte("\n")) < 5 {
			n, err := out.Read(block)
			reported = append(reported, block[:n]...)
			if err != nil {
				t.Fatalf("the child stopped early: %v %s", err, problem.String())
			}
		}
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		lines := strings.Fields(string(reported[:bytes.LastIndexByte(reported, '\n')]))
		last, err := strconv.Atoi(lines[len(lines)-1])
		if err != nil {
			t.Fatal(err)
		}
		got := openProject(t, path)
		if n := len(got.Cuts); n < last || got.Cuts[0].StartFrame != n || got.Cuts[n-1].StartFrame != n {
			t.Fatalf("lost save %d or kept part of one: %d cuts", last, n)
		}
		closeSession(t, got)
	}
	// A save that stops before it changes the project can leave a journal that
	// SQLite ignores. The next save that changes something removes it.
	got := openProject(t, path)
	got.Cuts = nil
	if err := got.Save(); err != nil {
		t.Fatal(err)
	}
	closeSession(t, got)
	if left, err := filepath.Glob(path + "-*"); err != nil || len(left) != 0 {
		t.Fatalf("left companion files: %v, %v", left, err)
	}
}

// WriteWAV covers sample formats that Studio reads but never writes.
func writeWAV(t *testing.T, path string, samples any, format, bits uint16) {
	t.Helper()
	var body, file bytes.Buffer
	if err := binary.Write(&body, binary.LittleEndian, samples); err != nil {
		t.Fatal(err)
	}
	const rate = 44100
	file.WriteString("RIFF")
	size := uint32(body.Len()) // #nosec G115 -- A few thousand samples.
	for _, v := range []any{
		36 + size, []byte("WAVEfmt "), uint32(16), format, uint16(1), uint32(rate),
		rate * uint32(bits) / 8, bits / 8, bits, []byte("data"), size, body.Bytes(),
	} {
		if err := binary.Write(&file, binary.LittleEndian, v); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(path, file.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestWAVBecomesFLACWithoutLoss(t *testing.T) {
	dir := t.TempDir()
	short, deep := filepath.Join(dir, "short.wav"), filepath.Join(dir, "deep.wav")
	pcm16, pcm24 := make([]int16, 5000), make([]int32, 5000)
	for i := range pcm16 {
		pcm16[i], pcm24[i] = int16(i*13-32768), int32(i*3355-1<<23)<<8
	}
	writeWAV(t, short, pcm16, 1, 16)
	if err := media.Encode(t.Context(), deep, pcm24, 44100); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{short, deep} {
		data, clipped, err := toFLAC(t.Context(), media.File(path))
		if err != nil || clipped {
			t.Fatalf("%s: clipped %t, %v", path, clipped, err)
		}
		if !bytes.HasPrefix(data, []byte("fLaC")) || !reflect.DeepEqual(decoded(t, media.Memory{Data: data}), decoded(t, media.File(path))) {
			t.Fatalf("%s: samples changed", path)
		}
	}

	// Floating point has room above full scale and below 24-bit steps.
	float := filepath.Join(dir, "float.wav")
	writeWAV(t, float, []float32{0.5, -1, 1, math.Pi / 100, 1.5, -2}, 3, 32)
	data, clipped, err := toFLAC(t.Context(), media.File(float))
	if err != nil || !clipped {
		t.Fatalf("did not report the clipped peaks: %v", err)
	}
	const top = float32(1<<23-1) / (1 << 23)
	got := decoded(t, media.Memory{Data: data})[0]
	for i, want := range []float32{0.5, -1, top, math.Pi / 100, top, -1} {
		if d := got[i] - want; d < -1.0/(1<<23) || d > 1.0/(1<<23) {
			t.Errorf("sample %d: got %g, want %g", i, got[i], want)
		}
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

func TestFailedSaveKeepsLastProject(t *testing.T) {
	s, root := preparedSession(t)
	ctx := t.Context()
	other := filepath.Join(root, "other.jive")
	if err := os.Link(s.Tracks[0].File, other); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveProject(ctx, other); !errors.Is(err, os.ErrExist) || s.ProjectPath() != "" {
		t.Fatalf("saved over a recording or switched project after a failed save: %v", err)
	}
	if _, err := OpenProject(ctx, other); err == nil || !strings.Contains(err.Error(), "is not a project") {
		t.Fatalf("opened a recording as a project: %v", err)
	}
	path := filepath.Join(root, "edit.jive")
	if err := s.SaveProject(ctx, path); err != nil {
		t.Fatal(err)
	}
	s.Cuts = []Cut{{EndFrame: 50, MuteTrack: 3}}
	if err := s.Save(); err == nil {
		t.Fatal("saved a mute for a missing microphone")
	}
	closeSession(t, s)
	got := openProject(t, path)
	if len(got.Cuts) != 0 {
		t.Fatal("lost the last valid save")
	}
	// A synced folder can put another copy in place of the open project.
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// #nosec G703 -- The path is inside the test's temporary directory.
	if err := os.WriteFile(path+".new", data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path+".new", path); err != nil {
		t.Fatal(err)
	}
	if err := got.Save(); err == nil {
		t.Fatal("saved into a file that is no longer the project")
	}
}

func TestProjectRejectsReplacedAudio(t *testing.T) {
	s, root := preparedSession(t)
	path := filepath.Join(root, "edit.jive")
	if err := s.SaveProject(t.Context(), path); err != nil {
		t.Fatal(err)
	}
	if _, err := s.store.db.ExecContext(t.Context(), "UPDATE assets SET data = zeroblob(length(data))"); err != nil {
		t.Fatal(err)
	}
	closeSession(t, s)
	if _, err := OpenProject(t.Context(), path); err == nil {
		t.Fatal("attached saved timings to other audio")
	}
}
