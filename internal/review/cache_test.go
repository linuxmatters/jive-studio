package review

import (
	"os"
	"path/filepath"
	"testing"
)

func preparedRecordings(t *testing.T) (root, a, b string) {
	t.Helper()
	root = t.TempDir()
	write := func(name, data string, mode os.FileMode) string {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), mode); err != nil {
			t.Fatal(err)
		}
		return path
	}
	t.Setenv("PATH", root+":"+os.Getenv("PATH"))
	write("ffmpeg", "#!/bin/sh\nhead -c 88200 /dev/zero\n", 0o700)
	script := write("experiments/transcription/prepare.sh", `
for i in 0 1; do
    printf '{"Track":"mic.wav","DurationMS":1000,"Words":[{"Text":"%d","StartMS":20,"EndMS":100}]}' "$i" > "$1/$i.json"
done
`, 0o600)
	a = write("a/mic.wav", "first", 0o600)
	b = write("b/mic.wav", "other", 0o600)
	if _, err := OpenSession(t.Context(), root, []string{a, b}, nil); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(script); err != nil {
		t.Fatal(err)
	}
	return root, a, b
}

func TestSessionRejectsReplacedRecording(t *testing.T) {
	root, a, b := preparedRecordings(t)
	s, err := OpenSession(t.Context(), root, []string{b, a}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if s.Tracks[0].File != a || s.Tracks[0].Words[0].Text != "0" || s.Tracks[1].Words[0].Text != "1" {
		t.Fatal("recordings with the same basename lost their transcripts")
	}
	if err := os.WriteFile(a, []byte("later"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.CheckRecordings(t.Context()); err == nil {
		t.Fatal("returned stale words after a recording changed while loading")
	}
	if _, err := OpenSession(t.Context(), root, []string{a, b}, nil); err == nil {
		t.Fatal("reused timings after a same-length replacement without a recogniser")
	}
}

func TestSavedCutStaysOnUnchangedMicrophone(t *testing.T) {
	root, a, b := preparedRecordings(t)
	open := func() *Session {
		t.Helper()
		s, err := OpenSession(t.Context(), root, []string{b, a}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	s := open()
	for i, ms := range []int64{300, 100} {
		next, err := s.WithCue(i, &ms)
		if err != nil {
			t.Fatal(err)
		}
		s = next
	}
	s.Cuts = []Cut{{StartMS: 50, EndMS: 250}}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	s, err := open().WithCue(0, new(int64(500)))
	if err != nil {
		t.Fatal(err)
	}
	offset := s.OriginMS - s.Tracks[1].OffsetMS
	if len(s.Cuts) != 1 || s.Cuts[0].StartMS+offset != 150 || s.Cuts[0].EndMS+offset != 350 {
		t.Fatal("reopening and correcting the first mic lost or moved the cut on the second")
	}
}

func TestProgrammeStaysRelativeToSync(t *testing.T) {
	s := &Session{Episode: Episode{Tracks: []Track{
		{Sound: Sound{DurationMS: 20000}}, {Sound: Sound{DurationMS: 20000}},
	}}, Cues: make([]*int64, 2)}
	set := func(mic int, cue *int64) {
		t.Helper()
		next, err := s.WithCue(mic, cue)
		if err != nil {
			t.Fatal(err)
		}
		s = next
	}
	set(0, new(int64(8000)))
	set(1, new(int64(4000)))
	s.StartMS, s.EndMS = new(int64(10000)), new(int64(12000))
	set(0, nil)
	set(0, new(int64(5000)))
	if *s.StartMS-s.Tracks[1].OffsetMS != 6000 || *s.EndMS-s.Tracks[1].OffsetMS != 8000 {
		t.Fatal("changing the first cue moved the programme on the unchanged microphone")
	}
}
