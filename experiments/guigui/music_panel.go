package desktop

import (
	"cmp"
	"context"
	"fmt"
	"image"
	"image/color"
	"path/filepath"
	"slices"
	"strings"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/review"
)

const (
	introRow = iota
	stingRow
	outroRow
	firstBreakRow
)

type musicPanel struct {
	guigui.DefaultWidget
	root *studio
	row  int

	roles                                         bw.List[int]
	title, file, detail, prompt, cue, at, hint    bw.Text
	preview, clear, add, jump, move, remove, wait tool

	previewIndex      int
	returnTo, breakAt int
	canPreview        bool
	clip, suggested   *review.Clip
	wave              image.Rectangle
	peaks             []float32
	dragging          bool
	entry, playhead   int
}

func (p *musicPanel) selectBreak(index int) {
	p.row = firstBreakRow + index
}

// Selecting a row does not seek. The producer can choose a destination
// in the transcript, then select the break to move without losing it.
func (p *musicPanel) configure(r *studio) {
	p.root = r
	m := r.session.Music
	if p.row >= firstBreakRow+len(m.Breaks) {
		p.row = stingRow
	}
	var clip *review.Clip
	switch p.row {
	case introRow:
		clip = m.Intro
	case stingRow:
		clip = m.Sting
	case outroRow:
		clip = m.Outro
	default:
		clip = cmp.Or(m.Breaks[p.row-firstBreakRow].Clip, m.Sting)
	}
	p.playhead = -1
	for _, placement := range r.player.placements {
		if placement.Clip != clip || p.row >= firstBreakRow && placement.Break != p.row-firstBreakRow {
			continue
		}
		at := media.Frames(r.out-placement.Output, playbackRate, clip.Rate)
		if at >= 0 && at < clip.Frames {
			p.playhead = at
			break
		}
	}
	if p.clip == clip {
		return
	}
	p.dragging = false
	if clip != nil && (p.clip == nil || p.clip.SHA256 != clip.SHA256) {
		samples, _, err := media.DecodeChannels(context.Background(), clip.File)
		if err != nil {
			r.notice = err.Error()
		}
		p.peaks = clipPeaks(samples)
	}
	p.clip = clip
}

// A break inherits the default until it gets its own clip or cue.
func (p *musicPanel) assign(clip *review.Clip) bool {
	m := p.root.session.Music
	switch p.row {
	case introRow:
		m.Intro = clip
	case stingRow:
		m.Sting = clip
	case outroRow:
		m.Outro = clip
	default:
		m.Breaks = slices.Clone(m.Breaks)
		m.Breaks[p.row-firstBreakRow].Clip = clip
	}
	return p.root.changeMusic(m)
}

func (p *musicPanel) drop(r *studio, path string) {
	p.root = r
	ctx := context.Background()
	if strings.EqualFold(filepath.Ext(path), ".jive") {
		roles, err := review.ReuseMusic(ctx, path)
		if err != nil {
			r.notice = err.Error()
			return
		}
		m := r.session.Music
		m.Intro, m.Sting, m.Outro = roles.Intro, roles.Sting, roles.Outro
		r.changeMusic(m)
		return
	}
	clip, err := review.OpenClip(ctx, path)
	if err != nil {
		r.notice = err.Error()
		return
	}
	same := func(c *review.Clip) bool {
		return c != nil && c.File == clip.File && c.SHA256 == clip.SHA256
	}
	if same(p.clip) {
		return
	}
	if p.row == stingRow || p.row >= firstBreakRow {
		if p.row >= firstBreakRow && same(r.session.Music.Sting) {
			p.assign(nil) // Follow the default again.
			return
		}
		for _, b := range r.session.Music.Breaks {
			if same(b.Clip) {
				p.assign(b.Clip)
				return
			}
		}
	}
	// Estimate only on first assignment. Never infer a new cue when
	// reopening a project, reusing its music or restoring an edit.
	samples, rate, err := media.DecodeChannels(ctx, clip.File)
	if err != nil {
		r.notice = err.Error()
		return
	}
	if p.row != outroRow {
		if at, ok := media.SuggestEntry(samples, rate); ok {
			clip.Cue = at
			p.suggested = clip
		}
	}
	if p.assign(clip) {
		p.clip, p.peaks, p.dragging = clip, clipPeaks(samples), false
	}
}

func (p *musicPanel) addBreak(r *studio) {
	p.placeBreak(r, -1)
}

func (p *musicPanel) placeBreak(r *studio, moving int) {
	r.stopMusicPreview()
	if !r.session.Synced() {
		r.notice = "Sync the microphones before placing a break"
		return
	}
	at := r.markSample(false)
	if lo, hi := r.programme(); at < lo || at >= hi {
		r.notice = "Choose a point between Start and End"
		return
	}
	m := r.session.Music
	b := review.Break{Anchor: at - r.session.OriginFrame}
	if r.wordEnd > 0 && r.selectedTrack >= 0 {
		b.Track, b.Word = r.selectedTrack+1, r.caretWord().Source
	}
	m.Breaks = slices.Clone(m.Breaks)
	if moving >= 0 {
		b.Clip = m.Breaks[moving].Clip
		m.Breaks = slices.Delete(m.Breaks, moving, moving+1)
	}
	i := 0
	for i < len(m.Breaks) && m.Breaks[i].Anchor < b.Anchor {
		i++
	}
	if i < len(m.Breaks) && m.Breaks[i].Anchor == b.Anchor {
		r.notice = "There is already a break here"
		return
	}
	m.Breaks = slices.Insert(m.Breaks, i, b)
	if r.changeMusic(m) {
		p.selectBreak(i)
	}
}

func (p *musicPanel) setEntry(at int) {
	if at != p.clip.Cue {
		clip := *p.clip
		clip.Cue = at
		p.assign(&clip)
	}
}

func (p *musicPanel) list(c *guigui.Context) {
	s := p.root.session
	m := s.Music
	rows := []string{"Intro", "Default sting", "Outro"}
	for i, clip := range []*review.Clip{m.Intro, m.Sting, m.Outro} {
		if clip != nil {
			rows[i] += "   ·   " + filepath.Base(clip.File)
		}
	}
	for i, b := range m.Breaks {
		rows = append(rows, fmt.Sprintf("Break %d   ·   %s", i+1, exactClock(sampleMS(b.Anchor+s.OriginFrame))))
	}
	p.roles.SetStyle(bw.ListStyleSidebar)
	p.roles.SetItemHeight(5 * bw.UnitSize(c) / 4)
	p.roles.SetItemsByStrings(rows)
	if p.roles.SelectedItemIndex() != p.row {
		p.roles.SelectItemByIndex(p.row)
		p.roles.EnsureItemVisibleByIndex(p.row)
	}
	p.roles.OnItemSelected(func(_ *guigui.Context, index int) {
		if index >= 0 {
			if p.row != index {
				p.root.stopMusicPreview()
			}
			p.row = index
		}
	})
}

func (p *musicPanel) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	r := p.root
	m := r.session.Music
	a.AddWidget(&p.roles)
	p.list(c)
	for _, t := range []*bw.Text{&p.title, &p.file, &p.detail, &p.cue, &p.at} {
		a.AddWidget(t)
		t.SetEllipsisString("…")
	}
	label(&p.title, "Clips and breaks", ink, 1.14, true)

	index := p.row - firstBreakRow
	preview := index
	clearText, canClear := "Clear clip", p.clip != nil
	var name, hint string
	switch p.row {
	case introRow:
		name, preview = "Intro", -1
		hint = "The intro cue marks where the opening voice comes in."
	case outroRow:
		name, preview = "Outro", -2
		hint = "The outro starts at End and plays in full."
	case stingRow:
		name = "Default sting"
		preview = slices.IndexFunc(m.Breaks, func(b review.Break) bool { return b.Clip == nil })
		hint = "Add a break at the first word of the next segment to hear the sting."
		if preview >= 0 {
			hint = fmt.Sprintf("Preview plays break %d. This cue applies to all breaks that use the default.", preview+1)
		}
	default:
		name = fmt.Sprintf("Break %d", index+1)
		if m.Sting != nil {
			clearText, canClear = "Use default", m.Breaks[index].Clip != nil
			if !canClear {
				name += "   ·   Default sting"
			}
		}
	}
	synced := r.session.Synced()
	p.previewIndex = preview
	p.canPreview = synced && r.musicIssue == "" && p.clip != nil && (p.row != stingRow || preview >= 0)
	glyph, action := "play", "Preview"
	if r.playing {
		glyph, action = "pause", "Pause"
	} else if r.mixEnd > r.out {
		action = "Resume"
	}
	p.preview.add(c, a, glyph, action, "Hear this transition with speech  Enter", p.canPreview, p.togglePreview)
	p.preview.button.SetTintColor(musicColour)
	p.clear.add(c, a, "", clearText, "Remove this assignment", canClear, func() { p.assign(nil) })
	detail := "Drop a .jive project to reuse its intro, default sting, outro and voice cues."
	cue := ""
	if clip := p.clip; clip != nil {
		name += "   ·   " + filepath.Base(clip.File)
		channels := "Mono"
		if clip.Channels == 2 {
			channels = "Stereo"
		}
		stamp := func(frame int) string { return exactClock(int64(media.Frames(frame, clip.Rate, 1000))) }
		detail = channels + "   ·   " + stamp(clip.Frames) + "   ·   Drop a FLAC or WAV to replace, or a .jive to reuse music."
		if p.row != outroRow {
			at := clip.Cue
			if p.dragging {
				at = p.entry
			}
			cue = "Voice entry   " + stamp(at)
			if clip == p.suggested && !p.dragging {
				cue += "   ·   Suggested"
			}
			cue += "   ·   Click or drag to adjust"
			p.wait.add(c, a, "", "Clip end", "Wait until the clip ends before speech", at != clip.Frames, func() { p.setEntry(clip.Frames) })
		}
	} else {
		a.AddWidget(&p.prompt)
		label(&p.prompt, "Drop a FLAC or WAV to assign a clip", subtle, 1.1, true)
		p.prompt.SetHorizontalAlign(bw.HorizontalAlignCenter)
	}
	label(&p.file, name, ink, 1.14, true)
	if r.musicIssue != "" {
		label(&p.detail, r.musicIssue, amber, 1, true)
	} else {
		label(&p.detail, detail, subtle, 1, false)
	}
	label(&p.cue, cue, syncColour, 1, true)
	at := r.markSample(false)
	if r.mixEnd > 0 {
		at = p.breakAt
	}
	label(&p.at, exactClock(sampleMS(at)), ink, 1, true)
	p.add.add(c, a, "", "Add break", "Mark the incoming voice at the selected word or waveform point", synced, func() { p.addBreak(r) })
	p.add.button.SetTintColor(musicColour)
	if index >= 0 {
		p.jump.add(c, a, "", "Go to", "Seek to the incoming voice", synced, func() { r.closePanel(); r.jumpMusic(index) })
		moved := m.Breaks[index].Anchor != at-r.session.OriginFrame || !m.Breaks[index].MatchesWord(r.session)
		p.move.add(c, a, "", "Move here", "Move the break to the selected word or waveform point", synced && moved, func() { p.placeBreak(r, index) })
		p.remove.add(c, a, "", "Remove break", "Remove this break without cutting speech", true, func() {
			m.Breaks = slices.Delete(slices.Clone(m.Breaks), index, index+1)
			if r.changeMusic(m) {
				p.row = stingRow
			}
		})
	} else {
		a.AddWidget(&p.hint)
		label(&p.hint, hint, subtle, 1, false)
		p.hint.SetEllipsisString("…")
	}
	return nil
}

func (p *musicPanel) togglePreview() {
	if !p.canPreview {
		return
	}
	r := p.root
	switch {
	case r.player.Playing():
		r.player.Pause()
	case r.mixEnd > 0:
		r.player.PlayUntilOutput(r.mixEnd)
	default:
		r.previewMusic(p.previewIndex)
	}
}

func (p *musicPanel) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	size := bw.LineHeight(c) + 2*bw.RoundedCornerRadius(c)
	rect := b.Bounds()
	box := func(x, y, w, h int) image.Rectangle {
		return image.Rect(x, y, x+w, y+h).Add(rect.Min)
	}
	left, right := 11*u, rect.Dx()-u
	top, foot := u/2, rect.Dy()-size-u/2
	l.LayoutWidget(&p.title, box(u, top, 9*u, size))
	l.LayoutWidget(&p.roles, box(3*u/4, top+size+u/4, 37*u/4, foot-size-3*u/2))
	l.LayoutWidget(&p.file, box(left, top, right-left-9*u, size))
	p.preview.place(l, box(right-35*u/4, top, 4*u, size))
	p.clear.place(l, box(right-9*u/2, top, 9*u/2, size))
	l.LayoutWidget(&p.detail, box(left, top+size, right-left, u))
	y := foot - size - 3*u/4
	p.wave = box(left, top+size+5*u/4, right-left, y-top-size-3*u/2)
	if p.clip == nil {
		l.LayoutWidget(&p.prompt, p.wave)
	}
	l.LayoutWidget(&p.cue, box(left, y, right-left-4*u, size))
	if p.clip != nil && p.row != outroRow {
		p.wait.place(l, box(right-7*u/2, y, 7*u/2, size))
	}
	p.add.place(l, box(u, foot, 4*u, size))
	l.LayoutWidget(&p.at, box(11*u/2, foot, 9*u/2, size))
	if p.row >= firstBreakRow {
		p.jump.place(l, box(left, foot, 3*u, size))
		p.move.place(l, box(left+13*u/4, foot, 4*u, size))
		p.remove.place(l, box(right-5*u, foot, 5*u, size))
	} else {
		l.LayoutWidget(&p.hint, box(left, foot, right-left, size))
	}
}

func (p *musicPanel) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	k.WriteInt(p.row)
	k.WriteBool(p.dragging)
	k.WriteInt(p.entry)
	k.WriteInt(p.playhead)
	if p.clip != nil {
		k.WriteString(p.clip.SHA256)
		k.WriteInt(p.clip.Cue)
	}
}

func (p *musicPanel) overWave(b *guigui.WidgetBounds) bool {
	return p.row != outroRow && p.clip != nil && b.IsHitAtCursor() && image.Pt(ebiten.CursorPosition()).In(p.wave)
}

func (p *musicPanel) CursorShape(_ *guigui.Context, b *guigui.WidgetBounds) (ebiten.CursorShapeType, bool) {
	return ebiten.CursorShapeEWResize, p.dragging || p.overWave(b)
}

func (p *musicPanel) HandlePointingInput(_ *guigui.Context, b *guigui.WidgetBounds) guigui.HandleInputResult {
	if !p.dragging && (!inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) || !p.overWave(b)) {
		return guigui.HandleInputResult{}
	}
	x, _ := ebiten.CursorPosition()
	width := max(1, p.wave.Dx()-1)
	x = min(width, max(0, x-p.wave.Min.X))
	p.entry = media.Frames(x, width, p.clip.Frames)
	if x == media.Frames(p.clip.Cue, p.clip.Frames, width) {
		p.entry = p.clip.Cue // A click on the cue must not round the saved frame.
	}
	if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		p.dragging = false
		p.setEntry(p.entry)
	} else {
		p.dragging = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	}
	return guigui.HandleInputByWidget(p)
}

// Take the larger channel peak. Averaging the channels can hide a fade
// in a stereo clip whose channels have opposite polarity.
func clipPeaks(samples [][]float32) []float32 {
	if len(samples) == 0 {
		return nil
	}
	peaks := make([]float32, (len(samples[0])+peakBlock-1)/peakBlock)
	for _, channel := range samples {
		for i, v := range channel {
			peaks[i/peakBlock] = max(peaks[i/peakBlock], v, -v)
		}
	}
	return peaks
}

func (p *musicPanel) Draw(c *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	u := bw.UnitSize(c)
	rect, w := b.Bounds(), p.wave
	fill := func(x, y, width, height int, clr color.Color) {
		vector.FillRect(dst, float32(x), float32(y), float32(width), float32(height), clr, false)
	}
	y := rect.Max.Y - bw.LineHeight(c) - 2*bw.RoundedCornerRadius(c) - u
	fill(rect.Min.X+u, y, rect.Dx()-2*u, 1, line)
	fill(w.Min.X-u/2, rect.Min.Y+u/2, 1, y-rect.Min.Y-u, line)
	fill(w.Min.X, w.Min.Y, w.Dx(), w.Dy(), chrome)
	if p.clip == nil || len(p.peaks) == 0 || w.Empty() {
		return
	}
	step, mid := max(2, u/10), w.Min.Y+w.Dy()/2
	fill(w.Min.X, mid, w.Dx(), 1, line)
	for x := 0; x < w.Dx(); x += step {
		from := x * len(p.peaks) / w.Dx()
		to := min(x+step, w.Dx()) * len(p.peaks) / w.Dx()
		peak := slices.Max(p.peaks[from:max(from+1, to)])
		h := min(w.Dy()/2, int(peak*float32(w.Dy())))
		if h > 0 {
			fill(w.Min.X+x, mid-h, min(step-1, w.Dx()-x), 2*h, musicColour)
		}
	}
	if p.row != outroRow {
		entry := p.clip.Cue
		if p.dragging {
			entry = p.entry
		}
		x := w.Min.X + media.Frames(entry, p.clip.Frames, w.Dx()-1)
		fill(x, w.Min.Y, w.Max.X-x, w.Dy(), color.NRGBA{syncColour.R, syncColour.G, syncColour.B, 30})
		fill(min(x, w.Max.X-step), w.Min.Y, step, w.Dy(), syncColour)
		fill(min(max(x-u/4, w.Min.X), w.Max.X-u/2), w.Min.Y, u/2, u/4, syncColour)
	}
	if p.playhead >= 0 {
		x := w.Min.X + media.Frames(p.playhead, p.clip.Frames, w.Dx()-1)
		fill(min(x, w.Max.X-step), w.Min.Y, step, w.Dy(), ink)
	}
}
