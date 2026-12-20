package main

import (
	"cmp"
	"encoding/binary"
	"io"
	"math"
	"slices"
	"sort"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/linuxmatters/jive-studio/internal/review"
)

const (
	playbackRate = review.PlaybackRate
	peakBlock    = 220
)

type edit struct {
	Start, End, Speaker int
}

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
	parts  []passage
}

// A retained source interval with the same audible speakers throughout.
type passage struct {
	start, end, output int
	speakers           []int
	left, right        int // Source limits of the continuous run, including through mutes.
}

// Apply the same half-millisecond ramp to every microphone. The nearest
// frame keeps 1/12 of its level. Never borrow samples from the cut.
const rampFrames = 11

func (p passage) gain(src int) float32 {
	distance := min(rampFrames+1, src-p.left+1, p.right-src)
	return float32(distance) / (rampFrames + 1)
}

func (p passage) peak(samples []int16, from, to int) float32 {
	if from < p.left+rampFrames || to > p.right-rampFrames {
		var peak float32
		for i := from; i < to; i++ {
			s := int(samples[i])
			peak = max(peak, float32(max(s, -s))*p.gain(i))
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
		for _, speaker := range part.speakers {
			peaks := p.peaks[speaker]
			for src, out := part.start, part.output; src < part.end; {
				n := min(part.end-src, peakBlock-out%peakBlock)
				// A block can span several edits.
				block := out / peakBlock
				peaks[block] = max(peaks[block], part.peak(p.tracks[speaker], src, src+n))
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
	type edge struct {
		at, speaker, delta int
	}
	n := len(p.tracks[0])
	edges := make([]edge, 0, 2*len(edits)+1)
	for _, e := range edits {
		start, end := max(0, e.Start), min(n, e.End)
		if start < end && e.Speaker >= -1 && e.Speaker < len(p.tracks) {
			edges = append(edges, edge{start, e.Speaker, 1}, edge{end, e.Speaker, -1})
		}
	}
	slices.SortFunc(edges, func(a, b edge) int { return cmp.Compare(a.at, b.at) })
	edges = append(edges, edge{at: n})

	// Count overlaps so ending one cut or mute cannot undo another.
	// Index zero counts shared cuts. The remaining indices count mutes.
	active := make([]int, len(p.tracks)+1)
	p.parts = p.parts[:0]
	start, output := 0, 0
	for _, e := range edges {
		if start < e.at && active[0] == 0 {
			part := passage{start: start, end: e.at, output: output}
			for i := range p.tracks {
				if active[i+1] == 0 {
					part.speakers = append(part.speakers, i)
				}
			}
			p.parts = append(p.parts, part)
			output += e.at - start
		}
		active[e.speaker+1] += e.delta
		start = e.at
	}
	// A mute can split a ramp. Only a jump in source time starts a new
	// run. Extend the outer edges so one-sided trims have no ramp.
	for i := 0; i < len(p.parts); {
		j := i + 1
		for j < len(p.parts) && p.parts[j-1].end == p.parts[j].start {
			j++
		}
		left, right := p.parts[i].start, p.parts[j-1].end
		if i == 0 {
			left -= rampFrames
		}
		if j == len(p.parts) {
			right += rampFrames
		}
		for ; i < j; i++ {
			p.parts[i].left, p.parts[i].right = left, right
		}
	}
	// Even a trailing cut must map the end of playback to the source end.
	p.parts = append(p.parts, passage{start: n, end: n, output: output})
	return output
}

// Each player reads one stereo float32 frame at a time.
func (m mix) ReadAt(dst []byte, offset int64) (int, error) {
	var frame [8]byte
	n := 0
	for n < len(dst) {
		pos := offset + int64(n)
		part := m.partAt(int(pos / 8))
		if pos < 0 || part.start == part.end {
			return n, io.EOF
		}
		for src := part.start + int(pos/8) - part.output; src < part.end && n < len(dst); src++ {
			sum := 0
			for _, speaker := range part.speakers {
				sum += int(m.tracks[speaker][src])
			}
			value := float32(min(m.peak, max(-m.peak, sum))) / float32(m.peak)
			bits := math.Float32bits(value * part.gain(src))
			binary.LittleEndian.PutUint32(frame[:], bits)
			binary.LittleEndian.PutUint32(frame[4:], bits)
			n += copy(dst[n:], frame[(offset+int64(n))%8:])
		}
	}
	return n, nil
}

func (p *playback) OutputTime(source int) int {
	i := sort.Search(len(p.parts)-1, func(i int) bool { return p.parts[i].end >= source })
	part := p.parts[i]
	return part.output + max(0, min(source, part.end)-part.start)
}

func (m *mix) SourceTime(output int) int {
	src, _ := m.sourceAt(output)
	return src
}

func (m *mix) sourceAt(output int) (int, []int) {
	part := m.partAt(output)
	return part.start + min(max(0, output-part.output), part.end-part.start), part.speakers
}

func (m *mix) partAt(output int) passage {
	i := sort.Search(len(m.parts)-1, func(i int) bool { return m.parts[i+1].output > output })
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
