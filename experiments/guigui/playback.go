package desktop

import (
	"encoding/binary"
	"io"
	"math"
	"slices"
	"sort"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
)

const (
	playbackRate = review.PlaybackRate
	peakBlock    = 220
)

type edit render.Edit

type playback struct {
	mix
	edits  []edit
	peaks  [][]float32
	player *audio.Player
	stream *io.SectionReader
}

type mix struct {
	tracks [][]int16
	peak   int
	parts  []render.Passage
}

func passagePeak(p render.Passage, samples []int16, from, to int) float32 {
	if p.Gain(from) < 1 || p.Gain(to-1) < 1 {
		var peak float32
		for i := from; i < to; i++ {
			s := int(samples[i])
			peak = max(peak, float32(max(s, -s))*float32(p.Gain(i)))
		}
		return peak / 32768
	}
	var low, high int16
	for _, sample := range samples[from:to] {
		low, high = min(low, sample), max(high, sample)
	}
	return float32(max(-int(low), int(high))) / 32768
}

func newPlayback(tracks [][]int16, peak int) *playback {
	if audio.CurrentContext() == nil {
		audio.NewContext(playbackRate)
	}
	p := &playback{mix: mix{tracks: tracks, peak: peak}}
	p.peaks = make([][]float32, len(tracks))
	for i, samples := range tracks {
		p.peaks[i] = make([]float32, (len(samples)+peakBlock-1)/peakBlock)
	}
	p.Apply(nil)
	return p
}

func (p *playback) Apply(edits []edit) {
	position := 0
	if p.player != nil {
		p.player.PauseAndStopReading()
		if slices.Equal(edits, p.edits) {
			return
		}
		position = p.Position()
	}
	p.edits = slices.Clone(edits)
	frames := p.applyEdits(edits)
	for i := range p.peaks {
		p.peaks[i] = p.peaks[i][:(frames+peakBlock-1)/peakBlock]
		clear(p.peaks[i])
	}
	for _, part := range p.parts {
		for _, speaker := range part.Speakers {
			peaks := p.peaks[speaker]
			for src, out := part.Start, part.Output; src < part.End; {
				n := min(part.End-src, peakBlock-out%peakBlock)
				// A block can span several edits.
				block := out / peakBlock
				peaks[block] = max(peaks[block], passagePeak(part, p.tracks[speaker], src, src+n))
				src += n
				out += n
			}
		}
	}
	stream := io.NewSectionReader(p.mix, 0, int64(frames)*8)
	if p.player == nil {
		p.stream = stream
		player, err := audio.CurrentContext().NewPlayerF32(p.stream)
		if err != nil {
			panic(err)
		}
		p.player = player
	} else {
		*p.stream = *stream
	}
	p.Seek(position)
}

func (p *playback) applyEdits(edits []edit) int {
	decisions := make([]render.Edit, len(edits))
	for i, e := range edits {
		decisions[i] = render.Edit(e)
	}
	var frames int
	p.parts, frames = render.Plan(len(p.tracks[0]), len(p.tracks), playbackRate, decisions)
	return frames
}

// Each player reads one stereo float32 frame at a time.
func (m mix) ReadAt(dst []byte, offset int64) (int, error) {
	var frame [8]byte
	n := 0
	for n < len(dst) {
		pos := offset + int64(n)
		part := m.partAt(int(pos / 8))
		if pos < 0 || part.Start == part.End {
			return n, io.EOF
		}
		for src := part.Start + int(pos/8) - part.Output; src < part.End && n < len(dst); src++ {
			sum := 0
			for _, speaker := range part.Speakers {
				sum += int(m.tracks[speaker][src])
			}
			value := float32(min(m.peak, max(-m.peak, sum))) / float32(m.peak)
			bits := math.Float32bits(value * float32(part.Gain(src)))
			binary.LittleEndian.PutUint32(frame[:], bits)
			binary.LittleEndian.PutUint32(frame[4:], bits)
			n += copy(dst[n:], frame[(offset+int64(n))%8:])
		}
	}
	return n, nil
}

func (p *playback) OutputTime(source int) int {
	i := sort.Search(len(p.parts)-1, func(i int) bool { return p.parts[i].End >= source })
	part := p.parts[i]
	return part.Output + max(0, min(source, part.End)-part.Start)
}

func (m *mix) SourceTime(output int) int {
	src, _ := m.sourceAt(output)
	return src
}

func (m *mix) sourceAt(output int) (int, []int) {
	part := m.partAt(output)
	return part.Start + min(max(0, output-part.Output), part.End-part.Start), part.Speakers
}

func (m *mix) partAt(output int) render.Passage {
	i := sort.Search(len(m.parts)-1, func(i int) bool { return m.parts[i+1].Output > output })
	return m.parts[i]
}

func (p *playback) Seek(source int) {
	// Round up because SetPosition rounds down to the preceding sample.
	offset := (time.Duration(p.OutputTime(source))*time.Second + playbackRate - 1) / playbackRate
	if err := p.player.SetPosition(offset); err != nil {
		panic(err)
	}
}

func (p *playback) Position() int {
	out := (p.player.Position()*playbackRate + time.Second/2) / time.Second
	return p.SourceTime(int(out))
}

func (p *playback) Play() {
	if p.Position() == len(p.tracks[0]) {
		p.Seek(0)
	}
	p.PlayUntil(len(p.tracks[0]))
}

// Bound the audio stream itself so a late UI tick cannot play past End.
func (p *playback) PlayUntil(end int) {
	frames := p.OutputTime(end)
	if p.OutputTime(p.Position()) >= frames {
		return
	}
	if limit := int64(frames) * 8; limit != p.stream.Size() {
		p.player.PauseAndStopReading()
		*p.stream = *io.NewSectionReader(p.mix, 0, limit)
		p.Seek(p.Position())
	}
	p.player.Play()
}

func (p *playback) Pause() {
	// Clear the device's play request even at EOF. Otherwise a seek after
	// a bounded preview can restart playback without pressing Play.
	p.player.PauseAndStopReading()
}

func (p *playback) Playing() bool {
	return p.player.IsPlaying()
}
