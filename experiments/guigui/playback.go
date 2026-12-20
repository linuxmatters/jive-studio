package main

import (
	"encoding/binary"
	"io"
	"math"
	"slices"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

const (
	playbackRate = 22050
	peakBlock    = 220
)

type edit struct {
	Start, End, Speaker int
}

type playback struct {
	mix
	peaks  [3][]float32
	player *audio.Player
}

type mix struct {
	tracks [3][]int16
	peak   int
	source []int // Nil for an unedited mix.
	mask   []byte
}

func newPlayback(tracks [3][]int16, peak int) *playback {
	if audio.CurrentContext() == nil {
		audio.NewContext(playbackRate)
	}
	p := &playback{mix: mix{tracks: tracks, peak: peak}}
	p.Apply(nil)
	return p
}

func (p *playback) Apply(edits []edit) {
	position := 0
	if p.player != nil {
		p.player.PauseAndStopReading()
		if len(edits) == 0 && p.source == nil {
			return
		}
		position = p.Position()
	}
	player, err := audio.CurrentContext().NewPlayerF32(p.stream(edits))
	if err != nil {
		panic(err)
	}
	p.player = player
	p.Seek(position)
}

func (p *playback) stream(edits []edit) *io.SectionReader {
	p.applyEdits(edits)
	frames := p.OutputTime(len(p.tracks[0]))
	for speaker := range p.tracks {
		peaks := make([]float32, (frames+peakBlock-1)/peakBlock)
		for block := range peaks {
			peak := 0
			for out := block * peakBlock; out < min(frames, (block+1)*peakBlock); out++ {
				sample := p.sample(speaker, p.SourceTime(out))
				peak = max(peak, sample, -sample)
			}
			peaks[block] = float32(peak) / 32768
		}
		p.peaks[speaker] = peaks
	}
	return io.NewSectionReader(p.mix, 0, int64(frames)*8)
}

func (p *playback) applyEdits(edits []edit) {
	if len(edits) == 0 {
		p.source, p.mask = nil, nil
		return
	}
	n := len(p.tracks[0])
	// Bit 0 cuts the frame. Bits 1 to 3 mute individual speakers.
	p.mask = make([]byte, n)
	for _, e := range edits {
		for i := max(0, e.Start); i < min(n, e.End); i++ {
			p.mask[i] |= 1 << (e.Speaker + 1)
		}
	}

	// Include the end position so a trailing cut still maps to the source end.
	p.source = make([]int, 0, n+1)
	for i, m := range p.mask {
		if m&1 == 0 {
			p.source = append(p.source, i)
		}
	}
	p.source = append(p.source, n)
}

func (m *mix) sample(speaker, src int) int {
	if m.mask != nil && m.mask[src]&(1<<(speaker+1)) != 0 {
		return 0
	}
	return int(m.tracks[speaker][src])
}

// Each player reads a snapshot of the mix, one stereo float32 frame at a time.
func (m mix) ReadAt(dst []byte, offset int64) (int, error) {
	var frame [8]byte
	n := 0
	for n < len(dst) {
		pos := offset + int64(n)
		src := m.SourceTime(int(pos / 8))
		if pos < 0 || src == len(m.tracks[0]) {
			return n, io.EOF
		}
		sum := 0
		for speaker := range m.tracks {
			sum += m.sample(speaker, src)
		}
		bits := math.Float32bits(float32(min(m.peak, max(-m.peak, sum))) / float32(m.peak))
		binary.LittleEndian.PutUint32(frame[:], bits)
		binary.LittleEndian.PutUint32(frame[4:], bits)
		n += copy(dst[n:], frame[pos%8:])
	}
	return n, nil
}

func (p *playback) OutputTime(source int) int {
	if p.source == nil {
		return min(max(source, 0), len(p.tracks[0]))
	}
	out, _ := slices.BinarySearch(p.source, min(source, len(p.tracks[0])))
	return out
}

func (m *mix) SourceTime(output int) int {
	if m.source == nil {
		return min(max(output, 0), len(m.tracks[0]))
	}
	return m.source[min(max(output, 0), len(m.source)-1)]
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
	if p.OutputTime(len(p.tracks[0])) == 0 {
		return
	}
	if p.Position() == len(p.tracks[0]) {
		p.Seek(0)
	}
	p.player.Play()
}

func (p *playback) Pause() {
	p.player.Pause()
}

func (p *playback) Playing() bool {
	return p.player.IsPlaying()
}
