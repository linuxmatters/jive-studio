package desktop

import (
	"context"
	"fmt"
	"image"
	"path/filepath"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/linuxmatters/jive-studio/internal/profile"
)

const profilesTitle = "Podcast profiles"

type profileChoice struct {
	profile.Ref
	name     string
	previous bool
}

type profilePanel struct {
	guigui.DefaultWidget
	popup                                      bw.Popup
	show                                       *showPanel
	list                                       bw.List[profileChoice]
	title, name, detail, note, episode, status bw.Text
	pin                                        bw.TextInput
	unlock, use, clear, close                  tool
	create, edit, load, export                 tool
	current                                    profile.Ref
	message, success                           string
	locked, focus                              bool
	draft                                      *profileEditor
}

func (p *profilePanel) open(show *showPanel) {
	p.show, p.message, p.success = show, "", ""
	p.current = profile.Ref{}
	if show != nil {
		p.current = show.root.exportPanel.details.Profile
	}
	_, err := profile.Resolve(profile.LinuxMatters)
	p.locked = err != nil
	p.pin.ForceSetValue("")
	p.reload(p.current)
	p.popup.SetOpen(true)
}

// Keep every revision used by the episode available for handover. A clip
// can still refer to an earlier profile after the producer changes shows.
func (p *profilePanel) reload(selected profile.Ref) {
	var items []bw.ListItem[profileChoice]
	index := 0
	episode := "No profile"
	if p.current.ID != "" {
		episode = fmt.Sprintf("Missing revision %.8s", p.current.Revision)
	}
	assigned := make(map[profile.Ref]bool)
	if p.show != nil {
		for _, clip := range p.show.root.session.Music.Clips() {
			if clip != nil {
				assigned[clip.Profile] = true
			}
		}
	}
	add := func(choice profileChoice) {
		name := choice.name
		if choice.Ref == p.current {
			episode = fmt.Sprintf("%s  ·  %.8s", name, choice.Revision)
			name += "   ·   In use"
		} else if assigned[choice.Ref] {
			name += "   ·   Music"
		}
		if choice.previous {
			name = fmt.Sprintf("%.8s   ·   %s", choice.Revision, name)
		}
		if choice.Ref == selected {
			index = len(items)
		}
		items = append(items, bw.ListItem[profileChoice]{Text: name, Value: choice})
	}
	add(profileChoice{Ref: profile.LinuxMatters, name: "Linux Matters"})
	users, err := profile.List()
	for _, user := range users {
		add(profileChoice{Ref: user.Ref, name: user.Name})
	}
	if err == nil {
		var previous []profile.Settings
		previous, err = profile.Earlier()
		for _, user := range previous {
			add(profileChoice{Ref: user.Ref, name: user.Name, previous: true})
		}
	}
	p.list.SetItems(items)
	p.list.SelectItemByIndex(index)
	p.list.EnsureItemVisibleByIndex(index)
	if err != nil {
		p.message = err.Error()
	}
	label(&p.episode, "This episode:   "+episode, subtle, 1, false)
	p.episode.SetEllipsisString("…")
	p.focus = true
}

func (p *profilePanel) activate() {
	err := profile.Unlock(p.pin.Value())
	p.pin.ForceSetValue("")
	if err != nil {
		p.message, p.focus = err.Error(), true
		return
	}
	p.locked, p.message = false, ""
	p.refresh()
}

func (p *profilePanel) refresh() {
	if p.show != nil {
		p.show.video.stop()
		p.show.root.exportPanel.preview.cover = nil
		p.show.root.remixInPlace(p.show.root.player.Position())
		p.show.root.exportPanel.preview.thumbnail = nil
	}
}

func (p *profilePanel) useProfile(ref profile.Ref) {
	settings, err := profile.Resolve(ref)
	if err != nil {
		p.message = err.Error()
		return
	}
	p.show.selectProfile(settings)
	p.popup.SetOpen(false)
}

func (p *profilePanel) importProfile() {
	path, err := chooseFile("Import show profile", "")
	if err != nil {
		p.message = err.Error()
	} else if path != "" {
		saved, err := profile.Import(context.Background(), path)
		if err != nil {
			p.message = err.Error()
			return
		}
		p.message = ""
		p.reload(saved.Ref)
		p.success = "Profile imported."
		p.refresh()
	}
}

func (p *profilePanel) exportProfile(choice profileChoice) {
	data, err := profile.Export(choice.Ref)
	if err != nil {
		p.message = err.Error()
		return
	}
	name := choice.name
	if choice.previous {
		name += fmt.Sprintf("-%.8s", choice.Revision)
	}
	path, err := chooseFile("Export show profile", name+".jive-profile")
	if err == nil && path != "" {
		err = writeNewFile(path, data)
		if err == nil {
			p.message, p.success = "", "Exported "+filepath.Base(path)
		}
	}
	if err != nil {
		p.message = err.Error()
	}
}

func (p *profilePanel) back() {
	if p.draft != nil {
		p.draft, p.message, p.focus = nil, "", true
		return
	}
	p.popup.SetOpen(false)
}

func (p *profilePanel) Tick(c *guigui.Context, _ *guigui.WidgetBounds) error {
	switch {
	case p.focus:
		item, _ := p.list.SelectedItem()
		switch {
		case p.draft != nil:
			c.SetFocused(&p.draft.name.input, true)
		case item.Value.Ref == profile.LinuxMatters && p.locked:
			c.SetFocused(&p.pin, true)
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
	case p.draft == nil && p.locked && c.IsFocusedOrHasFocusedDescendant(&p.pin) && inpututil.IsKeyJustPressed(ebiten.KeyEnter):
		p.activate()
		guigui.RequestRebuild()
	}
	return nil
}

func (p *profilePanel) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	c.SetButtonInputReceptive(p, true)
	a.AddWidget(&p.title)
	a.AddWidget(&p.status)
	p.title.SetEllipsisString("…")
	if p.draft != nil {
		p.draft.build(p, c, a)
	} else {
		p.buildChoices(c, a)
	}
	if p.message != "" {
		label(&p.status, p.message, amber, 1, false)
	} else if p.success != "" {
		label(&p.status, p.success, voices[0], 1, false)
	}
	p.status.SetMultiline(true)
	p.status.SetWrapMode(bw.WrapModeAnywhere)
	return nil
}

func (p *profilePanel) buildChoices(c *guigui.Context, a *guigui.ChildAdder) {
	label(&p.title, profilesTitle, ink, 1.35, true)
	p.create.add(c, a, "", "New profile…", "Create a profile without a PIN", true, func() { p.begin(profile.Ref{}) })
	p.load.add(c, a, "", "Import…", "Install a portable show profile", true, p.importProfile)
	p.close.add(c, a, "", "Close", "Return without choosing another profile", true, p.back)
	a.AddWidget(&p.list)
	p.list.OnItemSelected(func(*guigui.Context, int) { p.message, p.success = "", "" })
	item, _ := p.list.SelectedItem()
	choice := item.Value
	a.AddWidget(&p.name)
	a.AddWidget(&p.detail)
	a.AddWidget(&p.note)
	label(&p.name, choice.name, ink, 1.15, true)
	p.name.SetEllipsisString("…")
	builtin := choice.Ref == profile.LinuxMatters
	kind, note := "Your profile", "Share settings, templates and assets."
	if builtin {
		kind, note = "Built in", "Unlocked on this computer."
		if p.locked {
			note = "Enter the PIN once on this computer."
			a.AddWidget(&p.pin)
			p.pin.SetPlaceholder("Six-digit PIN")
			p.pin.SetMaskRune('•')
			p.pin.SetVerticalAlign(bw.VerticalAlignMiddle)
			p.unlock.add(c, a, "", "Unlock", "Enable Linux Matters on this computer", true, p.activate)
		}
	} else {
		if choice.previous {
			kind, note = "Earlier version", "Select the latest revision to edit."
		}
		p.edit.add(c, a, "", "Edit…", "Edit the latest revision", !choice.previous, func() { p.begin(choice.Ref) })
		p.export.add(c, a, "", "Export…", "Save this revision without episode data", true, func() { p.exportProfile(choice) })
	}
	label(&p.detail, fmt.Sprintf("%s   ·   Revision %.8s", kind, choice.Revision), voices[0], 1, false)
	label(&p.note, note, subtle, 1, false)
	label(&p.status, "New and imported profiles do not change existing episodes.", subtle, 1, false)
	if p.show != nil {
		a.AddWidget(&p.episode)
		p.clear.add(c, a, "", "No profile", "Remove branding but keep all assigned clips", p.current.ID != "", func() { p.useProfile(profile.Ref{}) })
		canUse := choice.Ref != p.current && (!builtin || !p.locked)
		p.use.add(c, a, "", "Use profile", "Apply this revision without changing assigned clips", canUse, func() { p.useProfile(choice.Ref) })
		p.use.button.SetTintColor(voices[0])
	}
}

func (p *profilePanel) Measure(c *guigui.Context, _ guigui.Constraints) image.Point {
	u := bw.UnitSize(c)
	h := 10 * u
	if p.draft != nil {
		h = 18 * u
	} else if p.show != nil {
		h = 12 * u
	}
	return image.Pt(26*u, h)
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
	l.LayoutWidget(&p.title, row(0, 0, w-14*u))
	p.create.place(l, row(w-27*u/2, 0, 5*u))
	p.load.place(l, row(w-8*u, 0, 4*u))
	p.close.place(l, row(w-7*u/2, 0, 7*u/2))
	x := 11 * u
	l.LayoutWidget(&p.list, image.Rect(0, 2*u, x-u, 7*u).Add(body.Min))
	l.LayoutWidget(&p.name, row(x, 2*u, w-x))
	l.LayoutWidget(&p.detail, row(x, 3*u, w-x))
	l.LayoutWidget(&p.note, row(x, 4*u, w-x))
	item, _ := p.list.SelectedItem()
	if item.Value.Ref == profile.LinuxMatters {
		if p.locked {
			l.LayoutWidget(&p.pin, row(x, 11*u/2, 6*u))
			p.unlock.place(l, row(x+13*u/2, 11*u/2, 4*u))
		}
	} else {
		p.edit.place(l, row(x, 11*u/2, 4*u))
		p.export.place(l, row(x+9*u/2, 11*u/2, 4*u))
	}
	l.LayoutWidget(&p.status, image.Rect(0, 7*u, w, 35*u/4).Add(body.Min))
	if p.show != nil {
		l.LayoutWidget(&p.episode, row(0, 35*u/4, w-10*u))
		p.clear.place(l, row(w-19*u/2, 35*u/4, 4*u))
		p.use.place(l, row(w-5*u, 35*u/4, 5*u))
	}
}
