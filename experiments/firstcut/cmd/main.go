// Command firstcut writes a separate, reversible draft and a private trial log.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/linuxmatters/jive-studio/experiments/firstcut"
	"github.com/linuxmatters/jive-studio/internal/review"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) != 3 {
		log.Fatal("usage: firstcut BASELINE.jive NEW_DIRECTORY")
	}
	if err := run(context.Background(), os.Args[1], os.Args[2]); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, source, dir string) error {
	s, err := review.OpenProject(ctx, source)
	if err != nil {
		return err
	}
	if !s.Synced() {
		return errors.New("set a sync point on every microphone first")
	}
	trials := firstcut.Compare(s)
	draft, decisions := firstcut.Draft(s, trials)
	data, err := json.MarshalIndent(struct {
		Trials, Draft []firstcut.Decision
	}{trials, decisions}, "", "  ")
	if err != nil {
		return err
	}
	// #nosec G703 -- The command takes an explicit destination and refuses existing directories.
	if err := os.Mkdir(dir, 0o700); err != nil {
		return err
	}
	// #nosec G703 -- The file name is fixed inside the new private directory.
	if err := os.WriteFile(filepath.Join(dir, "decisions.json"), data, 0o600); err != nil {
		return err
	}
	path := filepath.Join(dir, "Draft.jive")
	if err := draft.SaveProject(ctx, path); err != nil {
		return err
	}
	fmt.Printf("%s: %d new edits\n", path, len(draft.Cuts)-len(s.Cuts))
	return nil
}
