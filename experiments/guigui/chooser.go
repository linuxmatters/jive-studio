package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// An empty suggestion opens an existing file. Cancelling returns an empty path.
func chooseFile(title, suggested string) (string, error) {
	return choosePath(title, suggested, false)
}

func chooseMP3() (string, error) {
	return chooseFile("Locate MP3", "")
}

func chooseFolder() (string, error) {
	return choosePath("Choose export destination", "", true)
}

func choosePath(title, suggested string, folder bool) (string, error) {
	if suggested != "" {
		suggested = filepath.Base(suggested)
	}
	ctx := context.Background()
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		args := []string{"--file-selection", "--title=" + title}
		if folder {
			args = append(args, "--directory")
		} else if suggested != "" {
			args = append(args, "--save", "--filename="+suggested)
		}
		cmd = exec.CommandContext(ctx, "zenity", args...)
		// Zenity otherwise exits with status 1 for both Cancel and a missing display.
		cmd.Env = append(os.Environ(), "ZENITY_CANCEL=0", "ZENITY_ESC=0")
	case "darwin":
		const script = `on run argv
			try
				if item 3 of argv is "true" then
					return POSIX path of (choose folder with prompt (item 1 of argv))
				else if item 2 of argv is "" then
					return POSIX path of (choose file with prompt (item 1 of argv))
				end if
				return POSIX path of (choose file name with prompt (item 1 of argv) default name (item 2 of argv))
			on error number -128
				return ""
			end try
		end run`
		cmd = exec.CommandContext(ctx, "/usr/bin/osascript", "-e", script, title, suggested, fmt.Sprint(folder))
	default:
		return "", fmt.Errorf("file selection is not available on %s", runtime.GOOS)
	}
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("open file chooser: %w", err)
	}
	return strings.TrimSuffix(string(out), "\n"), nil
}

func writeNewFile(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".jive-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	err = os.Link(f.Name(), path)
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("%s already exists. Choose another name", filepath.Base(path))
	}
	return err
}
