// Package profile separates reusable show settings from the choices that
// travel with an episode.
package profile

import (
	"os"
	"path/filepath"
	"time"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/nicksnyder/go-i18n/v2/i18n"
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
	Language                              string `json:",omitzero"` // Usually spoken in the show. Empty in earlier files.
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
		return locale.Say(i18n.Message{
			ID:          "last-change-unknown",
			Description: "Nobody knows when this podcast profile changed.",
			Other:       "Last change unknown",
		})
	}
	updated := s.Updated.Local()
	return locale.Say(i18n.Message{
		ID:          "profile-updated-at",
		Description: "When this podcast profile last changed.",
		Other:       "Updated {{.Date}}, {{.Time}}",
	}, locale.With{"Date": locale.Date(updated), "Time": updated.Format("15:04")})
}
