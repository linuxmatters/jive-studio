// SPDX-License-Identifier: ISC
// Package dialog contains the file panels from github.com/hajimehoshi/dialog
// at dfca0e7cf198, adapted to return initialisation and selection errors.
package dialog

import "errors"

var ErrCancelled = errors.New("dialogue cancelled")

// Choose opens a folder, saves a suggested file or opens an existing file.
func Choose(title, suggested string, folder bool) (string, error) {
	path, err := choose(title, suggested, folder)
	if err == nil && path == "" {
		return "", errors.New("the file chooser returned no path")
	}
	return path, err
}
