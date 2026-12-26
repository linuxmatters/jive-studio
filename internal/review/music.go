package review

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// Clip uses native frames. Cue is the voice entry, including the option
// of waiting until the clip ends. -1 means automatic, not a confirmed end.
// Replace rather than mutate shared clips.
type Clip struct {
	Title                       string // The clip's file name, or its name in the profile.
	Profile, Role               string `json:",omitempty"` // The profile ID and role that supplied it.
	SHA256                      string
	Rate, Frames, Channels, Cue int
	Clipped                     bool   `json:"-"` // Peaks above full scale did not survive the import.
	data                        []byte // The encoded file, so that undo never needs the original.
}

// VoiceEntry resolves the incoming cue without losing the producer's choice.
func (c *Clip) VoiceEntry() int {
	if c.Cue == -1 {
		return c.Frames
	}
	return c.Cue
}

func (c *Clip) suppliedBy(show profile.Settings) bool {
	for _, track := range show.Music {
		if bytes.Equal(track.Audio, c.data) {
			return true
		}
	}
	return false
}

type Break struct {
	Anchor  int   // Playback frames relative to the shared sync point.
	Clip    *Clip `json:",omitempty"`
	Advert  bool  `json:",omitempty"` // The interface says call to action. Saved projects need this name.
	Silent  bool  `json:",omitempty"` // This segment never inherits the default sting.
	Shorten bool  `json:",omitempty"` // Legacy quiet reduction before the cue's lead-in.
	Join    bool  `json:",omitempty"` // Place the transition at the outgoing programme end.
	Close   bool  `json:",omitempty"` // With Join, drop everything between the last word and the marker.
	// Remember the original word when the producer selects it in the
	// transcript. A later sync correction can move this microphone.
	Track int    `json:",omitempty"` // One-based. Zero marks a waveform point.
	Word  int    `json:",omitempty"` // Original transcript index.
	Title string `json:",omitempty"`
}

func (b Break) EffectiveClip(m Music) *Clip {
	if b.Clip == nil && !b.Advert && !b.Silent {
		return m.Sting
	}
	return b.Clip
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
	OpeningTitle        string  `json:",omitempty"`
	Intro, Sting, Outro *Clip   `json:",omitempty"`
	Breaks              []Break `json:",omitempty"`
	Channels            int     `json:",omitempty"` // Zero follows the music in use.
}

// BreakOrder returns project indices in listening order, with the advert
// before the sting when both introduce the same passage.
func (m Music) BreakOrder() []int {
	order := make([]int, len(m.Breaks))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(i, j int) int {
		a, b := m.Breaks[i], m.Breaks[j]
		if a.Anchor != b.Anchor || a.Advert == b.Advert {
			return cmp.Compare(a.Anchor, b.Anchor)
		}
		if a.Advert {
			return -1
		}
		return 1
	})
	return order
}

func (m Music) BreakLabel(i int) string {
	b := m.Breaks[i]
	n := 1
	for _, other := range m.Breaks {
		if other.Advert == b.Advert && other.Anchor < b.Anchor {
			n++
		}
	}
	if b.Advert {
		return locale.Say(i18n.Message{
			ID:          "ad-break-number",
			Description: "Short for call to action. A place for a recorded insert, such as an advert.",
			Other:       "CTA {{.Number}}",
		}, locale.With{"Number": n})
	}
	return locale.Say(i18n.Message{ID: "segment-number", Other: "Segment {{.Number}}"}, locale.With{"Number": n + 1})
}

// BreakError is a problem with one marker in the running order.
type BreakError struct {
	Break int // The project index.
	Label string
	Err   error
}

func (e *BreakError) Error() string { return fmt.Sprintf("%s: %v", e.Label, e.Err) }
func (e *BreakError) Unwrap() error { return e.Err }

func (m Music) BreakError(i int, err error) error {
	return &BreakError{i, m.BreakLabel(i), err}
}

func isWAV(path string) bool { return strings.EqualFold(filepath.Ext(path), ".wav") }

func toFLAC(ctx context.Context, src media.Source) ([]byte, bool, error) {
	dir, err := os.MkdirTemp("", "jive-import-")
	if err != nil {
		return nil, false, err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "audio.flac")
	clipped, err := media.ToFLAC(ctx, src, path)
	if err != nil {
		return nil, false, err
	}
	data, err := os.ReadFile(path)
	return data, clipped, err
}

// OpenClip reads the whole file, because the project keeps its own copy.
func OpenClip(ctx context.Context, path string) (*Clip, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	c := &Clip{Title: filepath.Base(path), Cue: -1}
	switch file := media.File(path); {
	case isWAV(path):
		c.data, c.Clipped, err = toFLAC(ctx, file)
	case strings.EqualFold(filepath.Ext(path), ".flac"):
		var r io.ReadCloser
		if r, err = file.Open(); err == nil {
			c.data, err = io.ReadAll(r)
			r.Close()
		}
	default:
		err = locale.Error(i18n.Message{
			ID:    "expected-flac-or-wav-music",
			Other: "expected FLAC or WAV music: {{.File}}",
		}, locale.With{"File": path})
	}
	if err != nil {
		return nil, err
	}
	return c, c.measure(ctx)
}

func (c *Clip) measure(ctx context.Context) error {
	pcm, rate, err := c.Decode(ctx)
	if err != nil {
		return err
	}
	c.SHA256, c.Rate, c.Channels, c.Frames = digest(c.data), rate, len(pcm), len(pcm[0])
	return nil
}

func OpenProfileClip(ctx context.Context, show profile.Settings, role string) (*Clip, error) {
	track, ok := show.Music[role]
	if !ok {
		return nil, fmt.Errorf("missing %s in %s", role, show.Name)
	}
	c := &Clip{Title: show.Name, Profile: show.ID, Role: role, data: track.Audio}
	if profile.BumperNumber(role) != 0 {
		c.Title = show.ClipName(role)
	}
	if err := c.measure(ctx); err != nil {
		return nil, err
	}
	c.Cue = show.VoiceEntry(role, c.Frames)
	return c, nil
}

// WithProfile replaces the clips that an older version of the same profile
// supplied. A clip that the new version no longer has stays in the episode.
// Share the replaced map between calls, so that every undo step gets the same
// clips.
func (m Music) WithProfile(ctx context.Context, from, to profile.Settings, replaced map[*Clip]*Clip) (Music, error) {
	replace := func(c **Clip) error {
		old := *c
		if old == nil || old.Role == "" || old.Profile != to.ID {
			return nil
		}
		if _, ok := to.Music[old.Role]; !ok {
			return nil
		}
		next, ok := replaced[old]
		if !ok {
			var err error
			if next, err = OpenProfileClip(ctx, to, old.Role); err != nil {
				return err
			}
			// A voice entry that the producer moved still fits the same audio.
			if next.SHA256 == old.SHA256 && old.Cue != from.VoiceEntry(old.Role, old.Frames) {
				next.Cue = old.Cue
			}
			replaced[old] = next
		}
		*c = next
		return nil
	}
	m.Breaks = slices.Clone(m.Breaks)
	err := errors.Join(replace(&m.Intro), replace(&m.Sting), replace(&m.Outro))
	for i := range m.Breaks {
		err = errors.Join(err, replace(&m.Breaks[i].Clip))
	}
	return m, err
}

func (c *Clip) Decode(ctx context.Context) ([][]float32, int, error) {
	return media.DecodeChannels(ctx, media.Memory{Label: c.Title, Data: c.data})
}

func (m Music) OutputChannels() int {
	if m.Channels != 0 {
		return m.Channels
	}
	if m.Intro != nil && m.Intro.Channels == 2 || m.Outro != nil && m.Outro.Channels == 2 {
		return 2
	}
	for _, b := range m.Breaks {
		c := b.EffectiveClip(m)
		if c != nil && c.Channels == 2 {
			return 2
		}
	}
	return 1
}

func (m Music) Clips() []*Clip {
	clips := []*Clip{m.Intro, m.Sting, m.Outro}
	for _, b := range m.Breaks {
		clips = append(clips, b.Clip)
	}
	return clips
}

func (m Music) CheckedBreakOrder() ([]int, error) {
	order := m.BreakOrder()
	for j, i := range order {
		b := m.Breaks[i]
		if b.Silent && (b.Advert || b.Clip != nil) {
			return nil, m.BreakError(i, errors.New("invalid silent segment"))
		}
		if j > 0 {
			prev := m.Breaks[order[j-1]]
			if prev.Advert == b.Advert && prev.Anchor == b.Anchor {
				return nil, m.BreakError(i, errors.New("duplicate marker"))
			}
		}
	}
	return order, nil
}

// Validate checks the assignments, including a sting saved for later use.
func (m Music) Validate() error {
	if m.Channels < 0 || m.Channels > 2 {
		return fmt.Errorf("invalid output channel count: %d", m.Channels)
	}
	if _, err := m.CheckedBreakOrder(); err != nil {
		return err
	}
	for i, c := range m.Clips() {
		if c == nil {
			continue
		}
		if c.Role != "" || c.Profile != "" {
			validRole := profile.BumperNumber(c.Role) != 0
			switch {
			case i == 0:
				validRole = c.Role == "intro"
			case i == 2:
				validRole = c.Role == "outro"
			case i >= 3 && m.Breaks[i-3].Advert:
				validRole = false
			}
			if c.Profile == "" || !validRole {
				return fmt.Errorf("invalid profile assignment: %s", c.Role)
			}
		}
		if c.Rate <= 0 || c.Channels < 1 || c.Channels > 2 || c.Frames <= 0 || c.Cue < -1 || c.Cue > c.Frames {
			return fmt.Errorf("invalid music format or voice cue: %s", c.Title)
		}
	}
	return nil
}

func (m Music) IsZero() bool {
	return m.OpeningTitle == "" && m.Intro == nil && m.Sting == nil && m.Outro == nil && len(m.Breaks) == 0 && m.Channels == 0
}
