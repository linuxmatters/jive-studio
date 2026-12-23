package profile

import (
	"cmp"
	"context"
	_ "embed"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/linuxmatters/jive-studio/internal/media"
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
		return "Intro"
	case "outro":
		return "Outro"
	}
	if name := s.Music[role].Name; name != "" {
		return name
	}
	return "Bumper " + strings.TrimPrefix(role, "bumper-")
}

//go:embed intro.flac
var intro []byte

//go:embed bumper-1.flac
var bumper1 []byte

//go:embed bumper-2.flac
var bumper2 []byte

//go:embed outro.flac
var outro []byte

// The voice entries come from a finished episode, in frames at 44,100 Hz.
var masters = map[string]Track{
	"intro":    {Audio: intro, Cue: new(131004)},
	"bumper-1": {Audio: bumper1, Cue: new(93015)},
	"bumper-2": {Audio: bumper2, Cue: new(98656)},
	"outro":    {Audio: outro},
}

// Decode uses the same restricted file decoder as project recordings.
func (t Track) Decode(ctx context.Context) ([][]float32, int, error) {
	f, err := os.CreateTemp("", "jive-music-*")
	if err != nil {
		return nil, 0, err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(t.Audio)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return nil, 0, err
	}
	return media.DecodeProfileMusic(ctx, f.Name())
}
