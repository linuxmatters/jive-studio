// Package profile separates reusable show settings from the choices that
// travel with an episode.
package profile

import (
	"fmt"
	"os"
	"path/filepath"
)

type Ref struct {
	ID, Revision string
}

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

// Resolve returns shared, read-only assets for the exact revision in the project.
func Resolve(ref Ref) (Settings, error) {
	if ref == (Ref{}) {
		return Settings{}, nil
	}
	dir, err := directory()
	if err != nil {
		return Settings{}, err
	}
	s, err := resolveUser(dir, ref)
	if err != nil {
		return Settings{}, fmt.Errorf("restore profile %s (revision %s) in Show: %w", ref.ID, ref.Revision, err)
	}
	return s, nil
}
