//go:build crispasr && cgo

// Command wordbench compares local recognisers on the same labelled recordings.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/linuxmatters/jive-studio/internal/transcription"
)

type recording struct {
	ID, Dialogue, Split, File string
	Words                     []reference
}

type reference struct {
	Text   string
	Filler bool
	Start  int64 `json:"start_ms"`
	End    int64 `json:"end_ms"`
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) < 4 || !slices.Contains([]string{"infer", "score", "pairs"}, args[0]) ||
		(args[2] != "dev" && args[2] != "test") {
		return fmt.Errorf("usage: wordbench infer|score|pairs DIRECTORY dev|test MODEL [MODEL ...]")
	}
	dir, err := os.OpenRoot(args[1])
	if err != nil {
		return err
	}
	defer dir.Close()
	data, err := dir.ReadFile("worddata/manifest.json")
	if err != nil {
		return err
	}
	var clips []recording
	if err := json.Unmarshal(data, &clips); err != nil {
		return err
	}
	clips = slices.DeleteFunc(clips, func(c recording) bool { return c.Split != args[2] })
	if len(clips) == 0 {
		return fmt.Errorf("no %s recordings", args[2])
	}
	seen := map[string]bool{}
	for i, c := range clips {
		if seen[c.ID] || !filepath.IsLocal(c.ID) || filepath.Base(c.ID) != c.ID || c.ID == "." {
			return fmt.Errorf("invalid or repeated recording ID %q", c.ID)
		}
		seen[c.ID] = true
		// The checksummed manifests include the original study directory.
		clips[i].File = filepath.Join(args[1], "worddata", filepath.Base(c.File))
	}
	for _, id := range args[3:] {
		if !filepath.IsLocal(id) || filepath.Base(id) != id || id == "." {
			return fmt.Errorf("invalid model ID %q", id)
		}
		if args[0] == "infer" {
			if err := infer(dir, id, clips); err != nil {
				return err
			}
		}
	}
	if args[0] == "infer" {
		return nil
	}
	return score(dir, clips, args[3:], args[0] == "pairs")
}

func infer(dir *os.Root, id string, clips []recording) error {
	models := transcription.DesktopModels[:]
	i := slices.IndexFunc(models, func(m transcription.Model) bool { return m.ID == id })
	if i < 0 {
		return fmt.Errorf("unknown recogniser %q", id)
	}
	dest := filepath.Join("hypotheses", id)
	if err := dir.MkdirAll(dest, 0o700); err != nil {
		return err
	}
	const threads = 8
	start := time.Now()
	engine, err := transcription.Open(models[i], threads, func(transcription.Stage) {})
	if err != nil {
		return err
	}
	defer engine.Close()
	fmt.Printf("%s backend=%s threads=%d load=%s\n", id, engine.Backend, threads, engine.LoadTime)
	var input, inference time.Duration
	for _, c := range clips {
		t, elapsed, err := engine.Transcribe(context.Background(), c.File, "en", 0, func(float64, []transcription.Word) {})
		if err != nil {
			return err
		}
		out, err := dir.OpenFile(filepath.Join(dest, c.ID+".json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return err
		}
		err = json.NewEncoder(out).Encode(t)
		if closeErr := out.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return err
		}
		input += time.Duration(t.DurationMS) * time.Millisecond
		inference += elapsed
		fmt.Printf("%s %s inference=%s\n", id, c.ID, elapsed)
	}
	fmt.Printf("%s input=%s inference=%s total=%s\n", id, input, inference, time.Since(start))
	return nil
}
