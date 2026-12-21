// Package profile separates reusable show settings from local activation
// and the choices that travel with an episode.
package profile

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type Ref struct {
	ID, Revision string
}

var LinuxMatters = Ref{ID: "linux-matters", Revision: "1"}

const LinuxMattersHosts = "apope, mjohnson, mwimpress"

//go:embed website.md
var website string

//go:embed video.txt
var video string

type Settings struct {
	Ref
	Name, Hosts                           string
	Prefix, Artist, Album, Comment        string
	TextColour, BarColour                 string
	Website, VideoTitle, VideoDescription string
	Cover, Background, Thumbnail          []byte           `json:",omitempty"`
	Regular, Bold                         []byte           `json:",omitempty"`
	Music                                 map[string]Track `json:",omitempty"`
}

func directory() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "jive-studio", "profiles"), nil
}

// Unlock is a local opt-in for the desktop trial, not asset protection.
// Neither the test PIN nor the activation marker belongs in an episode.
func Unlock(pin string) error {
	if pin != "000000" {
		return errors.New("incorrect PIN, Linux Matters is still locked")
	}
	dir, err := directory()
	if err != nil {
		return err
	}
	return os.MkdirAll(filepath.Join(dir, "linux-matters.enabled"), 0o700)
}

// Resolve returns shared, read-only assets for the exact revision in the project.
func Resolve(ref Ref) (Settings, error) {
	if ref == (Ref{}) {
		return Settings{}, nil
	}
	dir, err := directory()
	if err != nil {
		return Settings{}, err
	}
	if ref != LinuxMatters {
		s, err := resolveUser(dir, ref)
		if err != nil {
			return Settings{}, fmt.Errorf("restore profile %s (revision %s) in Show: %w", ref.ID, ref.Revision, err)
		}
		return s, nil
	}
	if info, err := os.Lstat(filepath.Join(dir, "linux-matters.enabled")); err != nil || !info.IsDir() {
		return Settings{}, errors.New("unlock Linux Matters in Show on this computer")
	}
	return Settings{
		Music: masters,
		Ref:   ref, Name: "Linux Matters", Hosts: LinuxMattersHosts,
		Website: website, VideoTitle: "<nn>: <title>", VideoDescription: video,
	}, nil
}
