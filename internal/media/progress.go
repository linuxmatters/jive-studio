package media

import (
	"image"
	"os"
	"time"
)

// Stage is the pass that is running. The interface has a text for each one.
type Stage int

const (
	NoStage Stage = iota
	PreparingFile
	PreparingMaster
	Mixing
	Encoding
	CheckingEncoders
	Analysing
	Rendering
)

// Progress is a snapshot of one pass. Zero totals mean unknown. During
// rendering Frame counts encoded frames, not pictures submitted to FFmpeg.
type Progress struct {
	Stage                     Stage
	Started                   time.Time
	Position, Duration        time.Duration
	Frame, TotalFrames        int
	Bytes                     int64
	InputRate, Rate, Channels int
	VideoCodec, AudioCodec    string
	Encoder, Device           string
	Fallback                  bool
	Bitrate, Mode             string
	Bands                     [32]float64
	Picture                   *image.RGBA
}

func (p Progress) Fraction() float64 {
	if p.TotalFrames > 0 {
		return float64(p.Frame) / float64(p.TotalFrames)
	}
	if p.Duration > 0 {
		return min(1, float64(p.Position)/float64(p.Duration))
	}
	return 0
}

// ProgrammeTime converts a count of audio samples per channel or video frames.
func ProgrammeTime(frames, rate int) time.Duration {
	return time.Duration(Frames(frames, rate, int(time.Second)))
}

// Report includes only bytes already visible in the staged file.
func (p *Progress) Report(path string, report func(Progress)) {
	if info, err := os.Stat(path); err == nil {
		p.Bytes = info.Size()
	}
	report(*p)
}
