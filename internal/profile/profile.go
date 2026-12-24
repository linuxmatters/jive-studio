// Package profile separates reusable show settings from the choices that
// travel with an episode.
package profile

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Ref identifies one version of a profile. Revision is a hash of its contents.
// Never show it, because the date means more to a producer.
type Ref struct {
	ID, Revision string
}

type Settings struct {
	Ref
	Updated                               time.Time `json:",omitzero"` // UTC. Zero in files from before profiles had dates.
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

// Version tells two copies of a profile apart on screen.
func (s Settings) Version() string {
	if s.Updated.IsZero() {
		return "Last change unknown"
	}
	return fmt.Sprintf("Updated %s", s.Updated.Local().Format("2 Jan 2006, 15:04"))
}
