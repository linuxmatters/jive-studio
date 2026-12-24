package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/linuxmatters/jive-studio/internal/cli"
	"github.com/linuxmatters/jive-studio/internal/desktop"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

// Just, the release workflow and Nix set main.version at link time.
var version = "dev"

func main() {
	if len(os.Args) > 1 && os.Args[1] == transcription.WorkerFlag {
		if err := transcription.RunWorker(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			if errors.Is(err, transcription.ErrModelRequired) {
				os.Exit(3)
			}
			os.Exit(1)
		}
		return
	}
	showVersion := flag.Bool("version", false, "Show version information")
	flag.Usage = func() { fmt.Fprintln(os.Stderr, "Usage: jive-studio [PROJECT.jive | RECORDINGS... | --version]") }
	flag.Parse()
	if *showVersion && flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if *showVersion {
		cli.PrintVersion(version)
		return
	}
	configureDesktop()
	if err := desktop.Run(version, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
