package desktop

import (
	"image"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type pointMenu struct {
	guigui.DefaultWidget
	studio *studio
	popup  bw.PopupMenu[int]
	at     image.Point
	track  int
	seek   func()
}

func (m *pointMenu) blocked() bool { return m.popup.IsOpen() }

func (m *pointMenu) build(_ *guigui.Context, a *guigui.ChildAdder, r *studio) {
	a.AddWidget(m)
	m.studio = r
	if !m.blocked() {
		return
	}
	unsynced := !r.session.Synced()
	items := []bw.PopupMenuItem[int]{
		{Text: "Set sync for " + names[m.track]},
		{Text: "Set Start", Disabled: unsynced},
		{Text: "Set End", Disabled: unsynced},
	}
	if r.session.Music.Sting != nil {
		items = append(items, bw.PopupMenuItem[int]{Text: "Add break", Disabled: unsynced})
	}
	m.popup.SetItems(items)
	m.popup.OnItemSelected(func(_ *guigui.Context, i int) {
		m.seek()
		switch i {
		case 0:
			r.setCue(m.track, false)
		case 1, 2:
			r.setBoundary(i == 1, false)
		case 3:
			r.musicPanel.addBreak(r)
		}
	})
	m.popup.OnClose(func(c *guigui.Context, _ bw.PopupCloseReason) {
		c.SetFocused(&r.page.speech, true)
	})
}

func (m *pointMenu) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	if m.blocked() {
		a.AddWidget(&m.popup)
		c.SetFocused(m, true)
	}
	return nil
}

func (m *pointMenu) Layout(c *guigui.Context, _ *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	if m.blocked() {
		size := m.popup.Measure(c, guigui.Constraints{})
		l.LayoutWidget(&m.popup, image.Rectangle{Min: m.at, Max: m.at.Add(size)})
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
	m.track, m.seek = m.studio.pointAt(c, m.at)
	if m.track < 0 {
		return guigui.AbortHandlingInputByWidget(m)
	}
	m.popup.SetOpen(true)
	return guigui.HandleInputByWidget(m)
}

// Resolve the word or sample now, but leave the caret, selection and
// playhead alone until the producer chooses a command.
func (r *studio) pointAt(c *guigui.Context, cursor image.Point) (int, func()) {
	if w := r.waveformAt(cursor); w != nil {
		at, track := w.sample(cursor)
		return track, func() { r.selectTime(at, at, track) }
	}
	p := &r.page
	if !cursor.In(p.visible.Intersect(p.textBounds)) {
		return -1, nil
	}
	y := cursor.Y - p.textBounds.Min.Y + p.rows.At(0).bounds.Min.Y
	for i := p.built.start; i < p.built.end; i++ {
		row := p.rows.At(i).bounds
		if y < row.Min.Y || y >= row.Max.Y || r.turns[i].Speaker < 0 {
			continue
		}
		for j, s := range r.spans[i] {
			for _, box := range p.speech.AppendBoundsOfTextRange(nil, c, p.textBounds, s.start, s.end) {
				if cursor.In(box) {
					w := r.turns[i].Words[j]
					return r.turns[i].Speaker, func() {
						r.seek(w.Start, i, s.start)
						r.wordEnd = w.End
					}
				}
			}
		}
	}
	return -1, nil
}

func (r *studio) waveformAt(cursor image.Point) *waveform {
	if !r.vertical {
		if cursor.In(r.overview.rect) {
			return &r.overview
		}
	} else if cursor.In(r.page.visible) {
		for i := r.page.built.start; i < r.page.built.end; i++ {
			w := &r.page.rows.At(i).strip
			if cursor.In(w.rect) {
				return w
			}
		}
	}
	return nil
}
