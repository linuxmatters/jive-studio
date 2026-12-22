package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/linuxmatters/jive-studio/experiments/guigui"
	"github.com/linuxmatters/jive-studio/internal/cli"
)

// Just, the release workflow and Nix set main.version at link time.
var version = "dev"

func main() {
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
	if err := desktop.Run(flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
