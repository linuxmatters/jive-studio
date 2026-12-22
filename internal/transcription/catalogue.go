// Package transcription prepares one presenter's source track for the editor.
package transcription

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Model identifies one set of weights and the languages its publisher advertises.
type Model struct {
	ID        string
	Publisher string
	Source    string
	Revision  string
	Licence   string
	Languages []string
	File      string
	Bytes     int64
	SHA256    string
}

var cohereLanguages = []string{"ar", "de", "el", "en", "es", "fr", "it", "ja", "ko", "nl", "pl", "pt", "vi", "zh"}

// DesktopModels lists the two cstr Q8_0 conversions in recommendation order.
var DesktopModels = [...]Model{
	{
		ID:        "cohere",
		Publisher: "Cohere",
		Source:    "https://huggingface.co/cstr/cohere-transcribe-2.0-GGUF",
		Revision:  "22225efed010d41d55c7b6e188111088fab07be4",
		Licence:   "Apache-2.0",
		Languages: cohereLanguages,
		File:      "cohere-transcribe-2-q8_0.gguf",
		Bytes:     2313732064,
		SHA256:    "4f9e7fa9b5af1f4f993d6984f2218ffa38502a8578dc821f99aecefbea561820",
	},
	{
		ID:        "nano",
		Publisher: "Cohere",
		Source:    "https://huggingface.co/cstr/cohere-transcribe-2.0-nano-GGUF",
		Revision:  "e6ea048e799a67d0d41085ccb48d72f34a6aaecb",
		Licence:   "Apache-2.0",
		Languages: cohereLanguages,
		File:      "cohere-transcribe-2-nano-q8_0.gguf",
		Bytes:     504498240,
		SHA256:    "190d17c4cc5eb57cea55d4b8dae41ec1c033c6f7e8a7bd1efcd526d0cc4e9037",
	},
}

// Models preserves the original order used by the research comparisons.
var Models = []Model{
	DesktopModels[1],
	{
		ID:        "parakeet",
		Publisher: "NVIDIA",
		Source:    "https://huggingface.co/cstr/parakeet-tdt-0.6b-v3-GGUF",
		Revision:  "dff69b0e675921ffd5a6133f5fbe2aac690d3ec3",
		Licence:   "CC-BY-4.0",
		Languages: []string{"bg", "cs", "da", "de", "el", "en", "es", "et", "fi", "fr", "hr", "hu", "it", "lt", "lv", "mt", "nl", "pl", "pt", "ro", "ru", "sk", "sl", "sv", "uk"},
		File:      "parakeet-tdt-0.6b-v3-q8_0.gguf",
		Bytes:     674342336,
		SHA256:    "300de963db10e991a8c3c1674000245546f2e99d396f860aecbde2dd0534e43f",
	},
	DesktopModels[0],
}

var ErrModelRequired = errors.New("choose a transcription model for these recordings")

func StudioRoot() (string, error) {
	if root := os.Getenv("JIVE_STUDIO_ROOT"); filepath.IsAbs(root) {
		return root, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "jive-studio"), nil
}

func ModelDir() (string, error) {
	root, err := StudioRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "models"), nil
}

// Selected is local to this installation, never part of a saved episode.
func Selected(dir string) Model {
	data, _ := os.ReadFile(filepath.Join(dir, "active"))
	for _, m := range DesktopModels {
		if m.ID == strings.TrimSpace(string(data)) {
			return m
		}
	}
	return DesktopModels[0]
}

// Select records a choice only after verifying the complete file.
func (m Model) Select(ctx context.Context, dir string, progress io.Writer) error {
	if err := m.fetch(ctx, dir, progress); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".active-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(m.ID)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(dir, "active"))
}

// Verify checks the local weights without contacting the publisher.
func (m Model) Verify(dir string) error {
	f, err := os.Open(filepath.Join(dir, m.File))
	if err != nil {
		return err
	}
	defer f.Close()
	return m.check(f)
}

func (m Model) check(r io.Reader) error {
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(r, m.Bytes+1))
	if err != nil {
		return err
	}
	if n != m.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != m.SHA256 {
		return fmt.Errorf("%s: size or SHA-256 mismatch", m.File)
	}
	return nil
}

// Fetch downloads missing weights and leaves existing files untouched.
func (m Model) Fetch(ctx context.Context, dir string) error {
	return m.fetch(ctx, dir, nil)
}

func (m Model) fetch(ctx context.Context, dir string, progress io.Writer) error {
	if err := m.Verify(dir); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	url := m.Source + "/resolve/" + m.Revision + "/" + m.File
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: %s", m.File, resp.Status)
	}
	f, err := os.CreateTemp(dir, m.File+".*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	var dst io.Writer = f
	if progress != nil {
		dst = io.MultiWriter(f, progress)
	}
	err = m.check(io.TeeReader(resp.Body, dst))
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.Link(f.Name(), filepath.Join(dir, m.File))
}
