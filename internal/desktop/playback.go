package desktop

import (
	"context"
	"encoding/binary"
	"io"
	"math"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
)

const (
	playbackRate = review.PlaybackRate
	peakBlock    = 440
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
	tracks       [][]int16
	programme    span // Output frames, including the intro and outro.
	parts        []render.Passage
	placements   []render.Placement
	music        [][][]float32
	channels     int
	gain         float64
	auditionGain float64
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

func newPlayback(tracks [][]int16) *playback {
	if audio.CurrentContext() == nil {
		audio.NewContext(playbackRate)
	}
	p := &playback{mix: mix{tracks: tracks}}
	p.Apply(nil)
	return p
}

func (p *playback) Apply(edits []edit) {
	_ = p.ApplySession(edits, nil)
}

// Keep speech editable when a clip cannot be loaded or a break needs repair.
func (p *playback) ApplySession(edits []edit, s *review.Session) error {
	position, output := 0, 0
	if p.player != nil {
		p.player.PauseAndStopReading()
		output = p.OutputPosition()
		position = p.SourceTime(output)
	}
	// Moving Start or End without music needs new gain, not new waveforms.
	var err error
	hasMusic := s != nil && !s.Music.IsZero()
	if p.player == nil || hasMusic || len(p.music) != 0 || !slices.Equal(edits, p.edits) {
		err = p.rebuild(edits, s)
	}
	start, end := programmeBounds(s, len(p.tracks[0]))
	p.programme = span{p.OutputTime(start), p.OutputTime(end)}
	for _, clip := range p.placements {
		p.programme.start = min(p.programme.start, clip.Output)
	}
	frames := p.parts[len(p.parts)-1].Output
	p.setGain(frames)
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

func (p *playback) rebuild(edits []edit, s *review.Session) error {
	p.edits = slices.Clone(edits)
	frames := p.applyEdits(edits)
	p.placements, p.music = nil, nil
	var err error
	if s != nil {
		err = s.Music.Check(context.Background())
	}
	if s != nil && err == nil && render.MusicRate(s.Music) > 0 {
		var a render.Arrangement
		a, err = render.Arrange(s, p.parts, playbackRate)
		if err == nil {
			var music [][][]float32
			music, err = render.LoadMusic(context.Background(), s, a.Clips, playbackRate)
			if err == nil {
				p.parts, frames = a.Parts, a.Frames
				p.placements, p.music = a.Clips, music
				p.channels = s.Music.OutputChannels()
			}
		}
	}
	p.cachePeaks(frames)
	return err
}

func (p *playback) cachePeaks(frames int) {
	blocks := (frames + peakBlock - 1) / peakBlock
	if p.peaks == nil {
		p.peaks = make([][]float32, len(p.tracks))
	}
	// Every edit repeats this over the whole recording, so use one thread each.
	var lanes sync.WaitGroup
	for speaker := range p.peaks {
		peaks := slices.Grow(p.peaks[speaker][:0], blocks)[:blocks]
		p.peaks[speaker] = peaks
		lanes.Go(func() {
			clear(peaks)
			for _, part := range p.parts {
				if !slices.Contains(part.Speakers, speaker) {
					continue
				}
				for src, out := part.Start, part.Output; src < part.End; {
					n := min(part.End-src, peakBlock-out%peakBlock)
					// A block can span several edits.
					block := out / peakBlock
					peaks[block] = max(peaks[block], passagePeak(part, p.tracks[speaker], src, src+n))
					src += n
					out += n
				}
			}
		})
	}
	lanes.Wait()
	p.musicPeaks = nil
	if len(p.music) != 0 {
		p.musicPeaks = make([]float32, blocks)
	}
	for i, placement := range p.placements {
		for j := range p.music[i][0] {
			out := placement.Output + j
			left, right := render.AddMusic(0, p.placements, p.music, out, p.channels)
			block := out / peakBlock
			p.musicPeaks[block] = max(p.musicPeaks[block], float32(math.Abs(left)), float32(math.Abs(right)))
		}
	}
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
	voice := float64(sum) / 32768 * part.Gain(src)
	return render.AddMusic(voice, m.placements, m.music, out, m.channels)
}

func (p *playback) setGain(frames int) {
	// Skip blocks that cannot clip even if every peak coincides. Allow one
	// preview sample step per lane for rounding in the waveform cache.
	peak, outside := 1.0, 1.0
	for block := range p.peaks[0] {
		bound := float64(len(p.peaks)+1) / 32768
		if len(p.musicPeaks) != 0 {
			bound += float64(p.musicPeaks[block])
		}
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
				if out < p.programme.start || out >= p.programme.end {
					outside = max(outside, math.Abs(left), math.Abs(right))
				} else {
					peak = max(peak, math.Abs(left), math.Abs(right))
				}
			}
		}
	}
	// A selected count-in must still be safe to audition, but its peak
	// must never attenuate the programme.
	p.gain = 1 / peak
	p.auditionGain = 1 / max(peak, outside)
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
			gain := m.gain
			if out < m.programme.start || out >= m.programme.end {
				gain = m.auditionGain
			}
			binary.LittleEndian.PutUint32(frame[:], math.Float32bits(float32(left*gain)))
			binary.LittleEndian.PutUint32(frame[4:], math.Float32bits(float32(right*gain)))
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
