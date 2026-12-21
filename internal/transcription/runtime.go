package transcription

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"golang.org/x/sys/cpu"
)

// Command never searches the project directory or PATH for the recogniser.
func Command(ctx context.Context, args ...string) *exec.Cmd {
	path := os.Getenv("JIVE_STUDIO_TRANSCRIBE")
	if !filepath.IsAbs(path) {
		path = ""
	}
	// #nosec G702 -- Only the launcher's absolute helper path is executable. Recordings are arguments.
	return exec.CommandContext(ctx, path, args...)
}

// CheckRuntime checks the CPU path before offering a model download.
func CheckRuntime() error {
	if runtime.GOARCH == "amd64" && (!cpu.X86.HasAVX2 || !cpu.X86.HasFMA || !cpu.X86.HasF16C) {
		return errors.New("local transcription needs AVX2, FMA and F16C on this processor. You can still open prepared projects")
	}
	if Command(context.Background(), "check").Run() != nil {
		return errors.New("local transcription is unavailable. Install the Studio package or open a prepared project")
	}
	return nil
}
