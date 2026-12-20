// Command markers prepares the private episode 98 review without loading a model.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/linuxmatters/jive-studio/internal/review"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: markers CPU_FULL")
	}
	if err := prepare(os.Args[1]); err != nil {
		log.Fatal(err)
	}
}

func prepare(full string) error {
	const out = "renders/episode-98-review"
	if err := os.MkdirAll(out, 0o700); err != nil {
		return err
	}
	dir, err := os.OpenRoot(out)
	if err != nil {
		return err
	}
	defer dir.Close()
	ep, err := review.Prepare(context.Background(), full)
	if err != nil {
		for _, t := range ep.Tracks {
			fmt.Fprintf(os.Stderr, "%s: source %d ms, cue %d ms (0 if unresolved)\n", t.Name, t.Sound.DurationMS, t.Sound.SyncMS)
		}
		return err
	}
	var report bytes.Buffer
	fmt.Fprintln(&report, "track,reason,source_start_ms,source_end_ms")
	for _, t := range ep.Tracks {
		fmt.Printf("%s: %d words, cue %d ms, delay %d ms\n", t.Name, len(t.Words), t.Sound.SyncMS, t.OffsetMS)
		if err := diagnostics(&report, t); err != nil {
			return err
		}
	}
	if err := dir.WriteFile("diagnostics.csv", report.Bytes(), 0o600); err != nil {
		return err
	}
	data, err := json.Marshal(ep)
	if err != nil {
		return err
	}
	if err := dir.WriteFile("episode.json", data, 0o600); err != nil {
		return err
	}
	fmt.Printf("%d markers in %s\n", len(ep.Markers), out)
	return nil
}

// These deliberately broad listening prompts do not identify speech or
// drive the visible markers. Times in this report are on the source clock.
func diagnostics(report *bytes.Buffer, t review.Track) error {
	covered := make([]bool, len(t.Sound.Levels))
	for _, w := range t.Words {
		if w.StartMS == nil || w.EndMS == nil {
			fmt.Fprintf(report, "%s,untimed,,\n", t.Name)
			continue
		}
		a, b := *w.StartMS, *w.EndMS
		if a < 0 || b <= a || b > t.Sound.DurationMS+1 {
			return fmt.Errorf("%s: invalid source time", t.Name)
		}
		var quiet, longest int
		for i := a / 10; i < min((b+9)/10, int64(len(covered))); i++ {
			covered[i] = true
			if t.Sound.Levels[i] < -55 {
				quiet++
				longest = max(longest, quiet)
			} else {
				quiet = 0
			}
		}
		if b-a > 1500 || longest >= 50 || longest*10 >= int(b-a) {
			fmt.Fprintf(report, "%s,check-span,%d,%d\n", t.Name, a, b)
		}
	}
	// Require sustained sound outside the timed words, not a single transient.
	for i := 0; i < len(covered); {
		if covered[i] || t.Sound.Levels[i] < -45 {
			i++
			continue
		}
		a := i
		for i < len(covered) && !covered[i] && t.Sound.Levels[i] >= -45 {
			i++
		}
		if i-a >= 20 {
			fmt.Fprintf(report, "%s,sound-without-text,%d,%d\n", t.Name, a*10, i*10)
		}
	}
	return nil
}
