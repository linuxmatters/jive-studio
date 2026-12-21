// Package review prepares a read-only episode from saved presenter transcripts.
package review

import "github.com/linuxmatters/jive-studio/internal/transcription"

// Sound records the source clock, before synchronising presenters.
type Sound struct {
	Levels     []float64 `json:"-"` // dBFS per 10 ms block
	SyncMS     int64
	DurationMS int64
}

// Track retains source timings. Add OffsetMS to move to the episode clock.
type Track struct {
	Name          string
	File          string
	OffsetMS      int64
	PaddingFrames int `json:"-"` // Exact playback delay. OffsetMS is for analysis.
	Words         []transcription.Word
	Preparation   transcription.Preparation `json:",omitzero"`
	Sound         Sound
}

// Marker points at a candidate on the shared clock, never an edit decision.
type Marker struct {
	Kind           string
	Speaker        int
	StartMS, EndMS int64
	RepeatStartMS  int64 `json:",omitempty"`
	RepeatEndMS    int64 `json:",omitempty"`
}

// Episode contains no audio. File names refer to the original processed tracks.
type Episode struct {
	Tracks      []Track
	Markers     []Marker
	OriginFrame int `json:"-"` // Last complete sync, even while replacing a cue.
}
