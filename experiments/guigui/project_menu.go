package desktop

import (
	"image"
	"runtime"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type projectMenu struct {
	guigui.DefaultWidget
	title   bw.Text
	tip     bw.TooltipArea
	popup   bw.PopupMenu[int]
	rows    [6]projectMenuRow
	models  func()
	pending func()
}

func (m *projectMenu) build(c *guigui.Context, a *guigui.ChildAdder, r *studio) {
	a.AddWidget(m)
	c.SetButtonInputReceptive(m, true)
	label(&m.title, r.session.Title, ink, 1.14, true)
	m.title.SetHorizontalAlign(bw.HorizontalAlignCenter)
	m.title.SetEllipsisString("…")
	m.tip.SetText(r.session.Title + "   ·   Project menu   F10")
	if !m.popup.IsOpen() {
		return
	}

	mod := "Ctrl "
	if runtime.GOOS == "darwin" {
		mod = "Command "
	}
	m.popup.SetItems([]bw.PopupMenuItem[int]{
		m.rows[0].item("Save project", mod+"S", false, r.saveProject),
		m.rows[1].item("Sync, start and end…", "", true, r.showSetup),
		m.rows[2].item("Running order…", "", false, r.showMusic),
		m.rows[3].item("Export episode…", "", true, r.showExport),
		m.rows[4].item("Quick FLAC + WAV", mod+"E", false, r.exportMix),
		m.rows[5].item("Models…", "", true, m.models),
	})
	// Switching views removes the menu from the tree. Let Guigui finish
	// closing it first, or it will still be open when the editor returns.
	m.popup.OnItemSelected(func(_ *guigui.Context, i int) { m.pending = m.rows[i].run })
	m.popup.OnClose(func(c *guigui.Context, _ bw.PopupCloseReason) {
		c.SetFocused(&r.page.speech, true)
		if run := m.pending; run != nil {
			m.pending = nil
			run()
		}
	})
}

func (m *projectMenu) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	a.AddWidget(&m.title)
	a.AddWidget(&m.tip)
	if m.popup.IsOpen() {
		a.AddWidget(&m.popup)
		// Following playback can refocus the transcript as the caret moves.
		c.SetFocused(m, true)
	}
	return nil
}

func (m *projectMenu) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	rect := b.Bounds()
	l.LayoutWidget(&m.tip, rect)
	l.LayoutWidget(&m.title, image.Rect(rect.Min.X+u/5, rect.Min.Y, rect.Max.X-3*u/4, rect.Max.Y))
	if m.popup.IsOpen() {
		at := image.Pt(rect.Min.X-5*u/4, rect.Max.Y+u/6)
		l.LayoutWidget(&m.popup, image.Rectangle{Min: at, Max: at.Add(m.popup.Measure(c, guigui.Constraints{}))})
	}
}

func (m *projectMenu) Draw(c *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	u := float32(bw.UnitSize(c))
	r := b.Bounds()
	x, y := float32(r.Max.X)-u/3, float32(r.Min.Y+r.Max.Y)/2
	vector.StrokeLine(dst, x-u/6, y-u/12, x, y+u/12, u/18, ink, true)
	vector.StrokeLine(dst, x, y+u/12, x+u/6, y-u/12, u/18, ink, true)
}

func (m *projectMenu) CursorShape(_ *guigui.Context, b *guigui.WidgetBounds) (ebiten.CursorShapeType, bool) {
	return ebiten.CursorShapePointer, b.IsHitAtCursor()
}

// IsOpen includes the dismissal click and the closing animation.
func (m *projectMenu) blocked() bool { return m.popup.IsOpen() }

func (m *projectMenu) open() guigui.HandleInputResult {
	m.popup.SetOpen(true)
	return guigui.HandleInputByWidget(m)
}

func (m *projectMenu) HandlePointingInput(_ *guigui.Context, b *guigui.WidgetBounds) guigui.HandleInputResult {
	if m.blocked() {
		return guigui.AbortHandlingInputByWidget(m)
	}
	if b.IsHitAtCursor() && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return m.open()
	}
	return guigui.HandleInputResult{}
}

func (m *projectMenu) HandleButtonInput(_ *guigui.Context, _ *guigui.WidgetBounds) guigui.HandleInputResult {
	if inpututil.IsKeyJustPressed(ebiten.KeyF10) && !ebiten.IsKeyPressed(ebiten.KeyShift) && !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		if !m.blocked() {
			return m.open()
		}
		m.popup.SetOpen(false)
		return guigui.HandleInputByWidget(m)
	}
	// The popup handles arrows, Return and Escape before its parent.
	if m.blocked() {
		return guigui.AbortHandlingInputByWidget(m)
	}
	return guigui.HandleInputResult{}
}

// A divider belongs to the following command. Standalone border items
// in this Guigui version take an extra arrow press to cross.
type projectMenuRow struct {
	guigui.DefaultWidget
	name, key bw.Text
	divider   bw.Divider
	separate  bool
	run       func()
}

func (r *projectMenuRow) item(name, key string, separate bool, run func()) bw.PopupMenuItem[int] {
	r.separate, r.run = separate, run
	r.name.SetValue(name)
	r.name.SetVerticalAlign(bw.VerticalAlignMiddle)
	r.name.SetScale(1.07)
	r.key.SetValue(key)
	r.key.SetVerticalAlign(bw.VerticalAlignMiddle)
	r.key.SetHorizontalAlign(bw.HorizontalAlignEnd)
	r.key.SetScale(0.95)
	r.key.SetOpacity(0.75)
	return bw.PopupMenuItem[int]{Content: r}
}

func (r *projectMenuRow) Build(_ *guigui.Context, a *guigui.ChildAdder) error {
	if r.separate {
		a.AddWidget(&r.divider)
	}
	a.AddWidget(&r.name)
	if r.key.HasValue() {
		a.AddWidget(&r.key)
	}
	return nil
}

func (r *projectMenuRow) Measure(c *guigui.Context, _ guigui.Constraints) image.Point {
	u := bw.UnitSize(c)
	h := 5 * u / 4
	if r.separate {
		h += u / 3
	}
	return image.Pt(17*u/2, h)
}

func (r *projectMenuRow) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	v, _ := c.Env(r, bw.EnvKeyListItemColorType)
	state, _ := v.(bw.ListItemColorType)
	var style bw.TextStyle
	style.SetColor(state.TextColor(c))
	r.name.SetBaseStyle(&style)
	r.key.SetBaseStyle(&style)

	u := bw.UnitSize(c)
	rect := b.Bounds()
	if r.separate {
		l.LayoutWidget(&r.divider, image.Rect(rect.Min.X+u/8, rect.Min.Y, rect.Max.X-u/8, rect.Min.Y+u/3))
		rect.Min.Y += u / 3
	}
	rect.Min.X += 2 * u / 5
	rect.Max.X -= 2 * u / 5
	l.LayoutWidget(&r.name, rect)
	l.LayoutWidget(&r.key, rect)
}
