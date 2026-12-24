package profile

import (
	"cmp"
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

type Track struct {
	Audio []byte
	Cue   *int   `json:",omitempty"` // Native voice entry frame. Nil asks the producer.
	Name  string `json:",omitempty"`
}

// BumperNumber returns zero for anything other than a canonical bumper role.
func BumperNumber(role string) int {
	suffix, ok := strings.CutPrefix(role, "bumper-")
	if !ok || suffix == "" || suffix[0] < '1' || suffix[0] > '9' {
		return 0
	}
	n, err := strconv.Atoi(suffix)
	if err != nil {
		return 0
	}
	return n
}

func (s Settings) Bumpers() []string {
	var roles []string
	for role := range s.Music {
		if BumperNumber(role) != 0 {
			roles = append(roles, role)
		}
	}
	slices.SortFunc(roles, func(a, b string) int {
		return cmp.Compare(BumperNumber(a), BumperNumber(b))
	})
	return roles
}

func (s Settings) NewBumper() string {
	var last int
	for role := range s.Music {
		last = max(last, BumperNumber(role))
	}
	for n := max(1, last+1); ; n++ {
		role := "bumper-" + strconv.Itoa(n)
		if _, ok := s.Music[role]; !ok {
			return role
		}
	}
}

func (s Settings) ClipName(role string) string {
	switch role {
	case "intro":
		return locale.Say(i18n.Message{
			ID:          "intro",
			Description: "The music at the start of the episode.",
			Other:       "Intro",
		})
	case "outro":
		return locale.Say(i18n.Message{
			ID:          "outro",
			Description: "The music at the end of the episode.",
			Other:       "Outro",
		})
	}
	if name := s.Music[role].Name; name != "" {
		return name
	}
	return UsualName(role)
}

// UsualName is the name of a bumper that the producer did not rename.
func UsualName(role string) string {
	return locale.Say(i18n.Message{
		ID:          "bumper-number",
		Description: "A short piece of music between two segments.",
		Other:       "Bumper {{.Number}}",
	}, locale.With{"Number": strings.TrimPrefix(role, "bumper-")})
}

// VoiceEntry is where the next presenter starts by default, in native frames.
// -1 asks the producer.
func (s Settings) VoiceEntry(role string, frames int) int {
	if role == "outro" {
		return frames
	}
	if cue := s.Music[role].Cue; cue != nil {
		return *cue
	}
	return -1
}

// Decode uses the same restricted decoder as project recordings.
func (t Track) Decode(ctx context.Context) ([][]float32, int, error) {
	return media.DecodeProfileMusic(ctx, media.Memory{Label: "profile clip", Data: t.Audio})
}
