package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/linuxmatters/jive-studio/internal/cli"
)

// Just, GoReleaser and Nix set main.version at link time.
var version = "dev"

func main() {
	showVersion := flag.Bool("version", false, "Show version information")
	flag.Usage = func() { fmt.Fprintln(os.Stderr, "Usage: jive-studio --version") }
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if *showVersion {
		cli.PrintVersion(version)
		return
	}
	flag.Usage()
}
