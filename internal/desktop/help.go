package desktop

import (
	"image"
	"strconv"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/nicksnyder/go-i18n/v2/i18n"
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
	save, back := [2]string{mod + "S", locale.Say(saveText)}, [2]string{locale.Say(keyEscapeText), locale.Say(i18n.Message{ID: "back-to-edit", Other: "Back to Edit"})}
	switch {
	case r.session == nil:
		return helpCard{
			title: "Jive Studio",
			purpose: locale.Say(i18n.Message{
				ID:    "edit-a-podcast-through-its-transcript",
				Other: "Edit a podcast through its transcript.",
			}),
			steps: []string{
				locale.Say(i18n.Message{
					ID:    "new-project-add-one-flac-or-wav-per",
					Other: "New project: add one FLAC or WAV per presenter.",
				}),
				locale.Say(i18n.Message{
					ID:    "choose-the-podcast-profile-and-the-language",
					Other: "Choose the podcast profile and the language.",
				}),
				locale.Say(i18n.Message{
					ID:    "edit-sync-the-microphones-then-cut-mute-and",
					Other: "Edit: sync the microphones, then cut, mute and correct.",
				}),
				locale.Say(i18n.Message{
					ID:    "order-place-the-music-and-name-the-chapters",
					Other: "Order: place the music and name the chapters. Then export.",
				}),
			},
			keys: [][2]string{{mod + "O", locale.Say(i18n.Message{ID: "open-a-project", Other: "Open a project"})}},
		}
	case r.mode == editingShow:
		return helpCard{
			title: locale.Say(showText),
			purpose: locale.Say(i18n.Message{
				ID:    "check-the-recordings-and-choose-the-podcast-profile",
				Other: "Check the recordings and choose the podcast profile.",
			}),
			steps: []string{
				locale.Say(i18n.Message{
					ID:    "check-that-every-presenter-has-the-right-recording",
					Other: "Check that every presenter has the right recording.",
				}),
				locale.Say(i18n.Message{
					ID:    "choose-a-profile-for-the-artwork-music-and",
					Other: "Choose a profile for the artwork, music and templates.",
				}),
				locale.Say(i18n.Message{
					ID:    "open-episode-details-to-add-the-number-title",
					Other: "Open Episode details to add the number, title and summary.",
				}),
			},
			keys: [][2]string{save, back},
		}
	case r.mode == arrangingMusic:
		return helpCard{
			title: locale.Say(orderText),
			purpose: locale.Say(i18n.Message{
				ID:    "place-the-music-and-name-the-chapters",
				Other: "Place the music and name the chapters.",
			}),
			steps: []string{
				locale.Say(i18n.Message{
					ID:    "set-start-end-and-segments-in-edit-first",
					Other: "Set Start, End and segments in Edit first.",
				}),
				locale.Say(i18n.Message{
					ID:    "select-a-row-then-choose-or-drop-its",
					Other: "Select a row, then choose or drop its clip.",
				}),
				locale.Say(i18n.Message{
					ID:    "drag-the-voice-entry-point-to-where-speech",
					Other: "Drag the voice entry point to where speech should start.",
				}),
				locale.Say(i18n.Message{
					ID:    "play-each-transition-then-name-its-chapter",
					Other: "Play each transition, then name its chapter.",
				}),
			},
			keys: [][2]string{{locale.Say(keySpaceText), locale.Say(i18n.Message{ID: "play-or-pause-the-transition", Other: "Play or pause the transition"})}, {mod + "Z", locale.Say(undoText)}, save, back},
		}
	case r.mode == exportingMix:
		return helpCard{
			title: locale.Say(exportText),
			purpose: locale.Say(i18n.Message{
				ID:    "check-the-episode-and-create-the-files",
				Other: "Check the episode and create the files.",
			}),
			steps: []string{
				locale.Say(i18n.Message{
					ID:    "fill-in-episode-then-check-cover-tags",
					Other: "Fill in Episode, then check Cover & tags.",
				}),
				locale.Say(i18n.Message{
					ID:    "use-preview-to-listen-before-you-export",
					Other: "Use Preview to listen before you export.",
				}),
				locale.Say(i18n.Message{
					ID:    "choose-the-formats-and-destination-then-export",
					Other: "Choose the formats and destination, then export.",
				}),
				locale.Say(i18n.Message{
					ID:    "copy-the-text-from-show-notes-and-video",
					Other: "Copy the text from Show Notes and Video Description.",
				}),
			},
			keys: [][2]string{{locale.Say(keySpaceText), locale.Say(i18n.Message{ID: "play-or-pause-the-preview", Other: "Play or pause the preview"})}, save, back},
		}
	}
	var sync []string
	if !r.session.Solo() {
		sync = []string{locale.Say(i18n.Message{
			ID:    "help-edit-sync",
			Other: "Right-click the same spoken cue on each microphone and set sync.",
		})}
	}
	return helpCard{
		title: locale.Say(editText),
		purpose: locale.Say(i18n.Message{
			ID:    "correct-the-transcript-and-remove-what-you-do",
			Other: "Correct the transcript and remove what you do not need.",
		}),
		steps: append(sync,
			locale.Say(i18n.Message{
				ID:    "right-click-a-timecode-to-set-start-end",
				Other: "Right-click a timecode to set Start, End and segments.",
			}),
			locale.Say(i18n.Message{
				ID:    "select-words-then-cut-or-mute-them-right",
				Other: "Select words, then cut or mute them. Right-click them to correct the text.",
			}),
			locale.Say(i18n.Message{
				ID:    "use-magic-edit-for-fillers-repeats-and-pauses",
				Other: "Use Magic Edit for fillers, repeats and pauses, then listen through.",
			}),
		),
		colours: true,
		keys: [][2]string{
			{locale.Say(keySpaceText), locale.Say(i18n.Message{ID: "play-or-pause", Other: "Play or pause"})},
			{locale.Say(keyEnterText), locale.Say(i18n.Message{ID: "play-the-current-marker", Other: "Play the current marker"})},
			{jump + locale.Say(keyLeftText) + " / " + locale.Say(keyRightText), locale.Say(i18n.Message{ID: "previous-or-next-turn", Other: "Previous or next turn"})},
			{jump + locale.Say(keyUpText) + " / " + locale.Say(keyDownText), locale.Say(i18n.Message{ID: "previous-or-next-marker", Other: "Previous or next marker"})},
			{mod + "K / L", locale.Say(i18n.Message{ID: "cut-or-mute", Other: "Cut or mute"})},
			{mod + "Z", locale.Say(undoText)},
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
	root                          *importer
	language                      languagePicker
}

func (p *helpPanel) Build(_ *guigui.Context, a *guigui.ChildAdder) error {
	wrapped := func(t *bw.Text) {
		t.SetMultiline(true)
		t.SetWrapMode(bw.WrapModeNormal)
		t.SetVerticalAlign(bw.VerticalAlignTop)
	}
	a.AddWidget(&p.title)
	a.AddWidget(&p.purpose)
	p.language.build(p.root, a)
	a.AddWidget(&p.language.button)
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
	add(" ", locale.Say(i18n.Message{
		ID:          "style-cut",
		Description: "A participle. It shows the style of words that are cut from the episode.",
		Other:       "Cut",
	}), func(a, b int) {
		styles.SetColorInRange(a, b, theme.struck)
		styles.SetBackgroundColorInRange(a, b, theme.end.wash)
	})
	add(" ", locale.Say(i18n.Message{
		ID:          "style-muted",
		Description: "A participle. It shows the style of muted words.",
		Other:       "Muted",
	}), func(a, b int) {
		styles.SetItalicInRange(a, b, true)
		styles.SetBackgroundColorInRange(a, b, theme.warning.wash)
	})
	add(" ", locale.Say(i18n.Message{
		ID:          "style-corrected",
		Description: "A participle. It shows the style of corrected words.",
		Other:       "Corrected",
	}), func(a, b int) { styles.SetBackgroundColorInRange(a, b, theme.accent.wash) })
	add("", locale.Say(i18n.Message{
		ID:          "style-suggestion",
		Description: "A noun. It shows the style of a suggested edit.",
		Other:       "Suggestion",
	}), func(a, b int) {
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
	p.language.place(l, p.language.room(c, image.Rect(b.Bounds().Max.X-39*u/4, at.Y-u/8, b.Bounds().Max.X-u/2, at.Y+9*u/8)))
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
		v.helpButton.add(c, a, "help", "", withKeys(locale.Say(i18n.Message{ID: "help", Other: "Help"}), "F1"), true, v.toggleHelp)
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
