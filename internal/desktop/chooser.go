package desktop

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/dialog"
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

func (ch *fileChooser) choosePath(title, suggested string, folder bool, message *string, accept func(string)) {
	if ch.pending != nil {
		return
	}
	done := make(chan func(), 1)
	ch.pending = done
	go func() {
		path, err := dialog.Choose(title, suggested, folder)
		// Only the importer tick may change the editor or apply the selection.
		done <- func() {
			switch {
			case errors.Is(err, dialog.ErrCancelled):
			case err != nil:
				*message = "Cannot open file chooser: " + err.Error()
			default:
				accept(path)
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
		return fmt.Errorf("%s already exists. Choose another name", filepath.Base(path))
	}
	return err
}
