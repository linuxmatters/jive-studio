//go:build crispasr && cgo

package transcription

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/linuxmatters/jive-studio/internal/language"
)

// RunWorker handles only the private desktop protocol.
func RunWorker(args []string) error {
	if err := CheckCPU(); err != nil {
		return err
	}
	switch {
	case len(args) == 1 && args[0] == "check":
		fmt.Println(RuntimeVersion())
		return nil
	case len(args) == 1 && args[0] == "gpu":
		fmt.Println(ProbeGPU())
		return nil
	case len(args) >= 5 && args[0] == "prepare":
		for _, model := range DesktopModels {
			if model.ID == args[1] {
				return Prepare(context.Background(), model, args[2], args[3], args[4:])
			}
		}
	}
	return errors.New("invalid transcription request")
}

// Prepare writes indexed transcripts for Studio's preparation protocol.
func Prepare(ctx context.Context, model Model, code, dir string, paths []string) error {
	if !slices.Contains(model.Languages, code) {
		return fmt.Errorf("%s does not support the language %q", model.ID, code)
	}
	start := time.Now()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	out := json.NewEncoder(os.Stdout)
	engine, err := Open(model, threads, func(stage Stage) { _ = out.Encode(Progress{Stage: stage}) })
	if err != nil {
		return err
	}
	defer engine.Close()
	_ = out.Encode(Progress{Stage: Transcribing})
	log := os.Stderr
	fmt.Fprintf(log, "%s backend=%s threads=%d load=%s\n", model.ID, engine.Backend, threads, engine.LoadTime)
	var input, inference time.Duration
	var device string
	for i, path := range paths {
		t, elapsed, err := engine.Transcribe(ctx, path, code, 0, func(done float64, words []Word) {
			heard := make([]string, len(words))
			for j, w := range words {
				heard[j] = strings.TrimSpace(w.Text)
			}
			_ = out.Encode(Progress{Track: i, Done: done, Heard: language.Join(code, heard)})
		})
		if err != nil {
			return err
		}
		device = "CPU"
		if runtime.GOOS == "darwin" {
			if gpu := metalDevice(model.Bytes); gpu != "" {
				device = gpu + " via Metal"
			}
		}
		if gpu := os.Getenv("JIVE_STUDIO_ASR_GPU"); gpu != "" {
			device = gpu + " via Vulkan (GPU compute unconfirmed)"
			if reportDevice(log) {
				device = gpu + " via Vulkan (GPU compute confirmed)"
			}
		}
		t.Preparation = Preparation{
			Model: model.ID, Revision: model.Revision, Language: code,
			Runtime: RuntimeVersion(), Device: device, Rules: Rules,
		}
		data, err := json.Marshal(t)
		if err != nil {
			return err
		}
		name := fmt.Sprintf("%d.json", i)
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			return err
		}
		input += time.Duration(t.DurationMS) * time.Millisecond
		inference += elapsed
		fmt.Fprintf(log, "%s words=%d inference=%s\n", t.Track, len(t.Words), elapsed)
	}
	fmt.Fprintf(log, "input=%s inference=%s total=%s\n", input, inference, time.Since(start))
	fmt.Fprintf(log, Summary+"%s, inference %s, total %s\n", device,
		inference.Round(time.Millisecond), time.Since(start).Round(time.Millisecond))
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
