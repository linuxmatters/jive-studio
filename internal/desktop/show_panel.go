package desktop

import (
	"cmp"
	"fmt"
	"image"
	"path/filepath"
	"strings"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/linuxmatters/jive-studio/internal/profile"
)

type showPanel struct {
	guigui.DefaultWidget
	root                            *studio
	profiles                        *profilePanel
	episode                         episodePanel
	website                         websitePanel
	video                           videoPanel
	picker                          releasePicker
	details, pick, models           tool
	project, heading, profileName   bw.Text
	revision, clips, templates      bw.Text
	projectTip, profileTip, clipTip exportTip
	art                             bw.Image
	dividers                        [3]bw.Divider
	recordings, computer, local     bw.Text
	scroll                          bw.Panel
	sources                         recordingList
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

func (p *showPanel) selectProfile(settings profile.Settings) {
	draft := &p.root.exportPanel
	pub := &draft.details
	if settings.Ref != pub.Profile {
		previous, _ := profile.Resolve(pub.Profile)
		if pub.Hosts == previous.Hosts || pub.Profile == profile.LinuxMatters && pub.Hosts == profile.LinuxMattersHosts {
			pub.Hosts = settings.Hosts
		}
		pub.Profile, pub.Show = settings.Ref, settings.Name
		draft.change()
	}
	draft.preview.thumbnail = nil
}

func (p *showPanel) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	r := p.root
	scale := 1.4
	if r.compact {
		scale = 1.2
	}
	for _, text := range []*bw.Text{
		&p.project, &p.heading, &p.profileName, &p.revision,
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
	p.details.add(c, a, "document", "Episode details", "Edit the episode in Export", true, r.openEpisode)

	pub := r.exportPanel.details
	settings, err := profile.Resolve(pub.Profile)
	name, revision, clips, templates := "No profile", "", "", ""
	colour := theme.ink
	if pub.Profile.ID != "" {
		revision = fmt.Sprintf("Revision %.8s", pub.Profile.Revision)
		if pub.Profile == profile.LinuxMatters {
			revision = "Built in  ·  " + revision
		}
	}
	switch {
	case err != nil:
		p.art.SetImage(nil)
		name = cmp.Or(pub.Show, pub.Profile.ID)
		clips, colour = "Restore this revision in Podcast profiles.", theme.warning.text
		if pub.Profile == profile.LinuxMatters {
			clips = "Unlock Linux Matters in Podcast profiles on this computer."
		}
	case settings.ID == "":
		p.art.SetImage(nil)
		if pub.Show != "" {
			revision = "Saved show name: " + pub.Show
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
		clips = cmp.Or(strings.Join(names, "  ·  "), "No clips")
		video := settings.VideoTitle != "" || settings.VideoDescription != ""
		switch {
		case settings.Website != "" && video:
			templates = "Show Notes and Video Description templates"
		case settings.Website != "":
			templates = "Show Notes template"
		case video:
			templates = "Video Description template"
		default:
			templates = "No templates"
		}
		cover, coverErr := r.exportPanel.cover.coverImage(pub)
		if coverErr != nil {
			revision += "  ·  Cannot load cover: " + coverErr.Error()
		}
		p.art.SetImage(cover)
	}
	if p.art.HasImage() {
		a.AddWidget(&p.art)
	}
	label(&p.heading, "Podcast profile", theme.subtle, 1, false)
	label(&p.profileName, name, theme.ink, scale, true)
	label(&p.revision, revision, theme.subtle, 1, false)
	label(&p.clips, clips, colour, 1, false)
	label(&p.templates, templates, theme.subtle, 1, false)
	a.AddWidget(&p.profileTip.area)
	p.profileTip.set(c, name+"  "+pub.Profile.Revision)
	if clips != "" {
		a.AddWidget(&p.clipTip.area)
		if err != nil {
			p.clipTip.set(c, err.Error())
		} else {
			p.clipTip.set(c, clips)
		}
	}
	p.pick.add(c, a, "microphone", profilesTitle+"…", "Choose the profile for this episode", true, func() { p.profiles.open(p) })

	label(&p.recordings, "Recordings", theme.ink, 1.1, true)
	a.AddWidget(&p.scroll)
	p.sources.root = r
	p.scroll.SetContent(&p.sources)
	p.scroll.SetContentConstraints(bw.PanelContentConstraintsFixedWidth)
	label(&p.computer, "On this computer", theme.ink, 1, true)
	label(&p.local, "Transcription models stay on this device.", theme.subtle, 1, false)
	p.models.add(c, a, "waveform", modelsTitle+"…", "Manage transcription models on this computer", true, r.showModels)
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
	l.LayoutWidget(&p.revision, rect(x, y+9*u/4, w-x, u))
	clips := rect(x, y+13*u/4, w-x, u)
	l.LayoutWidget(&p.clips, clips)
	if p.clips.Value() != "" {
		l.LayoutWidget(&p.clipTip.area, clips)
	}
	l.LayoutWidget(&p.templates, rect(x, y+17*u/4, w-x, u))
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
		row.name.SetVerticalAlign(bw.VerticalAlignMiddle)
		row.name.OnValueChanged(func(_ *guigui.Context, text string, committed bool) {
			if committed && text != track.Name && !p.root.renamePresenter(i, text) {
				row.name.ForceSetValue(track.Name)
			}
		})
		row.nameTip.SetText("Presenter name for the editor, transcript and captions")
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
