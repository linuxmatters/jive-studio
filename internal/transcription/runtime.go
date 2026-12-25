package transcription

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/sys/cpu"
)

const WorkerFlag = "--studio-worker"

// Stage is a step of the preparation. The interface has a text for each one.
type Stage string

const (
	CheckingModel Stage = "model-check"
	LoadingModel  Stage = "model-load"
	Transcribing  Stage = "transcribe" // Recordings make progress.
)

// Summary starts the line of the worker's log that a developer sees in the
// terminal.
const Summary = "Transcription: "

// Progress is one line on the worker's standard output.
type Progress struct {
	Stage Stage `json:",omitempty"` // Set when a stage starts, and then alone.
	Track int
	Done  float64 // The share of the recording that is ready, from 0 to 1.
	Heard string  `json:",omitempty"` // The words in the newest part.
}

// More threads than processors slow the recogniser down badly.
var threads = min(8, runtime.NumCPU())

// Command never searches the project directory or PATH for the recogniser. The
// GPU is an answer of the function GPU, or empty for the CPU.
func Command(ctx context.Context, gpu string, args ...string) (*exec.Cmd, error) {
	path, err := os.Executable()
	if err != nil {
		return nil, err
	}
	if !filepath.IsAbs(path) {
		return nil, errors.New("the Studio executable path is not absolute")
	}
	// #nosec G702 -- os.Executable returns Studio's absolute path. Recordings are arguments.
	cmd := exec.CommandContext(ctx, path, append([]string{WorkerFlag}, args...)...)
	index, name, _ := strings.Cut(gpu, " ")
	cmd.Env = append(cmd.Environ(),
		"OMP_NUM_THREADS="+strconv.Itoa(threads), "OPENBLAS_NUM_THREADS=1", "JIVE_STUDIO_ASR_GPU="+name,
		// Guigui starts polling the system clipboard before main unless it is emulated.
		"GUIGUI_DEBUG=emulateclipboard", "GUIGUI_DEBUG_CLIPBOARD_TEXT=", "DISPLAY=", "WAYLAND_DISPLAY=",
	)
	// Every distribution has its own driver folder, but the same name for the Radeon
	// driver. The filter also keeps the order of the devices between the two calls.
	switch {
	case gpu != "":
		cmd.Env = append(cmd.Env, "VK_LOADER_DRIVERS_SELECT=radeon_icd*", "GGML_VK_VISIBLE_DEVICES="+index)
	case args[0] == "gpu":
		cmd.Env = append(cmd.Env, "VK_LOADER_DRIVERS_SELECT=radeon_icd*")
	default:
		cmd.Env = append(cmd.Env, "GGML_DISABLE_VULKAN=1")
	}
	return cmd, nil
}

// CheckCPU checks the processor before invoking native recognition code.
func CheckCPU() error {
	if runtime.GOARCH == "amd64" && (!cpu.X86.HasAVX2 || !cpu.X86.HasFMA || !cpu.X86.HasF16C) {
		return locale.Error(i18n.Message{
			ID:          "needs-avx2",
			Description: "AVX2, FMA and F16C are names of processor features.",
			Other:       "local transcription needs AVX2, FMA and F16C on this processor. You can still open prepared projects",
		})
	}
	if runtime.GOOS == "linux" && runtime.GOARCH == "arm64" && (!cpu.ARM64.HasASIMDDP || !cpu.ARM64.HasFPHP || !cpu.ARM64.HasASIMDHP) {
		return locale.Error(i18n.Message{
			ID:    "needs-arm-dot-product",
			Other: "local transcription needs Arm dot product and FP16 instructions. You can still open prepared projects",
		})
	}
	return nil
}

// CheckRuntime checks the CPU path before offering a model download.
func CheckRuntime(ctx context.Context) error {
	if err := CheckCPU(); err != nil {
		return err
	}
	cmd, err := Command(ctx, "", "check")
	if err != nil {
		return err
	}
	if cmd.Run() != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return locale.Error(i18n.Message{
			ID:    "transcription-unavailable",
			Other: "local transcription is unavailable. Install the Studio package or open a prepared project",
		})
	}
	return nil
}
