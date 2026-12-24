package desktop

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

func (e *editor) correctionIssue() string {
	lo, hi := e.programme()
	mix := render.Arrangement{Parts: e.player.parts}
	for _, c := range e.session.Corrections {
		if c.EndWord == 0 && !strings.Contains(c.Text, " ") {
			continue
		}
		t := e.session.Tracks[c.Track]
		first, last := c.RangeMS(t)
		start := t.PaddingFrames + review.Frame(first)
		end := t.PaddingFrames + review.Frame(last)
		if end <= lo || start >= hi {
			continue
		}
		_, audible, whole := mix.Speech(max(lo, start), min(hi, end), c.Track)
		if audible && (!whole || start < lo || end > hi) {
			return locale.Say(i18n.Message{
				ID:          "review-partial-phrase",
				Description: "A correction covers only a part of a phrase. Name is a presenter.",
				Other:       "Review partial phrase at {{.Time}} on {{.Name}}: {{.Words}}",
			}, locale.With{"Time": clock(start), "Name": t.Name, "Words": c.Text})
		}
	}
	return ""
}

type correctionPanel struct {
	guigui.DefaultWidget
	popup            bw.Popup
	title, status    bw.Text
	input            bw.TextInput
	list             bw.List[phrase]
	cancel, one, all bw.Button
	editor           *editor
	matches          []phrase
	query, issue     string
	focus            bool
}

func (p *correctionPanel) open(e *editor, selected phrase) {
	e.player.Pause()
	p.editor = e
	p.matches = e.matches(selected)
	p.query, p.issue = e.wording(selected), ""
	items := make([]bw.ListItem[phrase], len(p.matches))
	for i, m := range p.matches {
		row := e.spans[m.row]
		turn := e.turns[m.row]
		start, end := row[m.first].start, row[m.last].end-len(m.suffix)
		before := e.text[row[max(0, m.first-3)].start:start]
		after := e.text[end:row[min(len(row)-1, m.last+3)].end]
		items[i] = bw.ListItem[phrase]{
			Text:  fmt.Sprintf("%s   %s   %s[%s]%s", clock(turn.Words[m.first].Start), e.presenters[turn.Speaker], before, p.query, after),
			Value: m,
		}
	}
	p.list.SetItems(items)
	index := slices.Index(p.matches, selected)
	p.list.SelectItemByIndex(index)
	p.list.EnsureItemVisibleByIndex(index)
	// Do not let Undo recover a draft from another correction.
	if _, err := p.input.ReadValueFrom(strings.NewReader(p.query)); err != nil {
		e.notice = err.Error()
		return
	}
	p.focus = true
	p.popup.SetOpen(true)
}

func (p *correctionPanel) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	a.AddWidget(&p.title)
	a.AddWidget(&p.input)
	a.AddWidget(&p.status)
	a.AddWidget(&p.list)
	a.AddWidget(&p.cancel)
	a.AddWidget(&p.one)
	a.AddWidget(&p.all)
	c.SetButtonInputReceptive(p, true)
	label(&p.title, locale.Say(correctTextText), theme.ink, 1.15, true)
	status := locale.Say(i18n.Message{
		ID:    "matches",
		One:   "{{.Count}} match in this episode",
		Other: "{{.Count}} matches in this episode",
	}, locale.With{"Count": max(1, len(p.matches))})
	label(&p.status, status, theme.subtle, 1, false)
	if p.issue != "" {
		label(&p.status, p.issue, theme.warning.text, 1, false)
	}
	p.status.SetEllipsisString("…")
	inProjectForms(&p.input)
	p.input.SetPlaceholder(locale.Say(i18n.Message{ID: "enter-the-corrected-wording", Other: "Enter the corrected wording"}))
	text := strings.Join(strings.Fields(p.input.Value()), " ")
	valid := text != "" && text != p.query
	apply := func(all bool) {
		matches := p.matches
		if !all {
			i := p.list.SelectedItemIndex()
			if i < 0 {
				return
			}
			matches = matches[i : i+1]
		}
		if !valid {
			return
		}
		if !p.editor.replace(matches, text) {
			p.issue = p.editor.notice
			return
		}
		p.popup.SetOpen(false)
	}
	p.input.OnHandleButtonInput(func(*guigui.Context, *guigui.WidgetBounds) guigui.HandleInputResult {
		if inpututil.IsKeyJustPressed(ebiten.KeyDelete) && p.deleteSelection() {
			return guigui.HandleInputByWidget(&p.input)
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) {
			apply(false)
			return guigui.HandleInputByWidget(&p.input)
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			p.popup.SetOpen(false)
			return guigui.HandleInputByWidget(&p.input)
		}
		return guigui.HandleInputResult{}
	})
	p.cancel.SetText(locale.Say(cancelText))
	p.cancel.OnDown(func(*guigui.Context) { p.popup.SetOpen(false) })
	p.one.SetText(locale.Say(i18n.Message{
		ID:          "replace-text",
		Description: "A button that replaces the selected words with the corrected words.",
		Other:       "Replace",
	}))
	p.one.SetTintColor(theme.accent.fill)
	p.one.OnDown(func(*guigui.Context) { apply(false) })
	p.all.SetText(locale.Say(i18n.Message{
		ID:          "replace-all-text",
		Description: "A button that replaces every match in the episode.",
		Other:       "Replace all",
	}))
	p.all.OnDown(func(*guigui.Context) { apply(true) })
	c.SetEnabled(&p.one, valid && p.list.SelectedItemIndex() >= 0)
	c.SetEnabled(&p.all, valid && len(p.matches) > 1)
	return nil
}

// Guigui's forward delete includes the next character and does nothing
// when a selection ends at the end of the field.
func (p *correctionPanel) deleteSelection() bool {
	start, end := p.input.Selection()
	if start == end {
		return false
	}
	value := p.input.Value()
	p.input.ForceSetValue(value[:start] + value[end:])
	p.input.SetSelection(start, start)
	return true
}

func (p *correctionPanel) Tick(c *guigui.Context, _ *guigui.WidgetBounds) error {
	if p.focus {
		c.SetFocused(&p.input, true)
		p.input.SelectAll()
		p.focus = false
	}
	return nil
}

func (p *correctionPanel) HandleButtonInput(_ *guigui.Context, _ *guigui.WidgetBounds) guigui.HandleInputResult {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		p.popup.SetOpen(false)
	}
	return guigui.AbortHandlingInputByWidget(p)
}

func (p *correctionPanel) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	r := b.Bounds().Inset(3 * u / 4)
	w, h := r.Dx(), r.Dy()
	l.LayoutWidget(&p.title, image.Rect(0, 0, w, u).Add(r.Min))
	l.LayoutWidget(&p.input, image.Rect(0, 5*u/4, w, 5*u/2).Add(r.Min))
	l.LayoutWidget(&p.status, image.Rect(0, 11*u/4, w, 15*u/4).Add(r.Min))
	l.LayoutWidget(&p.list, image.Rect(0, 4*u, w, h-7*u/4).Add(r.Min))
	x := w
	for _, button := range []*bw.Button{&p.one, &p.all, &p.cancel} {
		width := wide(c, 9*u/2, button)
		l.LayoutWidget(button, image.Rect(x-width, h-5*u/4, x, h).Add(r.Min))
		x -= width + 19*u/4 - 9*u/2
	}
}
