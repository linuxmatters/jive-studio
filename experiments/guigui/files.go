package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/linuxmatters/jive-studio/internal/render"
)

// Write beside the project, or beside the first recording for a new session.
// The writer still checks for collisions when it publishes each file.
func (r *studio) outputName(extensions ...string) (string, error) {
	s := r.session
	base := s.ProjectPath()
	if base != "" {
		base = strings.TrimSuffix(base, filepath.Ext(base))
	} else {
		name := s.Title
		if !filepath.IsLocal(name) || filepath.Base(name) != name || name == "." {
			name = "Episode"
		}
		base = filepath.Join(filepath.Dir(s.Tracks[0].File), name)
	}
next:
	for n := 1; ; n++ {
		candidate := base
		if n > 1 {
			candidate = fmt.Sprintf("%s-%d", base, n)
		}
		for _, ext := range extensions {
			if _, err := os.Lstat(candidate + ext); err == nil {
				continue next
			} else if !errors.Is(err, os.ErrNotExist) {
				return "", err
			}
		}
		return candidate, nil
	}
}

func (r *studio) saveProject() {
	s := r.session
	path := s.ProjectPath()
	if path == "" {
		base, err := r.outputName(".jive")
		if err != nil {
			r.notice = err.Error()
			return
		}
		path = base + ".jive"
	}
	if err := s.SaveProject(context.Background(), path); err != nil {
		r.notice = "Save failed: " + err.Error()
		return
	}
	r.saveCountdown = 0
	r.notice = "Saved " + filepath.Base(path) + "   ·   Further edits save automatically"
}

func (r *studio) exportMix() {
	if r.musicIssue != "" {
		r.notice = r.musicIssue
		return
	}
	if r.exporting != nil || !r.session.Synced() {
		return
	}
	base, err := r.outputName(".flac", ".wav")
	if err != nil {
		r.notice = err.Error()
		return
	}
	// Session changes replace, rather than mutate, the cuts and cues.
	// The producer can keep editing while this snapshot renders.
	snapshot := *r.session
	done := make(chan string, 1)
	r.exporting = done
	r.notice = "Exporting " + filepath.Base(base) + " as FLAC and WAV"
	go func() {
		if err := render.Export(context.Background(), &snapshot, base); err != nil {
			done <- "Export failed: " + err.Error()
			return
		}
		done <- "Exported " + filepath.Base(base) + ".flac and .wav"
	}()
}
