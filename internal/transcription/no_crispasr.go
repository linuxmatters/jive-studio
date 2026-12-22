//go:build !crispasr || !cgo

package transcription

import "errors"

func RunWorker([]string) error {
	return errors.New("this build of Studio does not include local transcription")
}
