package review

import (
	"cmp"
	"fmt"
	"slices"
)

// Cut stores a passage relative to sync, independent of display padding.
type Cut struct{ StartMS, EndMS int64 }

// Session keeps source cues independent of the shared programme boundaries.
// A nil cue is unset. Zero is a valid point at the start of a recording.
type Session struct {
	Episode
	Title          string
	Cues           []*int64
	StartMS, EndMS *int64
	OriginMS       int64 // Last complete sync, even while replacing a missing cue.
	Cuts           []Cut
	dir            string
}

func (s *Session) initialise() error {
	s.Cues = make([]*int64, len(s.Tracks))
	var leader int64
	for _, t := range s.Tracks {
		if at := countIn(t.Words); at != 0 {
			if leader != 0 {
				return s.rebuild() // The leader is ambiguous. Use manual points.
			}
			leader = at
		}
	}
	for i, t := range s.Tracks {
		if at := spokenCue(t.Words, leader, t.Sound.Levels); at != 0 {
			s.Cues[i] = &at
		}
	}
	return s.rebuild()
}

// Synced reports whether the recordings can share a conversation clock.
func (s *Session) Synced() bool {
	return len(s.Cues) == len(s.Tracks) && !slices.Contains(s.Cues, nil)
}

// WithCue computes a new projection without mutating the playing session.
// Keep the old one until both the projection and the metadata save succeed.
func (s Session) WithCue(track int, at *int64) (*Session, error) {
	s.Cues = slices.Clone(s.Cues)
	s.Cues[track] = at
	s.Tracks = slices.Clone(s.Tracks)
	if err := s.rebuild(); err != nil {
		return nil, err
	}
	return &s, nil
}

func (s *Session) rebuild() error {
	if len(s.Tracks) < 2 || len(s.Cues) != len(s.Tracks) {
		return fmt.Errorf("need one sync point per recording")
	}
	var syncMS int64
	for i, at := range s.Cues {
		t := &s.Tracks[i]
		t.Sound.SyncMS, t.OffsetMS = 0, 0
		if at != nil {
			if *at < 0 || *at >= t.Sound.DurationMS {
				return fmt.Errorf("choose a point inside %s's recording", t.Name)
			}
			t.Sound.SyncMS = *at
			syncMS = max(syncMS, *at)
		}
	}

	s.Markers = nil
	if s.Synced() {
		// The display starts at the earliest recording, but the programme
		// stays relative to the shared cue when that display origin moves.
		if s.StartMS != nil {
			s.StartMS = new(*s.StartMS + (syncMS - s.OriginMS))
		}
		if s.EndMS != nil {
			s.EndMS = new(*s.EndMS + (syncMS - s.OriginMS))
		}
		s.OriginMS = syncMS
		// Pad earlier recordings rather than losing anything before a cue.
		for i := range s.Tracks {
			t := &s.Tracks[i]
			t.OffsetMS = syncMS - t.Sound.SyncMS
		}
		cue := s.syncMarker(syncMS)
		s.Markers = append(s.Markers, cue)
		// A manual cue may fall anywhere, including after a useful passage.
		for _, m := range sharedMarkers(s.Tracks, 0) {
			if m.StartMS < cue.EndMS && m.EndMS > syncMS && m.Kind == "Overlap" {
				continue // Do not flag the shared count as an interruption.
			}
			s.Markers = append(s.Markers, m)
		}
	}
	s.Markers = append(s.Markers, SpeakerMarkers(s.Tracks)...)
	slices.SortStableFunc(s.Markers, func(a, b Marker) int { return cmp.Compare(a.StartMS, b.StartMS) })
	return s.CheckBounds()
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
	return Marker{Kind: "Sync", Speaker: -1, StartMS: at, EndMS: end}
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
func (s *Session) CheckBounds() error {
	if !s.Synced() {
		return nil
	}
	start, end := int64(0), s.DurationMS()
	for _, c := range s.Cuts {
		if c.StartMS < -s.OriginMS || c.EndMS > end-s.OriginMS || c.StartMS >= c.EndMS {
			return fmt.Errorf("cut falls outside the recordings")
		}
	}
	if s.EndMS != nil {
		if *s.EndMS > end {
			return fmt.Errorf("programme end falls outside the recordings")
		}
		end = *s.EndMS
	}
	if s.StartMS != nil {
		start = *s.StartMS
	}
	if start < 0 || start >= end {
		return fmt.Errorf("set Start before End")
	}
	return nil
}
