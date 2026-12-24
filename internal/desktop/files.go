package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// Save a new project beside the first recording.
// The writer still checks for collisions when it publishes each file.
func (r *studio) outputName() (string, error) {
	s := r.session
	name := s.Title
	if !filepath.IsLocal(name) || filepath.Base(name) != name || name == "." {
		name = locale.Say(episodeText)
	}
	base := filepath.Join(filepath.Dir(s.Tracks[0].File), name)
	for n := 1; ; n++ {
		candidate := base
		if n > 1 {
			candidate = fmt.Sprintf("%s-%d", base, n)
		}
		path := candidate + ".jive"
		if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
			return path, nil
		} else if err != nil {
			return "", err
		}
	}
}

func (r *studio) saveProject() {
	if r.mode == arrangingMusic {
		r.musicPanel.chapter.CommitWithCurrentInputValue()
	}
	s := r.session
	p := &r.exportPanel
	if p.dirty {
		draft := p.snapshot()
		if err := draft.Publication.Validate(); err != nil {
			r.notice = locale.Say(i18n.Message{
				ID:          "check-export",
				Description: "Export is the workspace.",
				Other:       "Check Export: {{.Error}}",
			}, locale.With{"Error": err})
			return
		}
		s = &draft
	}
	path := s.ProjectPath()
	if path == "" {
		var err error
		path, err = r.outputName()
		if err != nil {
			r.notice = err.Error()
			return
		}
	}
	if err := s.SaveProject(context.Background(), path); err != nil {
		r.notice = locale.Say(i18n.Message{ID: "save-failed", Other: "Save failed: {{.Error}}"}, locale.With{"Error": err})
		return
	}
	if p.dirty {
		p.saved(s)
	}
	r.saveCountdown = 0
	r.notice = locale.Say(savedFileText, locale.With{"File": filepath.Base(path)})
}
