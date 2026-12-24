// Package review prepares and stores aligned recordings, transcripts and edits.
package review

import (
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

// Sound records the source clock, before synchronising presenters.
type Sound struct {
	Levels     []float64 `json:"-"` // dBFS per 10 ms block
	SyncMS     int64
	DurationMS int64
}

// Track retains source timings. Add OffsetMS to move to the episode clock.
type Track struct {
	Name          string
	File          string // The original file name, with its path before the first save.
	audio         media.Source
	OffsetMS      int64
	PaddingFrames int `json:"-"` // Exact playback delay. OffsetMS is for analysis.
	Words         []transcription.Word
	Preparation   transcription.Preparation `json:",omitzero"`
	Sound         Sound
}

// Source reads the audio from the project, or from the original recording
// before the first save.
func (t Track) Source() media.Source {
	if t.audio != nil {
		return t.audio
	}
	return media.File(t.File)
}

// Language is the language of the transcript, as a code such as "en".
func (e Episode) Language() string {
	if len(e.Tracks) == 0 || e.Tracks[0].Preparation.Language == "" {
		return "en" // Studio knew no other language before it saved this.
	}
	return e.Tracks[0].Preparation.Language
}

// Kinds of marker. A project stores these values, so the interface has its own
// names for them.
const (
	SyncMarker       = "Sync"
	PauseMarker      = "Pause"
	RestartMarker    = "Restart"
	RepetitionMarker = "Repetition"
	HesitationMarker = "Hesitation"
	OverlapMarker    = "Overlap"
	SoundMarker      = "Sound"
)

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
