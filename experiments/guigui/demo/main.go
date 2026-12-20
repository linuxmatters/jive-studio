package main

import (
	"flag"
	"log"

	"github.com/linuxmatters/jive-studio/experiments/guigui"
)

func main() {
	path := flag.String("review", "", "Open a saved episode 98 review without editing")
	flag.Parse()
	if err := desktop.Demo(*path); err != nil {
		log.Fatal(err)
	}
}
