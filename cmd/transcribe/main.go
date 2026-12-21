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
	"runtime"
	"strings"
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
	if len(args) == 1 && args[0] == "check" {
		fmt.Println(transcription.RuntimeVersion())
		return nil
	}
	if len(args) == 1 && args[0] == "fetch" {
		for _, m := range transcription.Models {
			if err := m.Fetch(ctx, "models"); err != nil {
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
			return prepare(ctx, m, dir, paths, limit, indexed)
		}
	}
	return fmt.Errorf("unknown model %q", id)
}

func prepare(ctx context.Context, model transcription.Model, dir string, paths []string, limit time.Duration, indexed bool) error {
	const threads = 8
	start := time.Now()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	engine, err := transcription.Open(model, "models", threads)
	if err != nil {
		return err
	}
	defer engine.Close()
	log := os.Stdout
	if indexed {
		log = os.Stderr
	}
	fmt.Fprintf(log, "%s backend=%s threads=%d load=%s\n", model.ID, engine.Backend, threads, engine.LoadTime)
	var input, inference time.Duration
	var device string
	for i, path := range paths {
		t, elapsed, err := engine.Transcribe(ctx, path, limit)
		if err != nil {
			return err
		}
		if indexed {
			device = "CPU"
			if runtime.GOOS == "darwin" {
				device = "Apple silicon (Metal compute unconfirmed)"
			}
			if gpu := os.Getenv("JIVE_STUDIO_ASR_GPU"); gpu != "" {
				device = gpu + " via Vulkan (GPU compute unconfirmed)"
				if reportDevice(log) {
					device = gpu + " via Vulkan (GPU compute confirmed)"
				}
			}
			t.Preparation = transcription.Preparation{
				Model: model.ID, Revision: model.Revision, Language: "en",
				Runtime: transcription.RuntimeVersion(), Device: device,
			}
		}
		data, err := json.Marshal(t)
		if err != nil {
			return err
		}
		name := t.Track + "." + model.ID + ".json"
		if indexed {
			name = fmt.Sprintf("%d.json", i)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			return err
		}
		if indexed {
			fmt.Println(i)
		}
		input += time.Duration(t.DurationMS) * time.Millisecond
		inference += elapsed
		fmt.Fprintf(log, "%s words=%d inference=%s\n", t.Track, len(t.Words), elapsed)
	}
	fmt.Fprintf(log, "input=%s inference=%s total=%s\n", input, inference, time.Since(start))
	if indexed {
		fmt.Fprintf(log, "Transcription: %s, inference %s, total %s\n", device,
			inference.Round(time.Millisecond), time.Since(start).Round(time.Millisecond))
	} else {
		reportDevice(log)
	}
	return nil
}

// On Linux, report the process high-water mark and actual GPU work before
// closing the device. A Vulkan loader alone is not evidence of acceleration.
func reportDevice(log *os.File) bool {
	computed := false
	files, _ := filepath.Glob("/proc/self/fdinfo/*")
	for _, path := range append(files, "/proc/self/status") {
		data, _ := os.ReadFile(path)
		for line := range strings.SplitSeq(string(data), "\n") {
			if strings.HasPrefix(line, "VmHWM:") || strings.HasPrefix(line, "drm-engine-") ||
				strings.HasPrefix(line, "drm-pdev:") || strings.HasPrefix(line, "drm-driver:") {
				fmt.Fprintln(log, line)
				if strings.HasPrefix(line, "drm-engine-compute:") {
					var ns uint64
					if _, err := fmt.Sscanf(line, "drm-engine-compute: %d ns", &ns); err == nil && ns > 0 {
						computed = true
					}
				}
			}
		}
	}
	return computed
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
