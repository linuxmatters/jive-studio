package review

import (
	"cmp"
	"crypto/sha256"
	"fmt"
	"math"
	"slices"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// PlaybackRate is the clock for saved edits. Only analysis and display use ms.
const PlaybackRate = 44100

// Frame rounds to an even frame, so that every cut made at a word or marker
// matches that word or marker exactly.
func Frame(ms int64) int { return 2 * int((ms*PlaybackRate/2+500)/1000) }

func Milliseconds(frame int) int64 { return (int64(frame)*1000 + PlaybackRate/2) / PlaybackRate }

// Cut stores a half-open frame range relative to the shared cue.
type Cut struct {
	StartFrame, EndFrame int
	MuteTrack            int `json:",omitempty"` // Zero cuts time. Otherwise mute this one-based track.
}

// Correction replaces displayed text only. Indices refer to the original
// zero-based slices. EndWord is exclusive, or zero for a single word.
type Correction struct {
	Track, Word int
	Text        string
	EndWord     int `json:",omitempty"`
}

func (c Correction) End() int {
	if c.EndWord == 0 {
		return c.Word + 1
	}
	return c.EndWord
}

func (c Correction) RangeMS(t Track) (start, end int64) {
	start = *t.Words[c.Word].StartMS
	for _, w := range t.Words[c.Word:c.End()] {
		start = min(start, *w.StartMS)
		end = max(end, *w.EndMS)
	}
	return start, end
}

func CorrectionIndex(corrections []Correction) map[[2]int]Correction {
	index := make(map[[2]int]Correction, len(corrections))
	for _, c := range corrections {
		for i := c.Word; i < c.End(); i++ {
			index[[2]int{c.Track, i}] = c
		}
	}
	return index
}

// Ignored is a suggestion that the producer dismissed. Frames count from the
// origin, and Track is one-based, or zero for every microphone.
type Ignored struct {
	Kind                 string
	StartFrame, EndFrame int
	Track                int `json:",omitempty"`
}

// Session keeps source cues independent of the shared programme boundaries.
// A nil cue is unset. Zero is a valid point at the start of a recording.
type Session struct {
	Episode
	Title                string
	CueFrames            []*int
	StartFrame, EndFrame *int
	Cuts                 []Cut
	Kept                 []Cut // Restored passages, which automatic edits leave alone.
	Ignored              []Ignored
	Corrections          []Correction
	Music                Music
	Publication          *Publication
	Clipped              []string // Recordings with peaks above full scale before conversion.
	Resumed              bool     // The producer already worked on these recordings.
	store                *store
	dir                  string // The preparation cache. Empty once the project is saved.
	speech               float64
	voice                []float64 // The level of a voice on each microphone.
	recordingHashes      []string
}

// SpeechPower averages whole recordings, so an edit never moves the music.
// Leave out the silence while others talk, as a loudness meter does.
func (s *Session) SpeechPower() float64 {
	if s.speech != 0 {
		return s.speech
	}
	mean := func(gate float64) float64 {
		sum, n := 0.0, 0
		for _, t := range s.Tracks {
			for _, level := range t.Sound.Levels {
				if level > gate {
					sum += math.Pow(10, level/10)
					n++
				}
			}
		}
		return sum / float64(max(n, 1))
	}
	return mean(10*math.Log10(mean(-70)) - 10)
}

// ExportKey follows the recordings across project moves and title edits.
func (s *Session) ExportKey() string {
	ids := s.recordingHashes
	if len(ids) == 0 {
		for _, track := range s.Tracks {
			ids = append(ids, track.File)
		}
	}
	p := s.Publication
	if p == nil {
		p = &Publication{}
	}
	return fmt.Sprintf("%x", sha256.Sum256(fmt.Appendf(nil, "%q %q %q %q", ids, p.Profile.ID, p.Show, p.Number)))
}

func (s *Session) initialise() error {
	s.CueFrames = make([]*int, len(s.Tracks))
	if s.Solo() {
		s.CueFrames[0] = new(0)
		return s.rebuild()
	}
	var leader int64
	for _, t := range s.Tracks {
		if at := countIn(s.Language(), t.Words); at != 0 {
			if leader != 0 {
				return s.rebuild() // The leader is ambiguous. Use manual points.
			}
			leader = at
		}
	}
	for i, t := range s.Tracks {
		if at := spokenCue(s.Language(), t.Words, leader, t.Sound.Levels); at != 0 {
			s.CueFrames[i] = new(Frame(at))
		}
	}
	return s.rebuild()
}

// Solo reports whether one recording holds the whole conversation. It has
// nothing to align with, so its sync point stays at the start.
func (s *Session) Solo() bool { return len(s.Tracks) == 1 }

// Synced reports whether the recordings can share a conversation clock.
func (s *Session) Synced() bool {
	return len(s.CueFrames) == len(s.Tracks) && !slices.Contains(s.CueFrames, nil)
}

// WithCue computes a new projection without mutating the playing session.
// Keep the old one until both the projection and the metadata save succeed.
func (s Session) WithCue(track int, frame *int) (*Session, error) {
	cues := slices.Clone(s.CueFrames)
	cues[track] = frame
	return s.WithCues(cues)
}

func (s Session) WithCues(cues []*int) (*Session, error) {
	s.CueFrames = cues
	s.Tracks = slices.Clone(s.Tracks)
	if err := s.rebuild(); err != nil {
		return nil, err
	}
	return &s, nil
}

func (s *Session) rebuild() error {
	if len(s.Tracks) == 0 || len(s.CueFrames) != len(s.Tracks) {
		return fmt.Errorf("need one sync point per recording")
	}
	var origin int
	for i, at := range s.CueFrames {
		t := &s.Tracks[i]
		t.Sound.SyncMS, t.OffsetMS, t.PaddingFrames = 0, 0, 0
		if at != nil {
			if *at < 0 || *at >= Frame(t.Sound.DurationMS+1)+1 {
				return locale.Error(i18n.Message{
					ID:          "choose-a-point-inside",
					Description: "Name is a presenter.",
					Other:       "choose a point inside {{.Name}}'s recording",
				}, locale.With{"Name": t.Name})
			}
			t.Sound.SyncMS = min(Milliseconds(*at), t.Sound.DurationMS-1)
			origin = max(origin, *at)
		}
	}

	s.Markers = nil
	if s.Synced() {
		// The display starts at the earliest recording, but the programme
		// stays relative to the shared cue when that display origin moves.
		shift := origin - s.OriginFrame
		if s.StartFrame != nil {
			s.StartFrame = new(*s.StartFrame + shift)
		}
		if s.EndFrame != nil {
			s.EndFrame = new(*s.EndFrame + shift)
		}
		s.OriginFrame = origin
		syncMS := Milliseconds(origin)
		// Pad earlier recordings rather than losing anything before a cue.
		for i := range s.Tracks {
			t := &s.Tracks[i]
			t.PaddingFrames = origin - *s.CueFrames[i]
			t.OffsetMS = syncMS - t.Sound.SyncMS
		}
		var cue Marker
		if !s.Solo() {
			cue = s.syncMarker(syncMS)
			s.Markers = append(s.Markers, cue)
		}
		// A manual cue may fall anywhere, including after a useful passage.
		for _, m := range sharedMarkers(s.Tracks) {
			if m.StartMS < cue.EndMS && m.EndMS > syncMS && m.Kind == OverlapMarker {
				continue // Do not flag the shared count as an interruption.
			}
			s.Markers = append(s.Markers, m)
		}
	}
	s.Markers = append(s.Markers, SpeakerMarkers(s.Tracks)...)
	slices.SortStableFunc(s.Markers, func(a, b Marker) int { return cmp.Compare(a.StartMS, b.StartMS) })
	return s.CheckBounds(s.frameLimit())
}

// Analysis truncates duration to ms. Check again after decoding.
func (s *Session) frameLimit() int {
	var upper int
	for _, t := range s.Tracks {
		upper = max(upper, t.PaddingFrames+Frame(t.Sound.DurationMS+1)+1)
	}
	return upper
}

func (s *Session) syncMarker(at int64) Marker {
	// Keep a short span for a clap. Include the rest of a spoken cue where
	// the sound continues, without requiring words on any microphone.
	end := at + 1
	for _, t := range s.Tracks {
		from := t.Sound.SyncMS / 10
		var quiet int
		for j := from; j < min(int64(len(t.Sound.Levels)), from+100); j++ {
			if t.Sound.Levels[j] < -50 {
				quiet++
				if quiet >= 10 {
					break
				}
				continue
			}
			quiet = 0
			end = max(end, min(t.Sound.DurationMS, (j+1)*10)+t.OffsetMS)
		}
	}
	return Marker{Kind: SyncMarker, Speaker: -1, StartMS: at, EndMS: end}
}

func (s *Session) DurationMS() int64 {
	var end int64
	for _, t := range s.Tracks {
		end = max(end, t.Sound.DurationMS+t.OffsetMS)
	}
	return end
}

// CheckBounds validates the programme without trimming any source. If a
// cue is cleared, keep the bounds dormant until the tracks line up again.
func (s *Session) CheckBounds(length int) error {
	if !s.Synced() {
		// The exact padding is unknown until sync returns. The previous
		// origin is the most padding any microphone could have had.
		length = s.OriginFrame + s.frameLimit()
	}
	start, end := 0, length
	origin := s.OriginFrame
	for _, c := range s.Cuts {
		if c.MuteTrack < 0 || c.MuteTrack > len(s.Tracks) {
			return fmt.Errorf("unknown microphone %d for mute", c.MuteTrack)
		}
		if c.StartFrame < -origin || c.EndFrame > end-origin || c.StartFrame >= c.EndFrame {
			return fmt.Errorf("cut falls outside the recordings")
		}
	}
	if s.EndFrame != nil {
		if *s.EndFrame > end {
			return fmt.Errorf("programme end falls outside the recordings")
		}
		end = *s.EndFrame
	}
	if s.StartFrame != nil {
		start = *s.StartFrame
	}
	if start < 0 || start >= end {
		return locale.Error(i18n.Message{
			ID:          "set-start-before-end",
			Description: "Start and End are the markers at the start and the end of the episode.",
			Other:       "set Start before End",
		})
	}
	return nil
}
