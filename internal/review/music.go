package review

import (
	"cmp"
	"context"
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/profile"
)

// Clip uses native frames. Cue is the voice entry, including the option
// of waiting until the clip ends. -1 means automatic, not a confirmed end.
// Replace rather than mutate shared clips.
type Clip struct {
	File                        string      `json:",omitempty"`
	Profile                     profile.Ref `json:",omitzero"`
	Role                        string      `json:",omitempty"`
	SHA256                      string
	Rate, Frames, Channels, Cue int
}

// VoiceEntry resolves the incoming cue without losing the producer's choice.
func (c *Clip) VoiceEntry() int {
	if c.Cue == -1 {
		return c.Frames
	}
	return c.Cue
}

func (c *Clip) Name() string {
	switch c.Role {
	case "intro", "outro":
		if settings, err := profile.Resolve(c.Profile); err == nil {
			return settings.Name
		}
		return c.Profile.ID
	case "bumper-1":
		return "Bumper 1"
	case "bumper-2":
		return "Bumper 2"
	}
	return filepath.Base(c.File)
}

type Break struct {
	Anchor  int   // Playback frames relative to the shared sync point.
	Clip    *Clip `json:",omitempty"`
	Advert  bool  `json:",omitempty"`
	Silent  bool  `json:",omitempty"` // This segment never inherits the default sting.
	Shorten bool  `json:",omitempty"` // Legacy quiet reduction before the cue's lead-in.
	Join    bool  `json:",omitempty"` // Place the transition at the outgoing programme end.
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
		return fmt.Sprintf("Ad break %d", n)
	}
	return fmt.Sprintf("Segment %d", n+1)
}

func (m Music) needsRunningOrder() bool {
	for _, b := range m.Breaks {
		if b.Advert || b.Silent || b.EffectiveClip(m) == nil {
			return true
		}
	}
	return false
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
		Frames: len(pcm[0]), Cue: -1,
	}, nil
}

func OpenProfileClip(ctx context.Context, ref profile.Ref, role string) (*Clip, error) {
	settings, err := profile.Resolve(ref)
	if err != nil {
		return nil, err
	}
	track, ok := settings.Music[role]
	if !ok {
		return nil, fmt.Errorf("missing %s in %s", role, ref.ID)
	}
	pcm, rate, err := track.Decode(ctx)
	if err != nil {
		return nil, err
	}
	cue := -1
	if role == "outro" {
		cue = len(pcm[0])
	} else if track.Cue != nil {
		cue = *track.Cue
	}
	return &Clip{
		Profile: ref, Role: role, SHA256: fmt.Sprintf("%x", sha256.Sum256(track.Audio)),
		Rate: rate, Frames: len(pcm[0]), Channels: len(pcm), Cue: cue,
	}, nil
}

func (c *Clip) profileTrack() (profile.Track, error) {
	settings, err := profile.Resolve(c.Profile)
	if err != nil {
		return profile.Track{}, err
	}
	track, ok := settings.Music[c.Role]
	if !ok || fmt.Sprintf("%x", sha256.Sum256(track.Audio)) != c.SHA256 {
		return profile.Track{}, fmt.Errorf("restore %s revision %s in Show or replace the clip", c.Profile.ID, c.Profile.Revision)
	}
	return track, nil
}

func (c *Clip) Decode(ctx context.Context) ([][]float32, int, error) {
	if c.Role == "" {
		return media.DecodeChannels(ctx, c.File)
	}
	track, err := c.profileTrack()
	if err != nil {
		return nil, 0, err
	}
	return track.Decode(ctx)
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
			return nil, fmt.Errorf("%s: invalid silent segment", m.BreakLabel(i))
		}
		if j > 0 {
			prev := m.Breaks[order[j-1]]
			if prev.Advert == b.Advert && prev.Anchor == b.Anchor {
				return nil, fmt.Errorf("%s: duplicate marker", m.BreakLabel(i))
			}
		}
	}
	return order, nil
}

// Opening and saving must not require the files that the producer needs
// to replace. Keep their paths and original hashes until reassignment.
func (m Music) validate() error {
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
		if c.Role != "" || c.Profile != (profile.Ref{}) {
			validRole := c.Role == "bumper-1" || c.Role == "bumper-2"
			switch {
			case i == 0:
				validRole = c.Role == "intro"
			case i == 2:
				validRole = c.Role == "outro"
			case i >= 3 && m.Breaks[i-3].Advert:
				validRole = false
			}
			if c.File != "" || c.Profile.ID == "" || c.Profile.Revision == "" || !validRole {
				return fmt.Errorf("invalid profile assignment: %s", c.Role)
			}
		}
		if c.Rate <= 0 || c.Channels < 1 || c.Channels > 2 || c.Frames <= 0 || c.Cue < -1 || c.Cue > c.Frames {
			return fmt.Errorf("invalid music format or voice cue: %s", c.Name())
		}
	}
	return nil
}

func (c *Clip) Check(ctx context.Context) error {
	if c.Role != "" {
		_, err := c.profileTrack()
		return err
	}
	hash, err := musicHash(ctx, c.File)
	if err != nil {
		return err
	}
	if hash != c.SHA256 {
		return fmt.Errorf("music changed: %s", c.File)
	}
	return nil
}

// Check verifies the assigned files, including a sting saved for later use.
func (m Music) Check(ctx context.Context) error {
	if err := m.validate(); err != nil {
		return err
	}
	for _, err := range m.CheckClips(ctx) {
		if err != nil {
			return err
		}
	}
	return nil
}

// CheckClips reports every unavailable assignment in Clips order, so that
// Export can take the producer straight to each row in Order.
func (m Music) CheckClips(ctx context.Context) []error {
	clips := m.Clips()
	issues := make([]error, len(clips))
	for i, c := range clips {
		if c == nil {
			continue
		}
		if err := c.Check(ctx); err != nil {
			roles := [...]string{"Intro", "Default sting", "Outro"}
			var role string
			if i < len(roles) {
				role = roles[i]
			} else {
				role = m.BreakLabel(i - len(roles))
			}
			issues[i] = fmt.Errorf("%s: %s unavailable: %w", role, c.Name(), err)
		}
	}
	return issues
}

func (m Music) IsZero() bool {
	return m.OpeningTitle == "" && m.Intro == nil && m.Sting == nil && m.Outro == nil && len(m.Breaks) == 0 && m.Channels == 0
}

func (m Music) relative(dir string) (Music, error) {
	var err error
	relative := func(c *Clip) *Clip {
		if c == nil || c.Role != "" || err != nil {
			return c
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
func (m Music) resolve(dir string) error {
	for _, c := range m.Clips() {
		if c == nil || c.Role != "" {
			continue
		}
		file := filepath.FromSlash(c.File)
		if filepath.IsAbs(file) || filepath.VolumeName(file) != "" {
			return fmt.Errorf("expected relative music path: %q", file)
		}
		c.File = filepath.Join(dir, file)
	}
	return m.validate()
}
