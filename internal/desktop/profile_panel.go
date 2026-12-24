package desktop

import (
	"context"
	"image"
	"image/color"
	"path/filepath"
	"slices"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

var profilesTitle = i18n.Message{ID: "podcast-profiles", Other: "Podcast profiles"}

// profilePanel is the screen with the profiles on this computer, or the editor
// of one of them. Like the models, it is a popup that fills the window.
type profilePanel struct {
	guigui.DefaultWidget
	popup                          bw.Popup
	chooser                        *fileChooser
	root                           *studio
	app                            *importer
	show                           *showPanel // Nil without an open project.
	ring                           focusRing
	installed                      []profile.Settings
	selected, first                int // The large profile, and the first small one in view.
	last                           string
	done, load, use, edit, export  control
	remove, create, earlier, later control
	others                         guigui.WidgetSlice[*control]
	deleting, incoming             profile.Settings // Waiting for an answer.
	current                        profile.Settings
	message, success               string
	focus                          bool
	draft                          *profileEditor
	inView                         int
}

func (p *profilePanel) open(show *showPanel) {
	p.show, p.message, p.success = show, "", ""
	p.current, p.ring, p.first = profile.Settings{}, focusRing{}, 0
	if show != nil {
		p.current = show.root.exportPanel.details.Profile
	}
	p.last = profile.Last().ID
	id := p.current.ID
	if id == "" {
		id = p.last
	}
	p.reload(id)
	p.popup.SetOpen(true)
}

func (p *profilePanel) reload(selected string) {
	var err error
	if p.installed, err = profile.List(); err != nil {
		p.message = err.Error()
	}
	p.app.looks.find(p.app.ctx, p.installed)
	p.selected = max(0, slices.IndexFunc(p.installed, func(s profile.Settings) bool { return s.ID == selected }))
	p.focus = true
}

// choices counts the profiles. An episode can also have none.
func (p *profilePanel) choices() int {
	if p.show != nil {
		return len(p.installed) + 1
	}
	return len(p.installed)
}

// choice returns the large profile, which has no ID for No profile.
func (p *profilePanel) choice() profile.Settings {
	if p.selected < len(p.installed) {
		return p.installed[p.selected]
	}
	return profile.Settings{}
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
		p.show.root.notice = locale.Say(i18n.Message{
			ID:    "profile-not-remembered",
			Other: "New projects will not start with this profile: {{.Error}}",
		}, locale.With{"Error": err})
	}
}

func (p *profilePanel) importProfile() {
	p.chooser.file(locale.Say(i18n.Message{ID: "import-podcast-profile", Other: "Import podcast profile"}), "", &p.message, func(path string) {
		s, err := profile.Read(context.Background(), path)
		if err != nil {
			p.message = err.Error()
			return
		}
		old, err := profile.Installed(s.ID)
		if err == nil && old.Revision != s.Revision && !s.Updated.After(old.Updated) {
			p.reload(s.ID)
			p.incoming, p.message, p.success = s, "", ""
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
	p.success = locale.Say(i18n.Message{ID: "profile-imported", Other: "Profile imported."})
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
	p.chooser.file(locale.Say(i18n.Message{ID: "export-podcast-profile", Other: "Export podcast profile"}), choice.Name+".jive-profile", &p.message, func(path string) {
		if err := writeNewFile(path, data); err != nil {
			p.message = err.Error()
		} else {
			p.message, p.success = "", locale.Say(i18n.Message{ID: "exported-file", Other: "Exported {{.File}}"}, locale.With{"File": filepath.Base(path)})
		}
	})
}

func (p *profilePanel) back() {
	switch {
	case p.deleting.ID != "" || p.incoming.ID != "":
		p.deleting, p.incoming, p.focus = profile.Settings{}, profile.Settings{}, true
	case p.draft == nil:
		p.popup.SetOpen(false)
	case !p.draft.clips.stopTyping():
		p.draft.clips.stop()
		p.draft, p.message, p.focus = nil, "", true
	}
}

func (p *profilePanel) Tick(c *guigui.Context, _ *guigui.WidgetBounds) error {
	if p.draft != nil {
		p.draft.tick(c, p)
		menu := p.draft.menuOpen
		p.draft.menuOpen = p.draft.menu.IsOpen()
		if menu || p.draft.menuOpen {
			return nil
		}
	}
	if c.Passthrough(p) || p.chooser.pending != nil {
		return nil
	}
	switch {
	case p.focus:
		if p.draft != nil {
			c.SetFocused(&p.draft.name.input, true)
		} else {
			c.SetFocused(p, true)
		}
		p.focus = false
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		p.back()
		guigui.RequestRebuild()
	case p.draft != nil && commandKey() && !transportModifier() && letterPressed(ebiten.KeyS):
		p.draft.store(p)
		guigui.RequestRebuild()
	case p.draft != nil && commandKey() && !transportModifier() && p.root.textSizeKeys():
		guigui.RequestRebuild()
	default:
		p.ring.keys(c)
	}
	return nil
}

func (p *profilePanel) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	p.ring.writeStateKey(k)
}

func (p *profilePanel) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	c.SetButtonInputReceptive(p, true)
	// Draw reads almost everything, and each change comes with a rebuild.
	guigui.RequestRedraw(p)
	p.ring.reset()
	if p.draft != nil {
		p.draft.build(p, a)
		return nil
	}
	p.load.text, p.load.act = locale.Say(i18n.Message{
		ID:          "import-ask",
		Description: "A button that opens a file chooser.",
		Other:       "Import…",
	}), p.importProfile
	p.done.text, p.done.act = locale.Say(doneText), func() { p.popup.SetOpen(false) }
	p.ring.add(a, &p.load)
	p.ring.add(a, &p.done)
	p.buildActions(a)
	p.buildOthers(a)
	return nil
}

func (p *profilePanel) buildActions(a *guigui.ChildAdder) {
	s := p.choice()
	p.use.act, p.edit.look, p.remove.glyph = nil, plain, "remove"
	switch {
	case p.deleting.ID != "":
		p.remove.text, p.remove.act = locale.Say(i18n.Message{ID: "delete-profile", Other: "Delete profile"}), func() {
			p.back()
			if err := profile.Delete(s.ID); err != nil {
				p.message = err.Error()
				return
			}
			p.reload(p.current.ID)
			p.success = locale.Say(i18n.Message{
				ID:    "profile-deleted-saved-projects-keep-their-own-copy",
				Other: "Profile deleted. Saved projects keep their own copy.",
			})
		}
		p.edit.glyph, p.edit.text, p.edit.act = "", locale.Say(keepText), p.back
		p.ring.add(a, &p.remove)
		p.ring.add(a, &p.edit)
		return
	case p.incoming.ID != "":
		incoming := p.incoming
		p.remove.glyph = ""
		p.remove.text, p.remove.act = locale.Say(i18n.Message{ID: "replace-profile", Other: "Replace profile"}), func() {
			p.back()
			p.install(incoming)
		}
		p.edit.glyph, p.edit.text, p.edit.act = "", locale.Say(keepText), p.back
		p.ring.add(a, &p.remove)
		p.ring.add(a, &p.edit)
		return
	}
	if p.show != nil {
		p.use.text, p.use.look = locale.Say(i18n.Message{ID: "use-profile", Other: "Use profile"}), primary
		if s.ID == "" {
			p.use.text = locale.Say(i18n.Message{ID: "use-no-profile", Other: "Use no profile"})
		}
		if s.Ref != p.current.Ref {
			p.use.act = func() { p.useProfile(s.ID) }
		}
		p.ring.add(a, &p.use)
	} else {
		p.edit.look = primary
	}
	if s.ID == "" {
		return
	}
	p.edit.glyph, p.edit.text, p.edit.act = "edit", locale.Say(i18n.Message{
		ID:          "edit-profile",
		Description: "A verb. The button that changes a podcast profile.",
		Other:       "Edit",
	}), func() { p.begin(s.ID) }
	p.export.glyph, p.export.text, p.export.act = "document", locale.Say(i18n.Message{
		ID:          "export-ask",
		Description: "A button that opens a file chooser.",
		Other:       "Export…",
	}), func() { p.exportProfile(s) }
	p.remove.text, p.remove.act = locale.Say(deleteAskText), func() { p.deleting, p.message, p.success = s, "", "" }
	p.ring.add(a, &p.edit)
	p.ring.add(a, &p.export)
	p.ring.add(a, &p.remove)
}

// buildOthers adds a small tile for each profile that is not the large one.
func (p *profilePanel) buildOthers(a *guigui.ChildAdder) {
	p.others.SetLen(p.choices())
	p.inView = max(1, p.inView)
	p.first = max(0, min(p.first, p.choices()-p.inView))
	for i, n := 0, 0; i < p.choices(); i++ {
		if i == p.selected {
			continue
		}
		if n++; n <= p.first || n > p.first+p.inView-1 {
			continue
		}
		name, glyph := locale.Say(noProfileText), "microphone"
		var cover *ebiten.Image
		if i < len(p.installed) {
			name, glyph, cover = p.installed[i].Name, "cover", p.app.looks.cover(p.installed[i].Revision)
		}
		tile := p.others.At(i)
		tile.act = func() {
			p.selected, p.message, p.success, p.deleting, p.incoming = i, "", "", profile.Settings{}, profile.Settings{}
		}
		tile.paint = func(c liveCanvas, r image.Rectangle, over bool) {
			square, edge, ink := image.Rect(r.Min.X, r.Min.Y, r.Min.X+r.Dy(), r.Max.Y).Inset(1), theme.line, theme.subtle
			if over {
				edge, ink = theme.subtle, theme.ink
			}
			c.cover(cover, glyph, square, edge, 1)
			c.note(name, square.Max.X+c.u/2, (r.Min.Y+r.Max.Y)/2, r.Max.X-square.Max.X-c.u/2, ink, text.AlignStart)
		}
		p.ring.add(a, tile)
	}
	p.create.act = func() { p.begin("") }
	p.create.paint = func(c liveCanvas, r image.Rectangle, over bool) {
		square, ink := image.Rect(r.Min.X, r.Min.Y, r.Min.X+r.Dy(), r.Max.Y), theme.subtle
		if over {
			ink = theme.ink
		}
		c.dashes(square, theme.line)
		middle := square.Min.Add(square.Size().Div(2))
		c.put("+", middle.X, middle.Y, 2.4, ink, false, text.AlignCenter)
		c.put(locale.Say(newProfileText), square.Max.X+c.u/2, middle.Y, 1.1, theme.ink, true, text.AlignStart)
	}
	p.ring.add(a, &p.create)
	if p.choices() <= p.inView {
		return
	}
	p.earlier.act, p.later.act = nil, nil
	p.earlier.paint, p.later.paint = pageArrow(&p.earlier, "‹"), pageArrow(&p.later, "›")
	if p.first > 0 {
		p.earlier.act = func() { p.first-- }
	}
	if p.first+p.inView < p.choices() {
		p.later.act = func() { p.first++ }
	}
	p.ring.add(a, &p.earlier)
	p.ring.add(a, &p.later)
}

// cover draws a picture on its box, or a symbol until there is one.
func (c liveCanvas) cover(img *ebiten.Image, glyph string, r image.Rectangle, edge color.RGBA, width int) {
	c.box(r, theme.chrome, edge, width)
	if img != nil {
		c.picture(img, r)
		return
	}
	c.glyph(glyph, r.Min.Add(r.Size().Div(2)), r.Dy()*3/8, theme.subtle)
}

type profilePlan struct {
	page, cover, row image.Rectangle // The row is for the buttons.
	x, strip         int
	tile, cell       int // The height of a small profile, and its place.
}

func (p *profilePanel) plan(b image.Rectangle, u int) profilePlan {
	r := page(b, u, 40)
	y := r.Min.Y + 3*u
	size := min(11*u, r.Max.Y-y-5*u)
	v := profilePlan{page: r, cover: image.Rect(r.Min.X, y+u/4, r.Min.X+size, y+u/4+size)}
	v.x = v.cover.Max.X + 3*u/2
	v.row = image.Rect(v.x, v.cover.Max.Y-5*u/4, r.Max.X, v.cover.Max.Y)
	v.strip = v.cover.Max.Y + 3*u/2
	v.tile = min(4*u, r.Max.Y-v.strip-u/2)
	v.cell = v.tile + 6*u
	return v
}

func (p *profilePanel) Layout(ctx *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(ctx)
	if p.draft != nil {
		p.draft.layout(ctx, p, within(b.Bounds(), u), l)
		return
	}
	v := p.plan(within(b.Bounds(), u), u)
	r := v.page
	done := r.Max.X - wide(ctx, 4*u, &p.done)
	p.ring.place(l, &p.done, image.Rect(done, r.Min.Y, r.Max.X, r.Min.Y+5*u/4))
	p.ring.place(l, &p.load, image.Rect(done-u/2-wide(ctx, 4*u, &p.load), r.Min.Y, done-u/2, r.Min.Y+5*u/4))
	x := v.x
	put := func(button *control, least int) {
		width := wide(ctx, least, button)
		p.ring.place(l, button, image.Rect(x, v.row.Min.Y, x+width, v.row.Max.Y))
		x += width + u/2
	}
	switch {
	case p.deleting.ID != "" || p.incoming.ID != "":
		put(&p.remove, 6*u)
		put(&p.edit, 4*u)
	default:
		if p.show != nil {
			put(&p.use, 11*u/2)
		}
		put(&p.edit, 4*u)
		put(&p.export, 9*u/2)
		put(&p.remove, 9*u/2)
	}
	room := (r.Dx() + u/2) / v.cell
	if p.choices() > room {
		room = (r.Dx() - 5*u/2) / v.cell
		y := v.strip + v.tile/2 - u/2
		p.ring.place(l, &p.earlier, image.Rect(r.Max.X-9*u/4, y, r.Max.X-5*u/4, y+u))
		p.ring.place(l, &p.later, image.Rect(r.Max.X-u, y, r.Max.X, y+u))
	}
	if room != p.inView {
		p.inView = room // The window has another width.
		guigui.RequestRebuild()
	}
	at := 0
	next := func() image.Rectangle {
		x := r.Min.X + at*v.cell
		at++
		return image.Rect(x, v.strip, x+v.cell-u/2, v.strip+v.tile)
	}
	for i, n := 0, 0; i < min(p.choices(), p.others.Len()); i++ {
		if i == p.selected {
			continue
		}
		if n++; n > p.first && n < p.first+p.inView {
			p.ring.place(l, p.others.At(i), next())
		}
	}
	p.ring.place(l, &p.create, next())
}

func (p *profilePanel) Draw(ctx *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	u := bw.UnitSize(ctx)
	c := liveCanvas{ctx: ctx, dst: dst, u: u}
	c.fill(b.Bounds(), theme.paper)
	if p.draft != nil {
		p.draft.draw(p, c, within(b.Bounds(), u))
		p.ring.draw(c)
		return
	}
	v, s := p.plan(within(b.Bounds(), u), u), p.choice()
	c.header(v.page, locale.Say(profilesTitle), locale.Say(i18n.Message{
		ID:    "the-artwork-music-tags-and-templates-that-every",
		Other: "The artwork, music, tags and templates that every episode of a show shares.",
	}))
	name, detail, glyph := s.Name, s.Version(), "cover"
	if s.ID == "" {
		name, detail, glyph = locale.Say(noProfileText), locale.Say(i18n.Message{
			ID:    "no-artwork-tags-or-templates-the-episode-keeps",
			Other: "No artwork, tags or templates. The episode keeps its clips.",
		}), "microphone"
	}
	if p.choices() == 0 {
		name, detail = locale.Say(i18n.Message{ID: "no-profiles-yet", Other: "No profiles yet"}), locale.Say(i18n.Message{
			ID:    "create-a-profile-or-import-one-that-a",
			Other: "Create a profile, or import one that a co-host shared.",
		})
	}
	c.cover(p.app.looks.cover(s.Revision), glyph, v.cover, theme.accent.fill, 3)
	room := v.page.Max.X - v.x
	c.put(c.fit(name, 1.7, true, room), v.x, v.cover.Min.Y+u/2, 1.7, theme.ink, true, text.AlignStart)
	c.put(p.about(s), v.x, v.cover.Min.Y+7*u/4, 1, theme.accent.text, false, text.AlignStart)
	c.put(detail, v.x, v.cover.Min.Y+11*u/4, 1, theme.subtle, false, text.AlignStart)
	if look := p.app.looks.known[s.Revision]; look != nil && s.ID != "" {
		drawClips(c, look.clips, image.Rect(v.x, v.cover.Min.Y+4*u, v.page.Max.X, v.row.Min.Y-u/2))
	}
	status, colour := p.success, theme.accent.text
	switch {
	case p.deleting.ID != "":
		status, colour = locale.Say(i18n.Message{
			ID:          "delete-profile-ask",
			Description: "Name is a podcast profile.",
			Other:       "Delete {{.Name}} from this computer? Saved projects keep their own copy.",
		}, locale.With{"Name": s.Name}), theme.warning.text
	case p.incoming.ID != "":
		status, colour = locale.Say(i18n.Message{
			ID:          "profile-not-newer",
			Description: "Version says when the profile changed.",
			Other:       "This file is not newer. Replace your profile with it? File: {{.Version}}.",
		}, locale.With{"Version": p.incoming.Version()}), theme.warning.text
	case p.message != "":
		status, colour = p.message, theme.warning.text
	}
	c.note(status, v.x, v.cover.Max.Y+7*u/8, room, colour, text.AlignStart)
	p.ring.draw(c)
}

// about says how this profile relates to the episode, or to new projects.
func (p *profilePanel) about(s profile.Settings) string {
	switch {
	case p.show != nil && s.Ref == p.current.Ref:
		if s.ID == "" {
			return locale.Say(i18n.Message{ID: "this-episode-has-no-profile", Other: "This episode has no profile"})
		}
		return locale.Say(i18n.Message{
			ID:    "this-episode-uses-this-profile",
			Other: "This episode uses this profile",
		})
	case p.show != nil && s.ID == p.current.ID:
		return locale.Say(i18n.Message{
			ID:          "profile-another-version",
			Description: "Version says when the profile changed.",
			Other:       "This episode uses another version. {{.Version}}",
		}, locale.With{"Version": p.current.Version()})
	case s.ID != "" && s.ID == p.last:
		return locale.Say(i18n.Message{
			ID:    "new-projects-start-with-this-profile",
			Other: "New projects start with this profile",
		})
	}
	return ""
}

// drawClips shows at most four clips in two columns.
func drawClips(c liveCanvas, clips []clipView, r image.Rectangle) {
	u := c.u
	width, lane := (r.Dx()-u/2)/2, r.Dy()/2
	for i, clip := range clips[:min(4, len(clips))] {
		at := r.Min.Add(image.Pt(i%2*(width+u/2), i/2*lane))
		box := image.Rect(0, 0, width, lane-u/3).Add(at)
		c.box(box, theme.chrome, theme.line, 1)
		name := clip.name
		if i == 3 && len(clips) > 4 {
			name = facts(name, locale.Say(i18n.Message{
				ID:          "more-clips",
				Description: "A count of clips that the card does not show.",
				One:         "{{.Count}} more",
				Other:       "{{.Count}} more",
			}, locale.With{"Count": len(clips) - 4}))
		}
		c.put(c.fit(name, 1, true, width-u), box.Min.X+u/2, box.Min.Y+3*u/5, 1, theme.music.text, true, text.AlignStart)
		drawClipWave(c.dst, image.Rect(box.Min.X+u/2, box.Min.Y+u, box.Max.X-u/2, box.Max.Y-u/5), clip.peaks, max(3, u/8))
	}
}
