package desktop

import (
	"image"
	"image/color"
	"slices"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/linuxmatters/jive-studio/internal/render"
)

var (
	syncColour  = rgb(0x79caff)
	startColour = rgb(0x89eaa9)
	endColour   = rgb(0xff8fa3)
	musicColour = rgb(0xe6a2ce)
)

// A vertical strip covers one row, up to the start of the next turn.
// The horizontal waveform shows the full demo or a passage of the review.
type waveform struct {
	guigui.DefaultWidget
	*editor
	vertical        bool
	showMusic       bool // Shared across vertical strips to keep microphones aligned.
	start, end, out int  // Output frames. The source clock stops during inserted music.
	now             int  // Source frame for sync handles.
	rect            image.Rectangle
	hover           int // Pixel along the time axis, or -1 outside the waveform.
	hotCue          int // Microphone under the pointer, or -1 away from a handle.
	gripRadius      int
}

func (w *waveform) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	k.WriteBool(w.vertical)
	k.WriteBool(w.showMusic)
	k.WriteInt(w.start)
	k.WriteInt(w.end)
	k.WriteInt(w.now)
	k.WriteInt(w.out)
	k.WriteInt(w.generation)
	k.WriteInt(w.selectedTrack)
	k.WriteBool(w.cueDrag)
	k.WriteInt(w.reviewIndex)
	k.WriteInt(w.secondAttempt.start)
	k.WriteInt(w.from)
	k.WriteInt(w.to)
	k.WriteInt(w.window.start)
	k.WriteInt(w.window.end)
}

// A hesitation would be narrower than one pixel on a whole-episode
// overview. Keep both edges and the preview in view, without sliding the
// waveform under the pointer during a drag.
func (w *waveform) framePlayhead() {
	if !w.readOnly {
		w.start, w.end = 0, w.player.OutputTime(w.length)
		return
	}
	centre, width := w.out, 12*playbackRate
	length := w.player.OutputTime(w.length)
	if w.reviewIndex >= 0 {
		m := w.displayedMarker(w.reviewIndex)
		at := w.player.OutputTime(m.Start)
		duration := max(0, w.player.SpeechEnd(m.End)-at)
		centre = at + duration/2
		width = max(width, duration+6*playbackRate)
		if w.session != nil && m.title == "Sync" && w.previewing == nil && w.now == m.Start {
			// Show the onset closely when paused, the whole count for playback.
			centre, width = at, 2*playbackRate
		}
	} else if w.out >= w.start && w.out <= w.end && w.end > 0 && w.end <= length {
		return
	}
	w.start = max(0, min(centre-width/2, length-width))
	w.end = min(length, w.start+width)
}

func (p *playback) musicBetween(start, end int) bool {
	for i, clip := range p.placements {
		if clip.Output < end && clip.Output+len(p.music[i][0]) > start {
			return true
		}
	}
	return false
}

func (p *transcript) musicInView() bool {
	if len(p.player.placements) == 0 || p.inView.start >= p.inView.end {
		return false
	}
	start, end := 0, p.player.OutputTime(p.length)
	if p.inView.start > 0 {
		start = p.player.OutputTime(p.turns[p.inView.start].start())
	}
	if p.inView.end < len(p.turns) {
		end = p.player.OutputTime(p.turns[p.inView.end].start())
	}
	return p.player.musicBetween(start, end)
}

func (w *waveform) lanes() int {
	n := len(w.player.tracks)
	if w.showMusic || !w.vertical && w.player.musicBetween(w.start, w.end) {
		n++
	}
	return n
}

func (w *waveform) Layout(c *guigui.Context, b *guigui.WidgetBounds, _ *guigui.ChildLayouter) {
	w.rect = b.Bounds()
	w.gripRadius = bw.UnitSize(c) / 4
}

// Use time first, then the microphone axis, in both layouts.
func (w *waveform) axes(p image.Point) image.Point {
	if w.vertical {
		p.X, p.Y = p.Y, p.X
	}
	return p
}

func (w *waveform) outputAt(cursor image.Point) int {
	p, size := w.axes(cursor.Sub(w.rect.Min)), w.axes(w.rect.Size())
	offset := max(0, min(p.X, size.X-1))
	return w.start + ((w.end-w.start)*offset+(size.X-1)/2)/max(1, size.X-1)
}

func (w *waveform) sample(cursor image.Point) (int, int) {
	out := w.outputAt(cursor)
	p, size := w.axes(cursor.Sub(w.rect.Min)), w.axes(w.rect.Size())
	// Invert the rounded-down lane boundaries used by Draw.
	track := ((p.Y+1)*w.lanes() - 1) / max(1, size.Y)
	if track >= len(w.player.tracks) || w.player.MusicOnly(out) {
		track = -1
	}
	return w.player.SourceTime(out), track
}

func (w *waveform) position(out int) int {
	size := w.axes(w.rect.Size()).X
	return ((out-w.start)*(size-1) + (w.end-w.start)/2) / max(1, w.end-w.start)
}

func (w *waveform) cuePoint(track int) (image.Point, bool) {
	at := w.cueSample(track)
	if at < 0 {
		return image.Point{}, false
	}
	if w.cueDrag && track == w.selectedTrack {
		at = w.now
	}
	at = w.player.OutputTime(at)
	if at < w.start || at > w.end || w.vertical && at == w.end && w.end < w.player.OutputTime(w.length) {
		return image.Point{}, false
	}
	span := w.axes(w.rect.Size()).Y
	y := (2*track + 1) * span / (2 * w.lanes())
	return image.Pt(w.position(at), y), true
}

func (w *waveform) hitCue(cursor image.Point, track int) (image.Point, bool) {
	p, ok := w.cuePoint(track)
	centre := w.rect.Min.Add(w.axes(p))
	r := w.gripRadius * 3 / 2
	return centre, ok && cursor.Sub(centre).In(image.Rect(-r, -r, r+1, r+1))
}

func (w *waveform) CursorShape(_ *guigui.Context, b *guigui.WidgetBounds) (ebiten.CursorShapeType, bool) {
	if !b.IsHitAtCursor() || w.hotCue < 0 && !w.cueDrag {
		return ebiten.CursorShapeDefault, false
	}
	if w.vertical {
		return ebiten.CursorShapeNSResize, true
	}
	return ebiten.CursorShapeEWResize, true
}

func (w *waveform) Tick(_ *guigui.Context, b *guigui.WidgetBounds) error {
	hover, hot := -1, -1
	if b.IsHitAtCursor() {
		cursor := image.Pt(ebiten.CursorPosition())
		hover = w.axes(cursor.Sub(w.rect.Min)).X
		_, track := w.sample(cursor)
		if _, hit := w.hitCue(cursor, track); hit && !w.cueDrag {
			hot = track
		}
		if _, dy := ebiten.Wheel(); !w.vertical && dy != 0 && w.session != nil && !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			out := min(w.player.OutputTime(w.length), max(0, w.out-int(dy*3*playbackRate)))
			if track < 0 || w.player.MusicOnly(out) {
				w.seekMix(out)
			} else {
				at := w.player.SourceTime(out)
				w.selectTime(at, at, track)
			}
		}
	}
	if hover != w.hover || hot != w.hotCue {
		w.hover, w.hotCue = hover, hot
		guigui.RequestRedraw(w)
	}
	return nil
}

// Only whole blocks can use the cache. A neighbouring peak must not
// enter a bar through a partial block on either side of a join.
func (w *waveform) peak(track, from, to int) float32 {
	music := track == len(w.player.tracks)
	cache := w.player.musicPeaks
	if !music {
		cache = w.player.peaks[track]
	}
	var peak float32
	for from < to {
		if from%peakBlock == 0 && to-from >= peakBlock {
			for _, v := range cache[from/peakBlock : to/peakBlock] {
				peak = max(peak, v)
			}
			from = to - to%peakBlock
			continue
		}
		if music {
			left, right := render.AddMusic(0, w.player.placements, w.player.music, from, w.player.channels)
			peak = max(peak, float32(max(left, -left, right, -right)))
			from++
			continue
		}
		part := w.player.partAt(from)
		src := part.Start + from - part.Output
		count := min(to-from, peakBlock-from%peakBlock, part.End-src)
		if count <= 0 {
			break
		}
		if slices.Contains(part.Speakers, track) {
			peak = max(peak, passagePeak(part, w.player.tracks[track], src, src+count))
		}
		from += count
	}
	return peak
}

func (w *waveform) Draw(c *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	rect := b.Bounds()
	size, span := rect.Dx(), rect.Dy()
	if w.vertical {
		size, span = span, size
	}
	fill := func(x, y, width, height int, clr color.Color) {
		if w.vertical {
			x, y, width, height = y, x, height, width
		}
		vector.FillRect(dst, float32(rect.Min.X+x), float32(rect.Min.Y+y), float32(width), float32(height), clr, false)
	}
	start, end := w.start, w.end
	if start >= end {
		return
	}
	pos := func(src int) int { return w.position(w.player.OutputTime(src)) }
	tracks := len(w.player.tracks)
	lanes := w.lanes()
	lane := func(i int) int { return i * span / lanes }
	voiceSpan := lane(tracks)
	u := bw.UnitSize(c)
	if a, row, _, _ := w.selectedAudio(); row >= 0 {
		x, z := max(0, pos(a.Start)), min(size, w.position(w.player.SpeechEnd(a.End)))
		if z > x {
			fill(x, 0, z-x, voiceSpan, rgb(0x31435c))
		}
	}
	if w.readOnly {
		for i := range w.markers {
			m := w.displayedMarker(i)
			if m.applied || w.session != nil && (m.title == "Sync" || i != w.reviewIndex) {
				continue
			}
			lo, hi := w.player.OutputTime(m.Start), w.player.SpeechEnd(m.End)
			if hi <= start || lo >= end {
				continue
			}
			x, z := max(0, w.position(lo)), min(size, w.position(hi))
			y, h := 0, voiceSpan
			if m.Speaker >= 0 {
				y = lane(m.Speaker)
				h = lane(m.Speaker+1) - y
			}
			clr := amber
			if w.session != nil && m.title != "Overlap" {
				clr = candidateColour
			}
			tint := color.NRGBA{clr.R, clr.G, clr.B, 24}
			if i == w.reviewIndex && w.session == nil {
				tint.A = 56
			}
			fill(x, y, max(2, z-x), h, tint)
			if w.session == nil {
				fill(x, y, max(2, z-x), max(2, u/12), clr)
			}
		}
	}
	step := max(2, u/12)
	for i := range lanes {
		height := lane(i+1) - lane(i)
		middle := lane(i) + height/2
		clr := musicColour
		if i < tracks {
			clr = voices[i]
		} else {
			// The bed keeps a quiet fade distinct from an empty lane.
			for j, clip := range w.player.placements {
				x := max(0, w.position(clip.Output))
				z := min(size, w.position(clip.Output+len(w.player.music[j][0])))
				if x < z {
					fill(x, lane(i), z-x, height, color.NRGBA{clr.R, clr.G, clr.B, 22})
				}
				if clip.Break >= 0 {
					fill(pos(clip.Anchor), lane(i), step, height, clr)
				}
			}
		}
		fill(0, middle, size, 1, color.NRGBA{ink.R, ink.G, ink.B, 14})
		for x := 0; x < size; x += step {
			from := start + x*(end-start)/size
			to := start + min(size, x+step)*(end-start)/size
			peak := w.peak(i, from, to)
			if peak < 0.003 {
				continue
			}
			h := max(1, min(height/2-1, int(peak*float32(height)/2)))
			fill(x, middle-h, step-1, h*2, clr)
		}
	}
	tab := u / 3
	if w.session != nil && w.session.Synced() {
		lo, hi := w.programme()
		lo, hi = w.player.OutputTime(lo), w.player.SpeechEnd(hi)
		shade := color.NRGBA{paper.R, paper.G, paper.B, 150}
		if lo > w.start {
			fill(0, 0, min(size, w.position(lo)), voiceSpan, shade)
		}
		if hi < w.end {
			x := max(0, w.position(hi))
			fill(x, 0, size-x, voiceSpan, shade)
		}
		if w.session.StartFrame != nil && lo >= w.start && lo <= w.end {
			x := w.position(lo)
			fill(x, 0, step, voiceSpan, startColour)
			fill(x, 0, tab, 2*step, startColour)
			fill(x, voiceSpan-2*step, tab, 2*step, startColour)
		}
		if w.session.EndFrame != nil && hi >= w.start && hi <= w.end {
			x := w.position(hi) + 1
			fill(x-step, 0, step, voiceSpan, endColour)
			fill(x-tab, 0, tab, 2*step, endColour)
			fill(x-tab, voiceSpan-2*step, tab, 2*step, endColour)
		}
	}
	if i := w.selectedTrack; w.session != nil && i >= 0 {
		clr := voices[i]
		height := lane(i+1) - lane(i)
		fill(0, lane(i), size, height, color.NRGBA{clr.R, clr.G, clr.B, 12})
		if w.vertical {
			fill(0, lane(i), size, step, clr)
		} else {
			fill(0, lane(i), step, height, clr)
		}
	}
	if w.hover >= 0 && w.hotCue < 0 && !w.cueDrag {
		fill(w.hover, 0, 1, span, color.NRGBA{ink.R, ink.G, ink.B, 96})
	}
	if !w.cueDrag && w.out >= start && (w.out < end || w.out == end && (!w.vertical || end == w.player.OutputTime(w.length))) {
		x := min(w.position(w.out), size-2)
		fill(x, 0, 2, span, ink)
		if w.session != nil {
			for i := range u / 6 {
				fill(x-i, u/6-1-i, 2+2*i, 1, ink)
			}
		}
	}
	if w.session != nil {
		for i := range tracks {
			p, ok := w.cuePoint(i)
			if !ok {
				continue
			}
			// Break the line between microphones. Leave the blue grips
			// above the shared playhead even when all points coincide.
			x, y := p.X, p.Y
			h := (lane(i+1) - lane(i)) / 3
			fill(x, y-h, step, 2*h, syncColour)
			r, edge := min(w.gripRadius, h), paper
			if i == w.hotCue || w.cueDrag && i == w.selectedTrack {
				edge = ink
			}
			fill(x-r-step, y-r-step, 2*(r+step)+1, 2*(r+step)+1, edge)
			fill(x-r, y-r, 2*r+1, 2*r+1, syncColour)
			for _, dx := range []int{-step, step} {
				for _, dy := range []int{-step, 0, step} {
					fill(x+dx, y+dy, max(1, step/2), max(1, step/2), paper)
				}
			}
		}
	}
}
