package desktop

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestMuteDoesNotInterruptAnotherVoiceAtAJoin(t *testing.T) {
	tracks := [][]int16{make([]int16, 128), make([]int16, 128)}
	for i := range tracks[0] {
		tracks[0][i], tracks[1][i] = 1200, 600
	}
	p := newPlayback(tracks, 32768)
	p.Apply([]edit{{67, 80, -1}, {83, 86, 1}})
	var audio [8]byte
	// The fourth retained frame after the cut is the first muted frame.
	if _, err := p.stream.ReadAt(audio[:], 70*8); err != nil {
		t.Fatal(err)
	}
	sample := math.Float32frombits(binary.LittleEndian.Uint32(audio[:]))
	w := waveform{editor: &editor{player: p}}
	if sample != 400.0/32768 || w.peak(0, 70, 71) != sample || w.peak(1, 70, 71) != 0 {
		t.Fatal("the mute changed the level of the other microphone")
	}
}

func TestWaveformExcludesPeakFromNeighbouringBar(t *testing.T) {
	track := make([]int16, 500)
	track[100], track[364] = 30000, 30000
	track[250] = 500
	w := waveform{editor: &editor{player: newPlayback([][]int16{track}, 32768)}}
	if w.peak(0, 101, 364) != 500.0/32768 {
		t.Fatal("a partial cache block included samples outside the visible interval")
	}
}
