//go:build crispasr && cgo

// Command transcribe prepares reference transcripts without Studio's worker dispatch.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/linuxmatters/jive-studio/internal/transcription"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		if errors.Is(err, transcription.ErrModelRequired) {
			os.Exit(3)
		}
		os.Exit(1)
	}
}

func run(args []string) error {
	if err := transcription.CheckCPU(); err != nil {
		return err
	}
	switch {
	case len(args) == 1 && args[0] == "check":
		fmt.Println(transcription.RuntimeVersion())
		return nil
	case len(args) == 1 && args[0] == "gpu":
		fmt.Println(transcription.ProbeGPU())
		return nil
	case len(args) >= 5 && args[0] == "prepare":
		for _, model := range transcription.DesktopModels {
			if model.ID == args[1] {
				return transcription.Prepare(context.Background(), model, args[2], args[3], args[4:])
			}
		}
	}
	return errors.New("usage: transcribe check | gpu | prepare nano|cohere LANGUAGE OUTPUT TRACK [TRACK ...]")
}
