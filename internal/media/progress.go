package media

import (
	"image"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Progress is a snapshot of one pass. Zero totals mean unknown. During
// rendering Frame counts encoded frames, not pictures submitted to FFmpeg.
type Progress struct {
	Stage                     string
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

// WatchFFmpeg consumes complete progress records on the command's stdout
// copy goroutine. Wait joins that goroutine before the caller publishes.
func WatchFFmpeg(cmd *exec.Cmd, update func(frame int, position time.Duration)) {
	cmd.Args = append(cmd.Args, "-stats_period", "0.06", "-progress", "pipe:1")
	cmd.Stdout = &progressWriter{update: update}
}

type progressWriter struct {
	pending  string
	frame    int
	position time.Duration
	update   func(int, time.Duration)
}

func (w *progressWriter) Write(data []byte) (int, error) {
	w.pending += string(data)
	for {
		line, rest, ok := strings.Cut(w.pending, "\n")
		if !ok {
			return len(data), nil
		}
		w.pending = rest
		key, value, _ := strings.Cut(line, "=")
		switch key {
		case "frame":
			if n, err := strconv.Atoi(strings.TrimSpace(value)); err == nil {
				w.frame = n
			}
		case "out_time_us":
			if us, err := strconv.ParseInt(value, 10, 64); err == nil && us > 0 {
				w.position = time.Duration(us) * time.Microsecond
			}
		case "progress":
			w.update(w.frame, w.position)
		}
	}
}
