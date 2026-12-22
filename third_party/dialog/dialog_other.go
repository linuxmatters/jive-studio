//go:build !linux && !darwin

package dialog

import "errors"

func choose(string, string, bool) (string, error) {
	return "", errors.ErrUnsupported
}
