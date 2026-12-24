package desktop

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/dialog"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

type fileChooser struct {
	pending <-chan func()
}

func (ch *fileChooser) file(title, suggested string, message *string, accept func(string)) {
	if suggested != "" {
		suggested = filepath.Base(suggested)
	}
	ch.choosePath(title, suggested, false, message, accept)
}

func (ch *fileChooser) files(title string, message *string, accept func([]string)) {
	ch.ask(message, func() (func(), error) {
		paths, err := dialog.ChooseFiles(title)
		return func() { accept(paths) }, err
	})
}

func (ch *fileChooser) choosePath(title, suggested string, folder bool, message *string, accept func(string)) {
	ch.ask(message, func() (func(), error) {
		path, err := dialog.Choose(title, suggested, folder)
		return func() { accept(path) }, err
	})
}

func (ch *fileChooser) ask(message *string, choose func() (func(), error)) {
	if ch.pending != nil {
		return
	}
	done := make(chan func(), 1)
	ch.pending = done
	go func() {
		apply, err := choose()
		// Only the importer tick may change the editor or apply the selection.
		done <- func() {
			switch {
			case errors.Is(err, dialog.ErrCancelled):
			case err != nil:
				*message = locale.Say(i18n.Message{ID: "no-file-chooser", Other: "Cannot open file chooser: {{.Error}}"}, locale.With{"Error": err})
			default:
				apply()
			}
		}
	}()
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
		return locale.Error(i18n.Message{ID: "file-exists", Other: "{{.File}} already exists. Choose another name"}, locale.With{"File": filepath.Base(path)})
	}
	return err
}
