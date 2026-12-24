package desktop

import (
	"cmp"
	"image"
	"os"
	"path/filepath"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/transcription"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// interfaceLanguage is the choice for this computer. It belongs to the person
// here, so it never enters a project or a profile.
type interfaceLanguage struct {
	choice  string // Empty for the language of the desktop.
	desktop string
}

// languagePicker is a button with the list of interface languages.
type languagePicker struct {
	button control
	menu   bw.PopupMenu[int]
	rows   menuRows
}

// The file "language" beside it holds the spoken language of new projects.
func interfaceLanguagePath() (string, error) {
	root, err := transcription.StudioRoot()
	return filepath.Join(root, "interface-language"), err
}

// begin finds the languages of the computer. Guigui knows the language of the
// desktop only while it runs.
func (v *interfaceLanguage) begin(c *guigui.Context) {
	v.desktop = "en"
	for _, tag := range c.AppendLocales(nil) {
		base, _ := tag.Base()
		if _, ok := locale.Find(base.String()); ok {
			v.desktop = base.String()
			break
		}
	}
	if path, err := interfaceLanguagePath(); err == nil {
		data, _ := os.ReadFile(path)
		if _, ok := locale.Find(string(data)); ok {
			v.choice = string(data)
		}
	}
	locale.Use(v.code())
}

func (v *interfaceLanguage) code() string { return cmp.Or(v.choice, v.desktop) }

func (v *interfaceLanguage) choose(code string) error {
	v.choice = code
	locale.Use(v.code())
	path, err := interfaceLanguagePath()
	if err == nil {
		err = os.MkdirAll(filepath.Dir(path), 0o700)
	}
	if err == nil {
		err = os.WriteFile(path, []byte(code), 0o600)
	}
	return err
}

func (v *importer) chooseInterface(code string) {
	err := v.speaks.choose(code)
	v.message, v.project.message = "", ""
	v.child.relabel()
	if v.help.popup.IsOpen() {
		v.help.card = v.child.helpCard()
	}
	if err != nil {
		*v.notice() = locale.Say(i18n.Message{
			ID:    "interface-language-not-saved",
			Other: "Interface language not saved: {{.Error}}",
		}, locale.With{"Error": err})
	}
}

// relabel makes the texts that the project keeps between builds again.
func (r *studio) relabel() {
	if r.session == nil {
		return
	}
	r.notice = ""
	r.remixInPlace(r.player.Position())
	p := &r.exportPanel
	if p.job != nil {
		p.job.failure = ""
	}
	if p.legacy != "" {
		p.legacy = legacyNotice(r.session.Publication)
	}
	if r.mode == exportingMix {
		r.showPanel.video.stop()
		p.preview.stop()
		p.preview.bound = false
		p.checkProgramme()
		if r.exporting == nil {
			p.refreshFiles()
		}
	}
}

func draftText() string {
	return locale.Say(i18n.Message{
		ID:          "translation-draft",
		Description: "After the name of a language. No speaker of that language has checked the translation.",
		Other:       "Draft",
	})
}

// The caller adds the button.
func (p *languagePicker) build(v *importer, a *guigui.ChildAdder) {
	choice := v.speaks.choice
	now, _ := locale.Find(v.speaks.code())
	name := now.Name
	if now.Draft {
		name = facts(name, draftText())
	}
	p.button.state = name
	p.button.act = func() { p.menu.SetOpen(true) }
	p.button.paint = func(c liveCanvas, r image.Rectangle, over bool) {
		c.editable(r, over)
		middle := (r.Min.Y + r.Max.Y) / 2
		c.glyph("language", image.Pt(r.Min.X+3*c.u/4, middle), 4*c.u/5, theme.subtle)
		c.put(c.fit(name, 1, false, r.Dx()-3*c.u), r.Min.X+3*c.u/2, middle, 1, theme.ink, false, text.AlignStart)
		c.glyph("down", image.Pt(r.Max.X-3*c.u/4, middle), 2*c.u/3, theme.subtle)
	}
	a.AddWidget(&p.menu)
	items := make([]bw.PopupMenuItem[int], 1, len(locale.Languages)+1)
	items[0] = bw.PopupMenuItem[int]{Checked: choice == "", Text: locale.Say(i18n.Message{
		ID:          "same-as-the-desktop",
		Description: "The first choice in the list of interface languages.",
		Other:       "Same as the desktop",
	})}
	for i, language := range locale.Languages {
		text := language.Name
		if language.Draft {
			text = facts(text, draftText())
		}
		items = append(items, bw.PopupMenuItem[int]{Text: text, Checked: choice == language.Code, Value: i + 1})
	}
	p.rows.show(&p.menu, 0, nil, items...)
	if p.menu.IsOpen() { // Unpack a font only for an open list.
		for i, language := range locale.Languages {
			p.rows.At(i + 1).font = speechFont.family(language.Code)
		}
	}
	p.menu.OnItemSelected(func(_ *guigui.Context, i int) {
		code := ""
		if i > 0 {
			code = locale.Languages[i-1].Code
		}
		v.chooseInterface(code)
	})
}

// room makes r wider to the left for a long name.
func (p *languagePicker) room(ctx *guigui.Context, r image.Rectangle) image.Rectangle {
	c := liveCanvas{ctx: ctx, u: bw.UnitSize(ctx)}
	r.Min.X = min(r.Min.X, r.Max.X-3*c.u-c.measure(p.button.state, 1, false))
	return r
}

func (p *languagePicker) place(l *guigui.ChildLayouter, r image.Rectangle) {
	l.LayoutWidget(&p.button, r.Inset(-1))
	l.LayoutWidget(&p.menu, image.Rectangle{Min: image.Pt(r.Min.X, r.Max.Y), Max: r.Max})
}
