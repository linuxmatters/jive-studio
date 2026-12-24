package desktop

import (
	"cmp"
	"context"
	"errors"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

type showPanel struct {
	guigui.DefaultWidget
	root                            *studio
	profiles                        *profilePanel
	episode                         episodePanel
	website                         websitePanel
	video                           videoPanel
	picker                          releasePicker
	details, pick, sync, models     tool
	project, heading, profileName   bw.Text
	version, clips, templates       bw.Text
	projectTip, profileTip, clipTip exportTip
	art                             bw.Image
	dividers                        [3]bw.Divider
	recordings, computer, local     bw.Text
	scroll                          bw.Panel
	sources                         recordingList
	canSync                         bool
}

func (p *showPanel) focusedInput(c *guigui.Context) *bw.TextInput {
	for _, row := range p.sources.rows.All() {
		if c.IsFocusedOrHasFocusedDescendant(&row.name) {
			return &row.name
		}
	}
	for _, input := range []*bw.TextInput{
		&p.episode.number.input, &p.episode.title.input, &p.episode.summary.input,
		&p.website.editor, &p.video.title.input, &p.video.description.input,
	} {
		if c.IsFocusedOrHasFocusedDescendant(input) {
			return input
		}
	}
	return nil
}

func applyProfile(pub *review.Publication, settings profile.Settings) {
	if pub.Hosts == pub.Profile.Hosts {
		pub.Hosts = settings.Hosts
	}
	pub.Profile, pub.Show = settings, settings.Name
}

func (p *showPanel) selectProfile(settings profile.Settings) {
	draft := &p.root.exportPanel
	if settings.Ref != draft.details.Profile.Ref {
		applyProfile(&draft.details, settings)
		draft.change()
	}
	draft.preview.thumbnail = nil
}

// UpdateProfile moves the episode to another version of its profile. Save the
// branding, templates and clips together, so that it never mixes versions.
// Undo keeps the new clips for the same reason.
func (p *showPanel) updateProfile(settings profile.Settings) error {
	r := p.root
	draft := &r.exportPanel
	from, replaced := draft.details.Profile, make(map[*review.Clip]*review.Clip)
	var err error
	update := func(m review.Music) review.Music {
		next, failed := m.WithProfile(context.Background(), from, settings, replaced)
		err = errors.Join(err, failed)
		return next
	}
	next := *r.session
	next.Music = update(next.Music)
	undo, redo := slices.Clone(r.editUndo), slices.Clone(r.editRedo)
	for _, steps := range [][]decisions{undo, redo} {
		for i := range steps {
			steps[i].music = update(steps[i].music)
		}
	}
	if err != nil {
		return err
	}
	pub := draft.details
	if next.Publication != nil {
		pub = *next.Publication // Leave an unfinished draft for the next save.
	}
	applyProfile(&pub, settings)
	next.Publication = &pub
	if err := next.CheckBounds(r.length); err != nil {
		return err
	}
	if err := next.Save(); err != nil {
		return err
	}
	applyProfile(&draft.details, settings)
	draft.preview.thumbnail = nil
	r.session, r.editUndo, r.editRedo = &next, undo, redo
	r.remixInPlace(r.player.Position())
	r.notice = locale.Say(i18n.Message{ID: "profile-updated", Other: "Profile updated"})
	if len(replaced) != 0 {
		r.notice = locale.Say(i18n.Message{
			ID:    "profile-updated-check-the-transitions-in-order",
			Other: "Profile updated. Check the transitions in Order",
		})
	}
	return nil
}

// SyncAction offers to bring the episode and the installed profile together.
func (p *showPanel) syncAction(c *guigui.Context, a *guigui.ChildAdder) bool {
	r := p.root
	settings := r.exportPanel.details.Profile
	installed, err := profile.Installed(settings.ID)
	switch {
	case errors.Is(err, os.ErrNotExist):
		p.sync.add(c, a, "", locale.Say(i18n.Message{ID: "add-to-my-profiles", Other: "Add to my profiles"}), locale.Say(i18n.Message{
			ID:    "keep-this-episodes-profile-on-this-computer-for",
			Other: "Keep this episode's profile on this computer, for new episodes",
		}), true, func() {
			if err := profile.Install(settings); err != nil {
				r.notice = err.Error()
				return
			}
			r.notice = locale.Say(i18n.Message{ID: "added-to-profiles", Other: "Added {{.Name}} to your profiles"}, locale.With{"Name": settings.Name})
		})
	case err == nil && installed.Revision != settings.Revision && installed.Updated.After(settings.Updated):
		p.sync.add(c, a, "", locale.Say(i18n.Message{ID: "update-profile", Other: "Update profile"}), locale.Say(i18n.Message{
			ID:          "update-profile-tip",
			Description: "Version says when the profile changed.",
			Other:       "Use the version on this computer.   {{.Version}}",
		}, locale.With{"Version": installed.Version()}), true, func() {
			latest, err := profile.Load(context.Background(), settings.ID)
			if err == nil {
				err = p.updateProfile(latest)
			}
			if err != nil {
				r.notice = err.Error()
			}
		})
		p.sync.tint(c, theme.accent.fill)
	default:
		return false
	}
	return true
}

func (p *showPanel) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	r := p.root
	scale := 1.4
	if r.compact {
		scale = 1.2
	}
	for _, text := range []*bw.Text{
		&p.project, &p.heading, &p.profileName, &p.version,
		&p.clips, &p.templates, &p.recordings, &p.computer, &p.local,
	} {
		a.AddWidget(text)
		text.SetEllipsisString("…")
	}
	for i := range p.dividers {
		a.AddWidget(&p.dividers[i])
	}
	label(&p.project, r.projectFilename(), theme.ink, scale, true)
	a.AddWidget(&p.projectTip.area)
	p.projectTip.set(c, p.project.Value())
	p.details.add(c, a, "document", locale.Say(i18n.Message{ID: "episode-details", Other: "Episode details"}), locale.Say(i18n.Message{ID: "edit-the-episode-in-export", Other: "Edit the episode in Export"}), true, r.openEpisode)

	pub := r.exportPanel.details
	settings := pub.Profile
	name, version, clips, templates := locale.Say(noProfileText), "", "", ""
	if pub.Profile.ID != "" {
		version = settings.Version()
	}
	switch settings.ID {
	case "":
		p.art.SetImage(nil)
		if pub.Show != "" {
			version = locale.Say(i18n.Message{ID: "saved-show-name", Other: "Saved show name: {{.Name}}"}, locale.With{"Name": pub.Show})
		}
	default:
		name = settings.Name
		var names []string
		roles := append([]string{"intro"}, settings.Bumpers()...)
		for _, role := range append(roles, "outro") {
			if _, ok := settings.Music[role]; ok {
				names = append(names, settings.ClipName(role))
			}
		}
		clips = cmp.Or(strings.Join(names, "  ·  "), locale.Say(i18n.Message{ID: "no-clips", Other: "No clips"}))
		video := settings.VideoTitle != "" || settings.VideoDescription != ""
		switch {
		case settings.Website != "" && video:
			templates = locale.Say(i18n.Message{
				ID:    "show-notes-and-video-description-templates",
				Other: "Show Notes and Video Description templates",
			})
		case settings.Website != "":
			templates = locale.Say(showNotesTemplateText)
		case video:
			templates = locale.Say(i18n.Message{ID: "video-description-template", Other: "Video Description template"})
		default:
			templates = locale.Say(i18n.Message{ID: "no-templates", Other: "No templates"})
		}
		cover, coverErr := r.exportPanel.cover.coverImage(pub)
		if coverErr != nil {
			version = strings.Join([]string{version, locale.Say(i18n.Message{ID: "cover-not-loaded", Other: "Cannot load cover: {{.Error}}"}, locale.With{"Error": coverErr})}, "  ·  ")
		}
		p.art.SetImage(cover)
	}
	if p.art.HasImage() {
		a.AddWidget(&p.art)
	}
	label(&p.heading, locale.Say(podcastProfileText), theme.subtle, 1, false)
	label(&p.profileName, name, theme.ink, scale, true)
	label(&p.version, version, theme.subtle, 1, false)
	label(&p.clips, clips, theme.ink, 1, false)
	label(&p.templates, templates, theme.subtle, 1, false)
	a.AddWidget(&p.profileTip.area)
	p.profileTip.set(c, name+"  "+version)
	if clips != "" {
		a.AddWidget(&p.clipTip.area)
		p.clipTip.set(c, clips)
	}
	p.pick.add(c, a, "microphone", locale.Say(profilesTitle)+"…", locale.Say(i18n.Message{
		ID:    "choose-the-profile-for-this-episode",
		Other: "Choose the profile for this episode",
	}), true, func() { p.profiles.open(p) })
	p.canSync = settings.ID != "" && p.syncAction(c, a)

	label(&p.recordings, locale.Say(recordingsText), theme.ink, 1.1, true)
	a.AddWidget(&p.scroll)
	p.sources.root = r
	p.scroll.SetContent(&p.sources)
	p.scroll.SetContentConstraints(bw.PanelContentConstraintsFixedWidth)
	label(&p.computer, locale.Say(i18n.Message{ID: "on-this-computer", Other: "On this computer"}), theme.ink, 1, true)
	label(&p.local, locale.Say(i18n.Message{
		ID:    "transcription-models-stay-on-this-device",
		Other: "Transcription models stay on this device.",
	}), theme.subtle, 1, false)
	p.models.add(c, a, "waveform", locale.Say(modelsTitle)+"…", locale.Say(i18n.Message{
		ID:    "manage-transcription-models-on-this-computer",
		Other: "Manage transcription models on this computer",
	}), true, r.showModels)
	return nil
}

func (p *showPanel) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u, size := bw.UnitSize(c), bw.LineHeight(c)+2*bw.RoundedCornerRadius(c)
	w, h := min(33*u, b.Bounds().Dx()-9*u/4), b.Bounds().Dy()
	origin := b.Bounds().Min.Add(image.Pt((b.Bounds().Dx()-w)/2, 0))
	rect := func(x, y, width, height int) image.Rectangle {
		return image.Rect(x, y, x+width, y+height).Add(origin)
	}
	right := func(t *tool, y int) int {
		x := w - t.button.Measure(c, guigui.Constraints{}).X
		t.place(l, rect(x, y, w-x, size))
		return x
	}
	y, gap := min(2*u, h/15), 3*u/4
	if h < 20*u {
		y, gap = 3*u/4, u/2
	}
	end := right(&p.details, y) - gap
	project := rect(0, y, min(end, p.project.Measure(c, guigui.Constraints{}).X), size)
	l.LayoutWidget(&p.project, project)
	l.LayoutWidget(&p.projectTip.area, project)
	y += size + gap
	l.LayoutWidget(&p.dividers[0], rect(0, y, w, 1))

	y += gap
	side, x := 11*u/2, 0
	if p.art.HasImage() {
		l.LayoutWidget(&p.art, rect(0, y, side, side))
		x = side + 5*gap/4
	} else if p.clips.Value() == "" {
		side = 13 * u / 4
	}
	end = right(&p.pick, y+gap/2) - gap
	l.LayoutWidget(&p.heading, rect(x, y, end-x, u))
	name := rect(x, y+u, end-x, u)
	l.LayoutWidget(&p.profileName, name)
	l.LayoutWidget(&p.profileTip.area, name)
	end = w
	if p.canSync {
		end = right(&p.sync, y+gap+size) - gap
	}
	l.LayoutWidget(&p.version, rect(x, y+9*u/4, end-x, u))
	clips := rect(x, y+13*u/4, end-x, u)
	l.LayoutWidget(&p.clips, clips)
	if p.clips.Value() != "" {
		l.LayoutWidget(&p.clipTip.area, clips)
	}
	l.LayoutWidget(&p.templates, rect(x, y+17*u/4, end-x, u))
	y += side + gap
	l.LayoutWidget(&p.dividers[1], rect(0, y, w, 1))

	y += 3 * gap / 4
	l.LayoutWidget(&p.recordings, rect(0, y, w, size))
	y += size
	height := min(p.sources.Measure(c, guigui.Constraints{}).Y, h-y-2*gap-2*u)
	l.LayoutWidget(&p.scroll, rect(0, y, w, height))
	y += height + gap
	l.LayoutWidget(&p.dividers[2], rect(0, y, w, 1))
	y += gap
	end = right(&p.models, y+u/4) - gap
	l.LayoutWidget(&p.computer, rect(0, y, end, u))
	l.LayoutWidget(&p.local, rect(0, y+u, end, u))
}

// Keep the controls reachable when the recordings need more than one page.
type recordingList struct {
	guigui.DefaultWidget
	root *studio
	rows guigui.WidgetSlice[*recordingRow]
}

type recordingRow struct {
	guigui.DefaultWidget
	name    bw.TextInput
	nameTip bw.TooltipArea
	file    bw.Text
	path    exportTip
	divider bw.Divider
}

func (p *recordingList) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	p.rows.SetLen(len(p.root.session.Tracks))
	for i, row := range p.rows.All() {
		track := p.root.session.Tracks[i]
		a.AddWidget(&row.name)
		a.AddWidget(&row.nameTip)
		a.AddWidget(&row.file)
		a.AddWidget(&row.path.area)
		a.AddWidget(&row.divider)
		row.name.SetValue(track.Name)
		inProjectForms(&row.name)
		row.name.SetVerticalAlign(bw.VerticalAlignMiddle)
		row.name.OnValueChanged(func(_ *guigui.Context, text string, committed bool) {
			if committed && text != track.Name && !p.root.renamePresenter(i, text) {
				row.name.ForceSetValue(track.Name)
			}
		})
		row.nameTip.SetText(locale.Say(i18n.Message{
			ID:    "presenter-name-for-the-editor-transcript-and-captions",
			Other: "Presenter name for the editor, transcript and captions",
		}))
		label(&row.file, filepath.Base(track.File), theme.ink, 1, false)
		row.file.SetEllipsisString("…")
		row.path.set(c, track.File)
	}
	return nil
}

func (p *recordingList) Measure(c *guigui.Context, constraints guigui.Constraints) image.Point {
	width, _ := constraints.FixedWidth()
	step := bw.LineHeight(c) + 2*bw.RoundedCornerRadius(c) + bw.UnitSize(c)/4
	return image.Pt(width, step*p.rows.Len())
}

func (p *recordingList) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	w, step := b.Bounds().Dx(), b.Bounds().Dy()/p.rows.Len()
	for i, row := range p.rows.All() {
		at := b.Bounds().Min.Add(image.Pt(0, i*step))
		inset := bw.UnitSize(c) / 8
		name := image.Rect(0, inset, w/4-bw.UnitSize(c)/2, step-inset).Add(at)
		l.LayoutWidget(&row.name, name)
		l.LayoutWidget(&row.nameTip, name)
		file := image.Rect(w/4, 0, w, step).Add(at)
		l.LayoutWidget(&row.file, file)
		l.LayoutWidget(&row.path.area, file)
		l.LayoutWidget(&row.divider, image.Rect(0, step-1, w, step).Add(at))
	}
}
