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
	name        string
	previous    bool
	episodeOnly bool
}

type profilePanel struct {
	guigui.DefaultWidget
	popup                                      bw.Popup
	chooser                                    *fileChooser
	root                                       *studio
	show                                       *showPanel
	list                                       bw.List[profileChoice]
	title, name, detail, note, episode, status bw.Text
	pin                                        bw.TextInput
	unlock, use, clear, close                  tool
	create, edit, load, export                 tool
	remove, cancel, confirm                    tool
	deleting                                   profileChoice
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
	assigned := make(map[profile.Ref]bool)
	if p.current.ID != "" {
		episode = fmt.Sprintf("Missing revision %.8s", p.current.Revision)
		assigned[p.current] = true
	}
	if p.show != nil {
		for _, clip := range p.show.root.session.Music.Clips() {
			if clip != nil && clip.Profile.ID != "" {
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
			name += "   ·   Clips"
		}
		delete(assigned, choice.Ref)
		if choice.episodeOnly {
			name = "Episode only   ·   " + choice.name
		} else if choice.previous {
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
	// Deleting removes a profile from the available choices, but a
	// producer handing over this project must still be able to export it.
	for ref := range assigned {
		if s, resolveErr := profile.Resolve(ref); resolveErr == nil {
			add(profileChoice{Ref: ref, name: s.Name, previous: true, episodeOnly: true})
		}
	}
	p.list.SetItems(items)
	p.list.SelectItemByIndex(index)
	p.list.EnsureItemVisibleByIndex(index)
	if err != nil {
		p.message = err.Error()
	}
	label(&p.episode, "This episode:   "+episode, theme.subtle, 1, false)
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
	if err := profile.Remember(ref); err != nil {
		p.show.root.notice = "New projects will not start with this profile: " + err.Error()
	}
}

func (p *profilePanel) importProfile() {
	p.chooser.file("Import show profile", "", &p.message, func(path string) {
		saved, err := profile.Import(context.Background(), path)
		if err != nil {
			p.message = err.Error()
			return
		}
		p.message = ""
		p.reload(saved.Ref)
		p.success = "Profile imported."
		p.refresh()
	})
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
	p.chooser.file("Export show profile", name+".jive-profile", &p.message, func(path string) {
		if err := writeNewFile(path, data); err != nil {
			p.message = err.Error()
		} else {
			p.message, p.success = "", "Exported "+filepath.Base(path)
		}
	})
}

func (p *profilePanel) back() {
	if p.deleting.ID != "" {
		p.deleting, p.focus = profileChoice{}, true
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
		item, _ := p.list.SelectedItem()
		switch {
		case p.deleting.ID != "":
			c.SetFocused(&p.cancel.button, true)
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
	case p.draft != nil && commandKey() && !transportModifier() && p.root.textSizeKeys():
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
	switch {
	case p.deleting.ID != "":
		label(&p.title, "Delete profile?", theme.ink, 1.35, true)
		a.AddWidget(&p.name)
		label(&p.name, p.deleting.name, theme.ink, 1.15, true)
		label(&p.status, "Remove this profile from the list on this computer.\nSaved episodes keep their settings, artwork and clips.", theme.subtle, 1, false)
		p.cancel.add(c, a, "", "Cancel", "Keep this profile", true, p.back)
		p.confirm.add(c, a, "remove", "Delete profile", "Remove this profile from the list", true, func() {
			err := profile.Delete(p.deleting.Ref)
			p.back()
			if err != nil {
				p.message = err.Error()
				return
			}
			p.reload(p.current)
			p.success = "Profile deleted. Saved episodes keep their settings."
		})
		p.confirm.tint(c, theme.warning.fill)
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

func (p *profilePanel) buildChoices(c *guigui.Context, a *guigui.ChildAdder) {
	label(&p.title, profilesTitle, theme.ink, 1.35, true)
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
	label(&p.name, choice.name, theme.ink, 1.15, true)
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
		if choice.episodeOnly {
			kind, note = "Episode only", "Export this revision for handover."
		} else if choice.previous {
			kind, note = "Earlier version", "Select the latest revision to edit."
		}
		if !choice.previous {
			p.edit.add(c, a, "", "Edit…", "Edit the latest revision", true, func() { p.begin(choice.Ref) })
			p.remove.add(c, a, "remove", "Delete profile…", "Remove this profile from the list", true, func() {
				p.deleting, p.message, p.success, p.focus = choice, "", "", true
			})
		}
		p.export.add(c, a, "", "Export…", "Save this revision without episode data", true, func() { p.exportProfile(choice) })
	}
	label(&p.detail, fmt.Sprintf("%s   ·   Revision %.8s", kind, choice.Revision), theme.accent.text, 1, false)
	label(&p.note, note, theme.subtle, 1, false)
	label(&p.status, "New and imported profiles do not change existing episodes.", theme.subtle, 1, false)
	if p.show != nil {
		a.AddWidget(&p.episode)
		p.clear.add(c, a, "", "No profile", "Remove branding but keep all assigned clips", p.current.ID != "", func() { p.useProfile(profile.Ref{}) })
		canUse := choice.Ref != p.current && !choice.episodeOnly && (!builtin || !p.locked)
		p.use.add(c, a, "", "Use profile", "Apply this revision without changing assigned clips", canUse, func() { p.useProfile(choice.Ref) })
		p.use.tint(c, theme.accent.fill)
	}
}

func (p *profilePanel) Measure(c *guigui.Context, _ guigui.Constraints) image.Point {
	u := bw.UnitSize(c)
	switch {
	case p.deleting.ID != "":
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
	if p.deleting.ID != "" {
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
	item, _ := p.list.SelectedItem()
	if item.Value.Ref == profile.LinuxMatters {
		if p.locked {
			l.LayoutWidget(&p.pin, row(x, 11*u/2, 6*u))
			p.unlock.place(l, row(x+13*u/2, 11*u/2, 4*u))
		}
	} else {
		if !item.Value.previous {
			p.edit.place(l, row(x, 11*u/2, 3*u))
			p.remove.place(l, row(x+8*u, 11*u/2, 13*u/2))
			x += 7 * u / 2
		}
		p.export.place(l, row(x, 11*u/2, 4*u))
	}
	l.LayoutWidget(&p.status, image.Rect(0, 7*u, w, 35*u/4).Add(body.Min))
	if p.show != nil {
		l.LayoutWidget(&p.episode, row(0, 35*u/4, w-10*u))
		p.clear.place(l, row(w-19*u/2, 35*u/4, 4*u))
		p.use.place(l, row(w-5*u, 35*u/4, 5*u))
	}
}
