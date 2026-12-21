package desktop

import (
	"context"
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
	edits      []edit
	peaks      [][]float32
	musicPeaks []float32
	player     *audio.Player
	stream     *io.SectionReader
}

type mix struct {
	tracks     [][]int16
	peak       int
	parts      []render.Passage
	placements []render.Placement
	music      [][][]float32
	channels   int
	gain       float64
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
	p.Apply(nil)
	return p
}

func (p *playback) Apply(edits []edit) {
	_ = p.ApplySession(edits, nil)
}

// Keep speech editable when a clip cannot be loaded or a break needs repair.
func (p *playback) ApplySession(edits []edit, s *review.Session) error {
	var err error
	if s != nil {
		err = s.Music.Check(context.Background())
	}
	withMusic := s != nil && err == nil && render.MusicRate(s.Music) > 0
	position, output := 0, 0
	if p.player != nil {
		p.player.PauseAndStopReading()
		if !withMusic && len(p.music) == 0 && slices.Equal(edits, p.edits) {
			return err
		}
		output = p.OutputPosition()
		position = p.SourceTime(output)
	}
	p.edits = slices.Clone(edits)
	frames := p.applyEdits(edits)
	p.placements, p.music, p.musicPeaks = nil, nil, nil
	if withMusic {
		var a render.Arrangement
		a, err = render.Arrange(s, p.parts, playbackRate)
		if err == nil {
			var music [][][]float32
			music, err = render.LoadMusic(context.Background(), a.Clips, playbackRate)
			if err == nil {
				p.parts, frames = a.Parts, a.Frames
				p.placements, p.music = a.Clips, music
				p.channels = s.Music.OutputChannels()
			}
		}
	}
	blocks := (frames + peakBlock - 1) / peakBlock
	for i, peaks := range p.peaks {
		p.peaks[i] = slices.Grow(peaks[:0], blocks)[:blocks]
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
	if len(p.music) != 0 {
		p.musicPeaks = make([]float32, blocks)
		p.gain = p.musicGain(frames)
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
	if p.MusicOnly(output) && p.SourceTime(output) == position {
		p.SeekOutput(output)
	} else {
		p.Seek(position)
	}
	return err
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

func (m *mix) sample(part render.Passage, out int) (float64, float64) {
	src := part.Start + out - part.Output
	sum := 0
	for _, speaker := range part.Speakers {
		sum += int(m.tracks[speaker][src])
	}
	if len(m.music) == 0 {
		value := float32(min(m.peak, max(-m.peak, sum))) / float32(m.peak)
		voice := float64(value * float32(part.Gain(src)))
		return voice, voice
	}
	voice := float64(sum) / 32768 * part.Gain(src)
	return render.AddMusic(voice, m.placements, m.music, out, m.channels)
}

func (p *playback) musicGain(frames int) float64 {
	for i, placement := range p.placements {
		for j := range p.music[i][0] {
			out := placement.Output + j
			left, right := render.AddMusic(0, p.placements, p.music, out, p.channels)
			block := out / peakBlock
			p.musicPeaks[block] = max(p.musicPeaks[block], float32(math.Abs(left)), float32(math.Abs(right)))
		}
	}
	// Skip blocks that cannot clip even if every peak coincides. Allow one
	// preview sample step per lane for rounding in the waveform cache.
	peak := 1.0
	for block, music := range p.musicPeaks {
		bound := float64(music) + float64(len(p.peaks)+1)/32768
		for _, peaks := range p.peaks {
			bound += float64(peaks[block])
		}
		if bound < 1 {
			continue
		}
		stop := min(frames, (block+1)*peakBlock)
		for out := block * peakBlock; out < stop; {
			part := p.partAt(out)
			for end := min(stop, part.Output+part.End-part.Start); out < end; out++ {
				left, right := p.sample(part, out)
				peak = max(peak, math.Abs(left), math.Abs(right))
			}
		}
	}
	return 1 / peak
}

// Each player reads one stereo float32 frame at a time.
func (m mix) ReadAt(dst []byte, offset int64) (int, error) {
	var frame [8]byte
	n := 0
	for n < len(dst) {
		pos := offset + int64(n)
		out := int(pos / 8)
		if pos < 0 || out >= m.parts[len(m.parts)-1].Output {
			return n, io.EOF
		}
		part := m.partAt(out)
		for end := part.Output + part.End - part.Start; out < end && n < len(dst); out++ {
			left, right := m.sample(part, out)
			if len(m.music) != 0 {
				left, right = left*m.gain, right*m.gain
			}
			binary.LittleEndian.PutUint32(frame[:], math.Float32bits(float32(left)))
			binary.LittleEndian.PutUint32(frame[4:], math.Float32bits(float32(right)))
			n += copy(dst[n:], frame[(offset+int64(n))%8:])
		}
	}
	return n, nil
}

func (p *playback) OutputTime(source int) int {
	i := sort.Search(len(p.parts)-1, func(i int) bool { return p.parts[i].End > source })
	part := p.parts[i]
	return part.Output + max(0, min(source, part.End)-part.Start)
}

// SpeechEnd maps an exclusive selection edge before any inserted music.
// OutputTime at the same source frame resumes after the lead-in or outro.
func (p *playback) SpeechEnd(source int) int {
	i := sort.Search(len(p.parts), func(i int) bool { return p.parts[i].Start >= source })
	if i == 0 {
		return 0
	}
	part := p.parts[i-1]
	return part.Output + min(source, part.End) - part.Start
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
	i := sort.Search(len(m.parts)-1, func(i int) bool {
		part := m.parts[i]
		return part.Output+part.End-part.Start > output
	})
	part := m.parts[i]
	// Inserted time carries no speech. Keep the source clock at the next anchor.
	if output < part.Output {
		part.End, part.Speakers = part.Start, nil
	}
	return part
}

func (p *playback) MusicOnly(out int) bool {
	return out >= 0 && out < p.partAt(out).Output
}

func (p *playback) Seek(source int) {
	p.SeekOutput(p.OutputTime(source))
}

func (p *playback) SeekOutput(out int) {
	out = max(0, min(out, p.parts[len(p.parts)-1].Output))
	// Round up because SetPosition rounds down to the preceding sample.
	offset := (time.Duration(out)*time.Second + playbackRate - 1) / playbackRate
	if err := p.player.SetPosition(offset); err != nil {
		panic(err)
	}
}

func (p *playback) Position() int {
	return p.SourceTime(p.OutputPosition())
}

func (p *playback) OutputPosition() int {
	return int((p.player.Position()*playbackRate + time.Second/2) / time.Second)
}

func (p *playback) Play() {
	if p.OutputPosition() >= p.parts[len(p.parts)-1].Output {
		p.SeekOutput(0)
	}
	p.PlayUntilOutput(p.parts[len(p.parts)-1].Output)
}

// Bound the audio stream itself so a late UI tick cannot play past End.
func (p *playback) PlayUntil(end int) {
	p.PlayUntilOutput(p.SpeechEnd(end))
}

func (p *playback) PlayUntilOutput(end int) {
	frames := min(end, p.parts[len(p.parts)-1].Output)
	if p.OutputPosition() >= frames {
		return
	}
	if limit := int64(frames) * 8; limit != p.stream.Size() {
		p.player.PauseAndStopReading()
		position := p.OutputPosition()
		*p.stream = *io.NewSectionReader(p.mix, 0, limit)
		p.SeekOutput(position)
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
