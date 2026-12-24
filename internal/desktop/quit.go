package desktop

import (
	"image"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// quitPanel asks only when closing the window would surprise the producer.
type quitPanel struct {
	guigui.DefaultWidget
	root                 *importer
	popup                bw.Popup
	title, detail        bw.Text
	quit, discard, later bw.Button
	issue                string
	focus, done          bool
}

// Edits save themselves. Episode details and Show Notes wait for Save.
func (p *quitPanel) request() {
	r := &p.root.child
	if r.session != nil && r.mode == arrangingMusic {
		r.musicPanel.chapter.CommitWithCurrentInputValue()
	}
	if r.session == nil || !r.exportPanel.dirty && r.exporting == nil {
		p.done = true
		return
	}
	p.issue, p.focus = "", true
	p.popup.SetOpen(true)
}

func (p *quitPanel) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	r := &p.root.child
	a.AddWidget(&p.title)
	a.AddWidget(&p.detail)
	a.AddWidget(&p.later)
	a.AddWidget(&p.quit)
	c.SetButtonInputReceptive(p, true)
	label(&p.title, locale.Say(i18n.Message{ID: "quit-jive-studio", Other: "Quit Jive Studio?"}), theme.ink, 1.15, true)
	detail, colour := "", theme.subtle
	if r.exportPanel.dirty {
		detail = locale.Say(i18n.Message{
			ID:    "episode-details-or-publication-text-have-unsaved-changes",
			Other: "Episode details or publication text have unsaved changes.",
		})
	}
	if r.exporting != nil {
		if detail != "" {
			detail += "\n"
		}
		detail += locale.Say(i18n.Message{
			ID:    "the-export-continues-after-the-window-closes-until",
			Other: "The export continues after the window closes, until its files are finished.",
		})
	}
	if p.issue != "" {
		detail, colour = p.issue, theme.warning.text
	}
	label(&p.detail, detail, colour, 1, false)
	p.detail.SetMultiline(true)
	p.detail.SetWrapMode(bw.WrapModeNormal)
	p.later.SetText(locale.Say(cancelText))
	p.later.OnDown(func(*guigui.Context) { p.popup.SetOpen(false) })
	p.quit.SetText(locale.Say(quitText))
	p.quit.SetTintColor(theme.accent.fill)
	p.quit.OnDown(func(*guigui.Context) { p.confirm() })
	if r.exportPanel.dirty {
		p.quit.SetText(locale.Say(i18n.Message{ID: "save-and-quit", Other: "Save and quit"}))
		a.AddWidget(&p.discard)
		p.discard.SetText(locale.Say(i18n.Message{ID: "quit-without-saving", Other: "Quit without saving"}))
		p.discard.OnDown(func(*guigui.Context) { p.done = true })
	}
	return nil
}

func (p *quitPanel) confirm() {
	r := &p.root.child
	if r.exportPanel.dirty && !r.exportPanel.save() {
		p.issue = r.notice
		return
	}
	p.done = true
}

// Take focus from the field behind the question.
func (p *quitPanel) Tick(c *guigui.Context, _ *guigui.WidgetBounds) error {
	if p.focus {
		c.SetFocused(&p.quit, true)
		p.focus = false
	}
	return nil
}

func (p *quitPanel) HandleButtonInput(*guigui.Context, *guigui.WidgetBounds) guigui.HandleInputResult {
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		p.popup.SetOpen(false)
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter):
		p.confirm()
	}
	return guigui.AbortHandlingInputByWidget(p)
}

func (p *quitPanel) Measure(c *guigui.Context, _ guigui.Constraints) image.Point {
	u := bw.UnitSize(c)
	return image.Pt(22*u, 13*u/2)
}

func (p *quitPanel) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	r := b.Bounds().Inset(3 * u / 4)
	w, h := r.Dx(), r.Dy()
	l.LayoutWidget(&p.title, image.Rect(0, 0, w, u).Add(r.Min))
	l.LayoutWidget(&p.detail, image.Rect(0, 5*u/4, w, h-3*u/2).Add(r.Min))
	x := w
	for _, button := range []*bw.Button{&p.quit, &p.discard, &p.later} {
		if button == &p.discard && !p.root.child.exportPanel.dirty {
			continue
		}
		width := max(4*u, button.Measure(c, guigui.Constraints{}).X)
		l.LayoutWidget(button, image.Rect(x-width, h-5*u/4, x, h).Add(r.Min))
		x -= width + u/4
	}
}

// The button stays in the toolbar of every workspace. The opening screen has
// its own.
func (v *importer) buildQuit(c *guigui.Context, a *guigui.ChildAdder) {
	mod, _ := shortcutKeys()
	if v.child.session != nil {
		v.quit.add(c, a, "quit", "", withKeys(locale.Say(quitText), mod+"Q"), true, v.leaving.request)
		v.quit.tint(c, theme.end.fill)
	}
	if p := &v.leaving; p.popup.IsOpen() {
		a.AddWidget(&p.popup)
		p.popup.SetContent(p)
		p.popup.SetBackgroundDark(true)
		p.popup.SetTintColor(theme.chrome)
	}
}

// endTools gives the size of Help and Quit at the right end of the toolbar.
func endTools(c *guigui.Context, compact bool) (width, gap, margin int) {
	u := bw.UnitSize(c)
	if compact {
		return toolWidth(c, compact), u / 8, u / 4
	}
	return toolWidth(c, compact), u / 4, u / 2
}

// quitSpace is the width that the toolbar leaves for Help and Quit.
func quitSpace(c *guigui.Context, compact bool) int {
	width, gap, margin := endTools(c, compact)
	return 2*width + gap + margin
}

// toolWidth is the width of a button with only an icon. The narrowest
// toolbar has no room for square buttons.
func toolWidth(c *guigui.Context, compact bool) int {
	if compact {
		return toolbarHeight(c) - bw.UnitSize(c)/8
	}
	return toolbarHeight(c)
}
