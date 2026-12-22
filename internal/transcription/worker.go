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
	"strings"
	"time"
)

// RunWorker handles only the private desktop protocol.
func RunWorker(args []string) error {
	if err := checkCPU(); err != nil {
		return err
	}
	switch {
	case len(args) == 1 && args[0] == "check":
		fmt.Println(RuntimeVersion())
		return nil
	case len(args) == 1 && args[0] == "gpu":
		fmt.Println(ProbeGPU())
		return nil
	case len(args) >= 4 && args[0] == "prepare":
		for _, model := range DesktopModels {
			if model.ID == args[1] {
				models := filepath.Join(os.Getenv("JIVE_STUDIO_ROOT"), "models")
				return Prepare(context.Background(), model, models, args[2], args[3:], 0, true)
			}
		}
	}
	return errors.New("invalid transcription request")
}

// Prepare writes indexed desktop transcripts or named research results.
func Prepare(ctx context.Context, model Model, models, dir string, paths []string, limit time.Duration, indexed bool) error {
	const threads = 8
	start := time.Now()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	engine, err := Open(model, models, threads)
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
				if ReportDevice(log) {
					device = gpu + " via Vulkan (GPU compute confirmed)"
				}
			}
			t.Preparation = Preparation{
				Model: model.ID, Revision: model.Revision, Language: "en",
				Runtime: RuntimeVersion(), Device: device,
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
		ReportDevice(log)
	}
	return nil
}

// On Linux, report the process high-water mark and actual GPU work before
// closing the device. A Vulkan loader alone is not evidence of acceleration.
func ReportDevice(log *os.File) bool {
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
