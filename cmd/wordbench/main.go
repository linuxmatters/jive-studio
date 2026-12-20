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

const root = "renders/prepared"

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
	if len(args) < 3 || !slices.Contains([]string{"infer", "score", "pairs"}, args[0]) ||
		(args[1] != "dev" && args[1] != "test") {
		return fmt.Errorf("usage: wordbench infer|score|pairs dev|test MODEL [MODEL ...]")
	}
	data, err := os.ReadFile(root + "/worddata/manifest.json")
	if err != nil {
		return err
	}
	var clips []recording
	if err := json.Unmarshal(data, &clips); err != nil {
		return err
	}
	clips = slices.DeleteFunc(clips, func(c recording) bool { return c.Split != args[1] })
	if len(clips) == 0 {
		return fmt.Errorf("no %s recordings", args[1])
	}
	seen := map[string]bool{}
	for _, c := range clips {
		if seen[c.ID] || !filepath.IsLocal(c.ID) || filepath.Base(c.ID) != c.ID || c.ID == "." {
			return fmt.Errorf("invalid or repeated recording ID %q", c.ID)
		}
		seen[c.ID] = true
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer dir.Close()
	for _, id := range args[2:] {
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
	return score(dir, clips, args[2:], args[0] == "pairs")
}

func infer(dir *os.Root, id string, clips []recording) error {
	models := append(slices.Clone(transcription.Models), transcription.Model{
		ID: "whisper", Publisher: "OpenAI", Source: "https://huggingface.co/ggerganov/whisper.cpp",
		Revision: "5359861c739e955e79d9a303bcbc70fb988958b1", Licence: "MIT", Languages: []string{"en"},
		File: "ggml-small.en-q8_0.bin", Bytes: 264477561,
		SHA256: "67a179f608ea6114bd3fdb9060e762b588a3fb3bd00c4387971be4d177958067",
	})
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
	engine, err := transcription.Open(models[i], "models", threads)
	if err != nil {
		return err
	}
	defer engine.Close()
	fmt.Printf("%s backend=%s threads=%d load=%s\n", id, engine.Backend, threads, engine.LoadTime)
	var input, inference time.Duration
	for _, c := range clips {
		t, elapsed, err := engine.Transcribe(context.Background(), c.File, 0)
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
