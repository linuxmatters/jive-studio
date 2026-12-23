package desktop

import (
	"context"
	"image"
	"path/filepath"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/linuxmatters/jive-studio/internal/profile"
)

const profilesTitle = "Podcast profiles"

type profilePanel struct {
	guigui.DefaultWidget
	popup                                      bw.Popup
	chooser                                    *fileChooser
	root                                       *studio
	show                                       *showPanel
	list                                       bw.List[string]
	installed                                  []profile.Settings
	title, name, detail, note, episode, status bw.Text
	use, clear, close                          tool
	create, edit, load, export                 tool
	remove, cancel, confirm                    tool
	deleting, incoming                         profile.Settings // Waiting for an answer.
	current                                    profile.Settings
	message, success                           string
	focus                                      bool
	draft                                      *profileEditor
}

func (p *profilePanel) open(show *showPanel) {
	p.show, p.message, p.success = show, "", ""
	p.current = profile.Settings{}
	if show != nil {
		p.current = show.root.exportPanel.details.Profile
	}
	p.reload(p.current.ID)
	p.popup.SetOpen(true)
}

func (p *profilePanel) reload(selected string) {
	var err error
	if p.installed, err = profile.List(); err != nil {
		p.message = err.Error()
	}
	var items []bw.ListItem[string]
	index := 0
	for i, s := range p.installed {
		name := s.Name
		if s.Ref == p.current.Ref {
			name += "   ·   In use"
		}
		if s.ID == selected {
			index = i
		}
		items = append(items, bw.ListItem[string]{Text: name, Value: s.ID})
	}
	p.list.SetItems(items)
	p.list.SelectItemByIndex(index)
	p.list.EnsureItemVisibleByIndex(index)
	episode := "No profile"
	if p.current.ID != "" {
		episode = p.current.Name + "   ·   " + p.current.Version()
	}
	label(&p.episode, "This episode:   "+episode, theme.subtle, 1, false)
	p.episode.SetEllipsisString("…")
	p.focus = true
}

func (p *profilePanel) choice() (profile.Settings, bool) {
	if i := p.list.SelectedItemIndex(); i >= 0 && i < len(p.installed) {
		return p.installed[i], true
	}
	return profile.Settings{}, false
}

func (p *profilePanel) useProfile(id string) {
	var settings profile.Settings
	var err error
	if id != "" {
		settings, err = profile.Load(context.Background(), id)
	}
	if err == nil && id != "" && id == p.current.ID {
		err = p.show.updateProfile(settings)
	} else if err == nil {
		p.show.selectProfile(settings)
	}
	if err != nil {
		p.message = err.Error()
		return
	}
	p.popup.SetOpen(false)
	if err := profile.Remember(id); err != nil {
		p.show.root.notice = "New projects will not start with this profile: " + err.Error()
	}
}

func (p *profilePanel) importProfile() {
	p.chooser.file("Import show profile", "", &p.message, func(path string) {
		s, err := profile.Read(context.Background(), path)
		if err != nil {
			p.message = err.Error()
			return
		}
		old, err := profile.Installed(s.ID)
		if err == nil && old.Revision != s.Revision && !s.Updated.After(old.Updated) {
			p.incoming, p.message, p.success, p.focus = s, "", "", true
			return
		}
		p.install(s)
	})
}

func (p *profilePanel) install(s profile.Settings) {
	if err := profile.Install(s); err != nil {
		p.message, p.success = err.Error(), ""
		return
	}
	p.message = ""
	p.reload(s.ID)
	p.success = "Profile imported."
}

func (p *profilePanel) exportProfile(choice profile.Settings) {
	settings, err := profile.Load(context.Background(), choice.ID)
	var data []byte
	if err == nil {
		data, err = settings.Encode()
	}
	if err != nil {
		p.message = err.Error()
		return
	}
	p.chooser.file("Export show profile", choice.Name+".jive-profile", &p.message, func(path string) {
		if err := writeNewFile(path, data); err != nil {
			p.message = err.Error()
		} else {
			p.message, p.success = "", "Exported "+filepath.Base(path)
		}
	})
}

// Asking reports whether the panel shows one question in place of the list.
func (p *profilePanel) asking() bool { return p.deleting.ID != "" || p.incoming.ID != "" }

func (p *profilePanel) back() {
	if p.asking() {
		p.deleting, p.incoming, p.focus = profile.Settings{}, profile.Settings{}, true
		return
	}
	if p.draft != nil {
		p.draft.clips.pause()
		p.draft, p.message, p.focus = nil, "", true
		return
	}
	p.popup.SetOpen(false)
}

func (p *profilePanel) Tick(c *guigui.Context, _ *guigui.WidgetBounds) error {
	if c.Passthrough(p) {
		return nil
	}
	switch {
	case p.focus:
		switch {
		case p.asking():
			c.SetFocused(&p.cancel.button, true)
		case p.draft != nil:
			c.SetFocused(&p.draft.name.input, true)
		default:
			c.SetFocused(&p.list, true)
		}
		p.focus = false
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		p.back()
		guigui.RequestRebuild()
	case p.draft != nil && commandKey() && !transportModifier() && inpututil.IsKeyJustPressed(ebiten.KeyS):
		p.draft.store(p)
		guigui.RequestRebuild()
	case p.draft != nil && commandKey() && !transportModifier() && p.root.textSizeKeys():
		guigui.RequestRebuild()
	}
	return nil
}

func (p *profilePanel) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	c.SetButtonInputReceptive(p, true)
	a.AddWidget(&p.title)
	a.AddWidget(&p.status)
	p.title.SetEllipsisString("…")
	switch {
	case p.deleting.ID != "":
		s := p.deleting
		p.ask(c, a, "Delete profile?", s.Name, "Remove this profile from this computer.\nSaved projects keep their own copy.",
			"remove", "Delete profile", "Remove this profile from this computer", func() {
				if err := profile.Delete(s.ID); err != nil {
					p.message = err.Error()
					return
				}
				p.reload(p.current.ID)
				p.success = "Profile deleted. Saved projects keep their own copy."
			})
	case p.incoming.ID != "":
		s := p.incoming
		old, _ := profile.Installed(s.ID)
		p.ask(c, a, "Replace the installed profile?", s.Name, "Installed:   "+old.Version()+"\nThis file:   "+s.Version(),
			"", "Replace profile", "Lose the installed version", func() { p.install(s) })
	case p.draft != nil:
		p.draft.build(p, c, a)
	default:
		p.buildChoices(c, a)
	}
	if p.message != "" {
		label(&p.status, p.message, theme.warning.text, 1, false)
	} else if p.success != "" {
		label(&p.status, p.success, theme.accent.text, 1, false)
	}
	p.status.SetMultiline(true)
	p.status.SetWrapMode(bw.WrapModeAnywhere)
	return nil
}

func (p *profilePanel) ask(c *guigui.Context, a *guigui.ChildAdder, title, name, detail, glyph, action, tip string, apply func()) {
	label(&p.title, title, theme.ink, 1.35, true)
	a.AddWidget(&p.name)
	label(&p.name, name, theme.ink, 1.15, true)
	label(&p.status, detail, theme.subtle, 1, false)
	p.cancel.add(c, a, "", "Cancel", "Change nothing", true, p.back)
	p.confirm.add(c, a, glyph, action, tip, true, func() {
		p.back()
		apply()
	})
	p.confirm.tint(c, theme.warning.fill)
}

func (p *profilePanel) buildChoices(c *guigui.Context, a *guigui.ChildAdder) {
	label(&p.title, profilesTitle, theme.ink, 1.35, true)
	p.create.add(c, a, "", "New profile…", "Set up a podcast profile", true, func() { p.begin("") })
	p.load.add(c, a, "", "Import…", "Install a portable show profile", true, p.importProfile)
	p.close.add(c, a, "", "Close", "Return without choosing another profile", true, p.back)
	a.AddWidget(&p.list)
	p.list.OnItemSelected(func(*guigui.Context, int) { p.message, p.success = "", "" })
	choice, selected := p.choice()
	a.AddWidget(&p.name)
	a.AddWidget(&p.detail)
	a.AddWidget(&p.note)
	p.name.SetEllipsisString("…")
	name, detail, note := "No profiles yet", "", "Create a profile, or import one that a co-host shared."
	if selected {
		name, detail, note = choice.Name, choice.Version(), "Share settings, templates and assets."
		p.edit.add(c, a, "", "Edit…", "Edit this profile", true, func() { p.begin(choice.ID) })
		p.export.add(c, a, "", "Export…", "Save this profile without episode data", true, func() { p.exportProfile(choice) })
		p.remove.add(c, a, "remove", "Delete profile…", "Remove this profile from this computer", true, func() {
			p.deleting, p.message, p.success, p.focus = choice, "", "", true
		})
	}
	label(&p.name, name, theme.ink, 1.15, true)
	label(&p.detail, detail, theme.accent.text, 1, false)
	label(&p.note, note, theme.subtle, 1, false)
	label(&p.status, "New and imported profiles do not change existing episodes.", theme.subtle, 1, false)
	if p.show != nil {
		a.AddWidget(&p.episode)
		p.clear.add(c, a, "", "No profile", "Remove branding but keep all assigned clips", p.current.ID != "", func() { p.useProfile("") })
		tip := "Apply this profile without changing assigned clips"
		if choice.ID == p.current.ID {
			tip = "Replace the branding, templates and profile clips in this episode"
		}
		canUse := selected && choice.Ref != p.current.Ref
		p.use.add(c, a, "", "Use profile", tip, canUse, func() { p.useProfile(choice.ID) })
		p.use.tint(c, theme.accent.fill)
	}
}

func (p *profilePanel) Measure(c *guigui.Context, _ guigui.Constraints) image.Point {
	u := bw.UnitSize(c)
	switch {
	case p.asking():
		return image.Pt(19*u, 9*u)
	case p.draft != nil:
		return image.Pt(33*u, 18*u)
	case p.show != nil:
		return image.Pt(29*u, 12*u)
	default:
		return image.Pt(29*u, 10*u)
	}
}

func (p *profilePanel) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	body := b.Bounds().Inset(u)
	if p.draft != nil {
		p.draft.layout(p, body, u, l)
		return
	}
	w := body.Dx()
	row := func(x, y, width int) image.Rectangle { return image.Rect(x, y, x+width, y+5*u/4).Add(body.Min) }
	if p.asking() {
		l.LayoutWidget(&p.title, row(0, 0, w))
		l.LayoutWidget(&p.name, row(0, 3*u/2, w))
		l.LayoutWidget(&p.status, image.Rect(0, 3*u, w, 5*u).Add(body.Min))
		p.cancel.place(l, row(w-11*u, 23*u/4, 4*u))
		p.confirm.place(l, row(w-13*u/2, 23*u/4, 13*u/2))
		return
	}
	l.LayoutWidget(&p.title, row(0, 0, w-14*u))
	p.create.place(l, row(w-27*u/2, 0, 5*u))
	p.load.place(l, row(w-8*u, 0, 4*u))
	p.close.place(l, row(w-7*u/2, 0, 7*u/2))
	x := 11 * u
	l.LayoutWidget(&p.list, image.Rect(0, 2*u, x-u, 7*u).Add(body.Min))
	l.LayoutWidget(&p.name, row(x, 2*u, w-x))
	l.LayoutWidget(&p.detail, row(x, 3*u, w-x))
	l.LayoutWidget(&p.note, row(x, 4*u, w-x))
	if _, ok := p.choice(); ok {
		p.edit.place(l, row(x, 11*u/2, 3*u))
		p.export.place(l, row(x+7*u/2, 11*u/2, 4*u))
		p.remove.place(l, row(x+8*u, 11*u/2, 13*u/2))
	}
	l.LayoutWidget(&p.status, image.Rect(0, 7*u, w, 35*u/4).Add(body.Min))
	if p.show != nil {
		l.LayoutWidget(&p.episode, row(0, 35*u/4, w-10*u))
		p.clear.place(l, row(w-19*u/2, 35*u/4, 4*u))
		p.use.place(l, row(w-5*u, 35*u/4, 5*u))
	}
}
