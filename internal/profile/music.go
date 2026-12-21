package profile

import (
	"context"
	_ "embed"
	"os"

	"github.com/linuxmatters/jive-studio/internal/media"
)

type Track struct {
	Audio []byte
	Cue   *int `json:",omitempty"` // Native voice entry frame. Nil asks the producer.
}

var Roles = [...]string{"intro", "bumper-1", "bumper-2", "outro"}

//go:embed intro.flac
var intro []byte

//go:embed bumper-1.flac
var bumper1 []byte

//go:embed bumper-2.flac
var bumper2 []byte

//go:embed outro.flac
var outro []byte

var masters = map[string]Track{
	"intro": {Audio: intro}, "bumper-1": {Audio: bumper1},
	"bumper-2": {Audio: bumper2}, "outro": {Audio: outro},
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
