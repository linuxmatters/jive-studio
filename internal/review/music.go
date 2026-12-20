package review

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/linuxmatters/jive-studio/internal/media"
)

// Clip uses native frames. Cue is the voice entry, including the option
// of waiting until the clip ends. Replace rather than mutate shared clips.
type Clip struct {
	File, SHA256                string
	Rate, Frames, Channels, Cue int
}

type Break struct {
	Anchor int   // Playback frames relative to the shared sync point.
	Clip   *Clip `json:",omitempty"` // Nil uses the project's sting.
	// Remember the original word when the producer selects it in the
	// transcript. A later sync correction can move this microphone.
	Track int `json:",omitempty"` // One-based. Zero marks a waveform point.
	Word  int `json:",omitempty"` // Original transcript index.
}

func (b Break) MatchesWord(s *Session) bool {
	if b.Track == 0 {
		return true
	}
	if b.Track < 1 || b.Track > len(s.Tracks) {
		return false
	}
	t := s.Tracks[b.Track-1]
	if b.Word < 0 || b.Word >= len(t.Words) {
		return false
	}
	start := t.Words[b.Word].StartMS
	return start != nil && t.PaddingFrames+Frame(*start) == s.OriginFrame+b.Anchor
}

type Music struct {
	Intro, Sting, Outro *Clip   `json:",omitempty"`
	Breaks              []Break `json:",omitempty"`
	Channels            int     `json:",omitempty"` // Zero follows the music in use.
}

func musicHash(ctx context.Context, path string) (string, error) {
	if ext := filepath.Ext(path); !strings.EqualFold(ext, ".flac") && !strings.EqualFold(ext, ".wav") {
		return "", fmt.Errorf("expected FLAC or WAV music: %s", path)
	}
	_, hashes, err := recordingKey(ctx, []string{path})
	if err != nil {
		return "", err
	}
	return hashes[0], nil
}

func OpenClip(ctx context.Context, path string) (*Clip, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	hash, err := musicHash(ctx, path)
	if err != nil {
		return nil, err
	}
	pcm, rate, err := media.DecodeChannels(ctx, path)
	if err != nil {
		return nil, err
	}
	return &Clip{
		File: path, SHA256: hash, Rate: rate, Channels: len(pcm),
		Frames: len(pcm[0]), Cue: len(pcm[0]),
	}, nil
}

func (m Music) OutputChannels() int {
	if m.Channels != 0 {
		return m.Channels
	}
	if m.Intro != nil && m.Intro.Channels == 2 || m.Outro != nil && m.Outro.Channels == 2 {
		return 2
	}
	for _, b := range m.Breaks {
		c := b.Clip
		if c == nil {
			c = m.Sting
		}
		if c != nil && c.Channels == 2 {
			return 2
		}
	}
	return 1
}

func (m Music) clips() []*Clip {
	clips := []*Clip{m.Intro, m.Sting, m.Outro}
	for _, b := range m.Breaks {
		clips = append(clips, b.Clip)
	}
	return clips
}

// Check verifies the assigned files, including a sting saved for later use.
// A break may need repair after a cut. The producer can still save it.
func (m Music) Check(ctx context.Context) error {
	if m.Channels < 0 || m.Channels > 2 {
		return fmt.Errorf("invalid output channel count: %d", m.Channels)
	}
	for _, c := range m.clips() {
		if c == nil {
			continue
		}
		if c.Rate <= 0 || c.Channels < 1 || c.Channels > 2 || c.Frames <= 0 || c.Cue < 0 || c.Cue > c.Frames {
			return fmt.Errorf("invalid music format or voice cue: %s", c.File)
		}
		hash, err := musicHash(ctx, c.File)
		if err != nil {
			return err
		}
		if hash != c.SHA256 {
			return fmt.Errorf("music changed: %s", c.File)
		}
	}
	return nil
}

func (m Music) IsZero() bool {
	return m.Intro == nil && m.Sting == nil && m.Outro == nil && len(m.Breaks) == 0 && m.Channels == 0
}

func (m Music) relative(dir string) (Music, error) {
	var err error
	relative := func(c *Clip) *Clip {
		if c == nil || err != nil {
			return nil
		}
		next := *c
		next.File, err = filepath.Rel(dir, c.File)
		next.File = filepath.ToSlash(next.File)
		return &next
	}
	m.Intro, m.Sting, m.Outro = relative(m.Intro), relative(m.Sting), relative(m.Outro)
	m.Breaks = slices.Clone(m.Breaks)
	for i, b := range m.Breaks {
		m.Breaks[i].Clip = relative(b.Clip)
	}
	return m, err
}

// resolve expands paths only on freshly read clips, before sharing them.
func (m Music) resolve(ctx context.Context, dir string) error {
	for _, c := range m.clips() {
		if c == nil {
			continue
		}
		file := filepath.FromSlash(c.File)
		if filepath.IsAbs(file) || filepath.VolumeName(file) != "" {
			return fmt.Errorf("expected relative music path: %q", file)
		}
		c.File = filepath.Join(dir, file)
	}
	return m.Check(ctx)
}
