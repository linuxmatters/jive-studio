package desktop

import (
	"image"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/linuxmatters/jive-studio/internal/review"
)

type pointMenu struct {
	guigui.DefaultWidget
	studio  *studio
	popup   bw.PopupMenu[int]
	correct correctionPanel
	pending bool
	at      image.Point
	target  pointTarget
}

type pointTarget struct {
	track, start, end int
	word              int // Original index, or -1 for an exact waveform point.
	stamp             bool
	selected          bool
}

func (m *pointMenu) blocked() bool { return m.popup.IsOpen() || m.correct.popup.IsOpen() }

func (m *pointMenu) build(_ *guigui.Context, a *guigui.ChildAdder, r *studio) {
	a.AddWidget(m)
	m.studio = r
	if !m.popup.IsOpen() {
		return
	}
	unsynced := !r.session.Synced()
	t := m.target
	items := []bw.PopupMenuItem[int]{
		{Text: "Set Start", Disabled: unsynced},
		{Text: "Set End", Disabled: unsynced},
		{Text: "New segment", Disabled: unsynced},
		{Text: "Ad break", Disabled: unsynced},
	}
	if !t.stamp {
		items = append(items, bw.PopupMenuItem[int]{Text: "Set sync for " + names[t.track]})
	}
	selected, valid := r.selectedPhrase()
	if t.selected {
		items = append([]bw.PopupMenuItem[int]{{Text: "Correct text…", Disabled: !valid}}, items...)
	}
	m.popup.SetItems(items)
	m.popup.OnItemSelected(func(_ *guigui.Context, i int) {
		if t.selected {
			if i == 0 {
				m.pending = valid
				return
			}
			i--
		}
		switch i {
		case 0:
			r.placeBoundary(true, false, t.start, t.word >= 0)
		case 1:
			r.placeBoundary(false, false, t.end, t.word >= 0)
		case 2, 3:
			b := review.Break{Anchor: t.start - r.session.OriginFrame, Advert: i == 3}
			if t.word >= 0 {
				b.Track, b.Word = t.track+1, t.word
			}
			r.musicPanel.addMarker(r, b)
		case 4:
			r.setCueAt(t.track, false, t.start)
		}
	})
	m.popup.OnClose(func(c *guigui.Context, _ bw.PopupCloseReason) {
		if m.pending {
			m.pending = false
			m.correct.open(&r.editor, selected)
			return
		}
		c.SetFocused(&r.page.speech, true)
	})
}

func (m *pointMenu) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	if m.popup.IsOpen() {
		a.AddWidget(&m.popup)
		c.SetFocused(m, true)
	}
	if m.correct.popup.IsOpen() {
		a.AddWidget(&m.correct.popup)
		m.correct.popup.SetContent(&m.correct)
		m.correct.popup.SetBackgroundDark(true)
		m.correct.popup.OnClose(func(c *guigui.Context, _ bw.PopupCloseReason) {
			c.SetFocused(&m.studio.page.speech, true)
		})
	}
	return nil
}

func (m *pointMenu) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	if m.popup.IsOpen() {
		size := m.popup.Measure(c, guigui.Constraints{})
		l.LayoutWidget(&m.popup, image.Rectangle{Min: m.at, Max: m.at.Add(size)})
	}
	if m.correct.popup.IsOpen() {
		u := bw.UnitSize(c)
		size := image.Pt(min(23*u, b.Bounds().Dx()-2*u), 12*u)
		at := b.Bounds().Min.Add(b.Bounds().Size().Sub(size).Div(2))
		l.LayoutWidget(&m.correct.popup, image.Rectangle{Min: at, Max: at.Add(size)})
	}
}

func (m *pointMenu) HandleButtonInput(_ *guigui.Context, _ *guigui.WidgetBounds) guigui.HandleInputResult {
	if m.blocked() {
		return guigui.AbortHandlingInputByWidget(m)
	}
	return guigui.HandleInputResult{}
}

func (m *pointMenu) HandlePointingInput(c *guigui.Context, b *guigui.WidgetBounds) guigui.HandleInputResult {
	if m.blocked() {
		return guigui.AbortHandlingInputByWidget(m)
	}
	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) || !b.IsHitAtCursor() ||
		ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) || m.studio.project.blocked() {
		return guigui.HandleInputResult{}
	}
	m.at = image.Pt(ebiten.CursorPosition())
	m.target = m.studio.pointAt(c, m.at)
	if m.target.track < 0 {
		return guigui.AbortHandlingInputByWidget(m)
	}
	m.popup.SetOpen(true)
	return guigui.HandleInputByWidget(m)
}

// Resolve the word or sample now, but leave the caret, selection and
// playhead alone. A command can target a different turn from the caret.
func (r *studio) pointAt(c *guigui.Context, cursor image.Point) pointTarget {
	if cursor.In(r.overview.rect) {
		at, track := r.overview.sample(cursor)
		return pointTarget{track: track, start: at, end: at, word: -1}
	}
	p := &r.page
	if !cursor.In(p.visible) {
		return pointTarget{track: -1}
	}
	for i := p.built.start; i < p.built.end; i++ {
		row := p.rows.At(i)
		turn := r.turns[i]
		if turn.Speaker < 0 || p.folded(i) {
			continue
		}
		if cursor.In(row.stampBounds) {
			return pointTarget{track: turn.Speaker, start: turn.start(), end: turn.end(), word: turn.Words[0].Source, stamp: true}
		}
		if !cursor.In(p.textBounds) || cursor.Y < row.stampBounds.Min.Y || cursor.Y >= row.stampBounds.Min.Y+row.bounds.Dy() {
			continue
		}
		for j, s := range r.spans[i] {
			selected := r.mode == editing && r.from < r.to && s.end > r.from && s.start < r.to && r.window.start == r.window.end
			s = p.visibleSpan(s)
			for _, box := range p.speech.AppendBoundsOfTextRange(nil, c, p.textBounds, s.start, s.end) {
				if cursor.In(box) {
					w := r.displayedWord(i, j)
					return pointTarget{track: turn.Speaker, start: w.Start, end: w.End, word: w.Source, selected: selected}
				}
			}
		}
	}
	return pointTarget{track: -1}
}
