//go:build crispasr && cgo

// Command transcribe compares local transcription models without running the GUI.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/linuxmatters/jive-studio/internal/transcription"
)

func main() {
	limit := flag.Duration("limit", 0, "transcribe the first part of each track, e.g. 6m")
	flag.Parse()
	if err := run(context.Background(), flag.Args(), *limit); err != nil {
		fmt.Fprintln(os.Stderr, err)
		if errors.Is(err, transcription.ErrModelRequired) {
			os.Exit(3)
		}
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, limit time.Duration) error {
	if len(args) == 1 && (args[0] == "gpu" || args[0] == "check") {
		return transcription.RunWorker(args)
	}
	if len(args) == 1 && args[0] == "fetch" {
		dir, err := transcription.ModelDir()
		if err != nil {
			return err
		}
		for _, m := range transcription.Models {
			if err := m.Fetch(ctx, dir); err != nil {
				return err
			}
			fmt.Println(m.ID, "verified", m.SHA256)
		}
		return nil
	}
	const usage = "usage: transcribe fetch | [-limit 6m] MODEL|review|prepare MODEL OUTPUT TRACK [TRACK ...] | windows nano|cohere OUTPUT | score CPU_FULL OUTPUT"
	if len(args) < 3 || limit < 0 {
		return fmt.Errorf("%s", usage)
	}
	if args[0] == "windows" || args[0] == "score" {
		if len(args) != 3 || limit != 0 {
			return fmt.Errorf("%s", usage)
		}
		clips, answers, tail, err := loadPack()
		if err != nil {
			return err
		}
		if args[0] == "windows" {
			return windows(ctx, args[1], args[2], clips)
		}
		return score(args[1], args[2], clips, answers, tail)
	}
	id, dir, paths := args[0], args[1], args[2:]
	if id == "review" {
		return compare(dir, paths)
	}
	indexed := id == "prepare"
	if indexed {
		if len(args) < 4 || args[1] != "cohere" && args[1] != "nano" {
			return fmt.Errorf("%s", usage)
		}
		id, dir, paths = args[1], args[2], args[3:]
	}
	for _, m := range transcription.Models {
		if m.ID == id {
			return transcription.Prepare(ctx, m, dir, paths, limit, indexed)
		}
	}
	return fmt.Errorf("unknown model %q", id)
}

func compare(dir string, paths []string) error {
	for _, path := range paths {
		prefix := filepath.Join(dir, filepath.Base(path))
		var tracks []transcription.Transcript
		for _, m := range transcription.Models {
			data, err := os.ReadFile(prefix + "." + m.ID + ".json")
			if os.IsNotExist(err) && len(tracks) == 2 {
				break
			}
			if err != nil {
				return err
			}
			var t transcription.Transcript
			if err := json.Unmarshal(data, &t); err != nil {
				return err
			}
			tracks = append(tracks, t)
		}
		var out bytes.Buffer
		fmt.Println(filepath.Base(path))
		if err := review(&out, tracks); err != nil {
			return err
		}
		if err := os.WriteFile(prefix+".review.csv", out.Bytes(), 0o600); err != nil {
			return err
		}
	}
	return nil
}
