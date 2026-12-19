package cli

import (
	"fmt"
	"os"
)

// PrintVersion keeps redirected output free of terminal colours.
func PrintVersion(version string) {
	title, label := "Jive Studio", "Version:"
	info, err := os.Stdout.Stat()
	if err == nil && info.Mode()&os.ModeCharDevice != 0 && os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb" {
		title = "\033[1;38;2;254;184;30m" + title + "\033[0m"
		label = "\033[38;2;136;136;136m" + label + "\033[0m"
		version = "\033[1m" + version + "\033[0m"
	}
	fmt.Printf("%s 🎛️\n%s %s\n\n", title, label, version)
}
