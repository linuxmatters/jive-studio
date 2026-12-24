package desktop

import (
	"image"
	"strconv"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
)

// A helpCard explains one workspace. It must fit the smallest window without
// scrolling, so cut words before adding any.
type helpCard struct {
	title, purpose string
	steps          []string
	colours        bool
	keys           [][2]string
}

func (r *studio) helpCard() helpCard {
	mod, jump := shortcutKeys()
	save, back := [2]string{mod + "S", "Save"}, [2]string{"Esc", "Back to Edit"}
	switch {
	case r.session == nil:
		return helpCard{
			title:   "Jive Studio",
			purpose: "Edit a podcast through its transcript.",
			steps: []string{
				"New project: add one FLAC or WAV per presenter.",
				"Choose the podcast profile and the language.",
				"Edit: sync the microphones, then cut, mute and correct.",
				"Order: place the music and name the chapters. Then export.",
			},
			keys: [][2]string{{mod + "O", "Open a project"}},
		}
	case r.mode == editingShow:
		return helpCard{
			title:   "Show",
			purpose: "Check the recordings and choose the podcast profile.",
			steps: []string{
				"Check that every presenter has the right recording.",
				"Choose a profile for the artwork, music and templates.",
				"Open Episode details to add the number, title and summary.",
			},
			keys: [][2]string{save, back},
		}
	case r.mode == arrangingMusic:
		return helpCard{
			title:   "Order",
			purpose: "Place the music and name the chapters.",
			steps: []string{
				"Set Start, End and segments in Edit first.",
				"Select a row, then choose or drop its clip.",
				"Drag the voice entry point to where speech should start.",
				"Play each transition, then name its chapter.",
			},
			keys: [][2]string{{"Space", "Play or pause the transition"}, {mod + "Z", "Undo"}, save, back},
		}
	case r.mode == exportingMix:
		return helpCard{
			title:   "Export",
			purpose: "Check the episode and create the files.",
			steps: []string{
				"Fill in Episode, then check Cover & tags.",
				"Use Preview to listen before you export.",
				"Choose the formats and destination, then export.",
				"Copy the text from Show Notes and Video Description.",
			},
			keys: [][2]string{{"Space", "Play or pause the preview"}, save, back},
		}
	}
	var sync []string
	if !r.session.Solo() {
		sync = []string{"Right-click the same spoken cue on each microphone and set sync."}
	}
	return helpCard{
		title:   "Edit",
		purpose: "Correct the transcript and remove what you do not need.",
		steps: append(sync,
			"Right-click a timecode to set Start, End and segments.",
			"Select words, then cut or mute them. Right-click them to correct the text.",
			"Use Magic Edit for fillers, repeats and pauses, then listen through.",
		),
		colours: true,
		keys: [][2]string{
			{"Space", "Play or pause"},
			{"Enter", "Play the current marker"},
			{jump + "Left / Right", "Previous or next turn"},
			{jump + "Up / Down", "Previous or next marker"},
			{mod + "K / L", "Cut or mute"},
			{mod + "Z", "Undo"},
		},
	}
}

type helpPanel struct {
	guigui.DefaultWidget
	popup                         bw.Popup
	card                          helpCard
	title, purpose, colours       bw.Text
	numbers, steps, keys, actions guigui.WidgetSlice[*bw.Text]
	divider                       bw.Divider
	focus                         bool
}

func (p *helpPanel) Build(_ *guigui.Context, a *guigui.ChildAdder) error {
	wrapped := func(t *bw.Text) {
		t.SetMultiline(true)
		t.SetWrapMode(bw.WrapModeNormal)
		t.SetVerticalAlign(bw.VerticalAlignTop)
	}
	a.AddWidget(&p.title)
	a.AddWidget(&p.purpose)
	label(&p.title, p.card.title, theme.ink, 1.2, true)
	label(&p.purpose, p.card.purpose, theme.subtle, 1, false)
	wrapped(&p.purpose)
	p.numbers.SetLen(len(p.card.steps))
	p.steps.SetLen(len(p.card.steps))
	for i, text := range p.card.steps {
		number, step := p.numbers.At(i), p.steps.At(i)
		a.AddWidget(number)
		a.AddWidget(step)
		label(number, strconv.Itoa(i+1), theme.sync.text, 1, true)
		number.SetVerticalAlign(bw.VerticalAlignTop)
		label(step, text, theme.ink, 1, false)
		wrapped(step)
	}
	if p.card.colours {
		a.AddWidget(&p.colours)
		p.colourKey()
	}
	a.AddWidget(&p.divider)
	p.keys.SetLen(len(p.card.keys))
	p.actions.SetLen(len(p.card.keys))
	for i, k := range p.card.keys {
		key, action := p.keys.At(i), p.actions.At(i)
		a.AddWidget(key)
		a.AddWidget(action)
		label(key, k[0], theme.ink, 1, true)
		label(action, k[1], theme.subtle, 1, false)
	}
	return nil
}

// Draw each state as the transcript draws it, but without the line through
// cut words, which makes so short a word hard to read.
func (p *helpPanel) colourKey() {
	var styles bw.TextStyles
	var text string
	add := func(pad, word string, style func(start, end int)) {
		if text != "" {
			text += "    "
		}
		start := len(text)
		text += pad + word + pad
		style(start, len(text))
	}
	add(" ", "Cut", func(a, b int) {
		styles.SetColorInRange(a, b, theme.struck)
		styles.SetBackgroundColorInRange(a, b, theme.end.wash)
	})
	add(" ", "Muted", func(a, b int) {
		styles.SetItalicInRange(a, b, true)
		styles.SetBackgroundColorInRange(a, b, theme.warning.wash)
	})
	add(" ", "Corrected", func(a, b int) { styles.SetBackgroundColorInRange(a, b, theme.accent.wash) })
	add("", "Suggestion", func(a, b int) {
		styles.SetUnderlineInRange(a, b, true)
		styles.SetColorInRange(a, b, theme.candidate.text)
	})
	label(&p.colours, text, theme.ink, 1, false)
	p.colours.SetOverrideStyles(&styles, false)
}

// arrange gives each text its place and returns the height that they need.
func (p *helpPanel) arrange(c *guigui.Context, width int, place func(guigui.Widget, image.Rectangle)) int {
	u := bw.UnitSize(c)
	y := 0
	line := func(t *bw.Text, x int) {
		h := t.Measure(c, guigui.FixedWidthConstraints(width-x)).Y
		place(t, image.Rect(x, y, width, y+h))
		y += h
	}
	line(&p.title, 0)
	y += u / 6
	line(&p.purpose, 0)
	y += u / 2
	for i, step := range p.steps.All() {
		place(p.numbers.At(i), image.Rect(0, y, 3*u/4, y+bw.LineHeight(c)))
		line(step, 3*u/4)
		y += u / 5
	}
	if p.card.colours {
		y += u / 4
		line(&p.colours, 0)
	}
	y += u / 3
	place(&p.divider, image.Rect(0, y, width, y+u/3))
	y += 2 * u / 3
	left := 0
	for _, key := range p.keys.All() {
		left = max(left, key.Measure(c, guigui.Constraints{}).X)
	}
	for i, key := range p.keys.All() {
		h := bw.LineHeight(c)
		place(key, image.Rect(0, y, left, y+h))
		place(p.actions.At(i), image.Rect(left+3*u/4, y, width, y+h))
		y += h
	}
	return y
}

func (p *helpPanel) Measure(c *guigui.Context, _ guigui.Constraints) image.Point {
	u := bw.UnitSize(c)
	width := 17 * u
	return image.Pt(width, p.arrange(c, width-2*u, func(guigui.Widget, image.Rectangle) {})+3*u/2)
}

func (p *helpPanel) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	at := b.Bounds().Min.Add(image.Pt(u, 3*u/4))
	p.arrange(c, b.Bounds().Dx()-2*u, func(w guigui.Widget, r image.Rectangle) { l.LayoutWidget(w, r.Add(at)) })
}

// Take focus from the text behind the card, or it would accept typing.
func (p *helpPanel) Tick(c *guigui.Context, _ *guigui.WidgetBounds) error {
	if p.focus {
		c.SetFocused(p, true)
		p.focus = false
	}
	return nil
}

func (v *importer) toggleHelp() {
	r := &v.child
	if v.help.popup.IsOpen() {
		v.help.popup.SetOpen(false)
		return
	}
	if r.points.blocked() || r.musicPanel.menu.IsOpen() || r.showPanel.picker.popup.IsOpen() {
		return
	}
	v.help.card, v.help.focus = r.helpCard(), true
	v.help.popup.SetOpen(true)
}

func (v *importer) buildHelp(c *guigui.Context, a *guigui.ChildAdder) {
	if v.child.session != nil {
		v.helpButton.add(c, a, "help", "", withKeys("Help", "F1"), true, v.toggleHelp)
	}
	if p := &v.help; p.popup.IsOpen() {
		a.AddWidget(&p.popup)
		p.popup.SetContent(p)
		p.popup.SetCloseByClickingOutside(true)
		p.popup.SetAnimated(false)
		p.popup.SetTintColor(theme.chrome)
		p.popup.OnClose(func(*guigui.Context, bw.PopupCloseReason) { v.child.page.focusSpeech = true })
	}
}
