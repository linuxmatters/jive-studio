package main

import (
	"encoding/binary"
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
	tracks [3][]int16
	peaks  [3][]float32
	source []int
	player *audio.Player
}

func newPlayback(tracks [3][]int16) *playback {
	if audio.CurrentContext() == nil {
		audio.NewContext(playbackRate)
	}
	p := &playback{tracks: tracks}
	p.Apply(nil)
	return p
}

func (p *playback) Apply(edits []edit) {
	position := 0
	if p.player != nil {
		p.player.PauseAndStopReading()
		position = p.Position()
	}
	p.player = audio.CurrentContext().NewPlayerF32FromBytes(p.mix(edits))
	p.Seek(position)
}

func (p *playback) mix(edits []edit) []byte {
	n := len(p.tracks[0])
	// Bit 0 cuts the frame. Bits 1 to 3 mute individual speakers.
	mask := make([]byte, n)
	for _, e := range edits {
		for i := max(0, e.Start); i < min(n, e.End); i++ {
			mask[i] |= 1 << (e.Speaker + 1)
		}
	}

	// Include the end position so a trailing cut still maps to the source end.
	p.source = make([]int, 0, n+1)
	for i, m := range mask {
		if m&1 == 0 {
			p.source = append(p.source, i)
		}
	}
	frames := len(p.source)
	p.source = append(p.source, n)
	for i := range p.peaks {
		p.peaks[i] = make([]float32, (frames+peakBlock-1)/peakBlock)
	}

	pcm := make([]byte, 0, frames*8)
	for out, src := range p.source[:frames] {
		var sum float32
		for speaker, track := range p.tracks {
			if mask[src]&(1<<(speaker+1)) != 0 {
				continue
			}
			sample := float32(track[src]) / 32768
			sum += sample
			block := out / peakBlock
			p.peaks[speaker][block] = max(p.peaks[speaker][block], sample, -sample)
		}
		bits := math.Float32bits(min(1, max(-1, sum)))
		pcm = binary.LittleEndian.AppendUint32(pcm, bits)
		pcm = binary.LittleEndian.AppendUint32(pcm, bits)
	}
	return pcm
}

func (p *playback) OutputTime(source int) int {
	out, _ := slices.BinarySearch(p.source, min(source, len(p.tracks[0])))
	return out
}

func (p *playback) SourceTime(output int) int {
	return p.source[min(max(output, 0), len(p.source)-1)]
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
	if len(p.source) == 1 {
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
