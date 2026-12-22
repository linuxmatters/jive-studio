package desktop

import (
	"context"
	"path/filepath"
	"slices"
	"strings"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/review"
)

func (p *musicPanel) dropdown(c *guigui.Context, a *guigui.ChildAdder, t *tool, name, tip string) {
	t.add(c, a, "down", name, tip, true, func() {
		p.menuFor = t
		p.menu.SetOpen(true)
	})
	t.button.SetIconAlign(bw.IconAlignEnd)
}

func (p *musicPanel) buildMenu(c *guigui.Context, a *guigui.ChildAdder) {
	a.AddWidget(&p.menu)
	c.SetFocused(p, true)
	var items []bw.PopupMenuItem[int]
	var actions []func()
	add := func(text string, checked bool, act func()) {
		items = append(items, bw.PopupMenuItem[int]{Text: text, Checked: checked, Disabled: act == nil, Value: len(items)})
		actions = append(actions, act)
	}
	r := p.root
	m := r.session.Music
	index := p.row - firstBreakRow
	switch p.menuFor {
	case &p.marker:
		b := m.Breaks[index]
		at := r.markSample()
		if r.mixEnd > 0 {
			at = p.breakAt
		}
		moved := b.Anchor != at-r.session.OriginFrame || !b.MatchesWord(r.session)
		lo, hi := r.programme()
		if r.session.Synced() && moved && at >= lo && at < hi {
			add("Move to "+exactClock(sampleMS(at))+" in source", false, func() {
				p.placeBreak(r, r.markerTarget(), index)
			})
		} else {
			add("Choose a new position in Edit", false, nil)
		}
		add("Remove marker", false, func() {
			m.Breaks = slices.Delete(slices.Clone(m.Breaks), index, index+1)
			if r.changeMusic(m) {
				p.row = introRow
			}
		})
	case &p.gap:
		b := m.Breaks[index]
		change := func(join, shorten bool) {
			m.Breaks = slices.Clone(m.Breaks)
			m.Breaks[index].Join, m.Breaks[index].Shorten = join, shorten
			r.changeMusic(m)
		}
		if !b.Join && r.musicIssue == "" {
			add("After previous segment", false, func() { change(true, b.Shorten) })
		}
		add(gapName(b), true, nil)
		// A join can sit over a saved shortened gap. Restore that first,
		// then let the producer restore the original timing separately.
		if b.Join || b.Shorten {
			previous := review.Break{Shorten: b.Join && b.Shorten}
			add("Restore: "+gapName(previous), false, func() { change(false, previous.Shorten) })
		}
	case &p.lane:
		p.clipChoices(add)
	}
	p.menu.SetItems(items)
	p.menu.OnItemSelected(func(_ *guigui.Context, i int) {
		p.pending = actions[i]
	})
	// The menu stays in the tree during its closing animation. Do not
	// remove the marker or change its row until the last build is over.
	p.menu.OnClose(func(_ *guigui.Context, _ bw.PopupCloseReason) {
		if p.pending != nil {
			apply := p.pending
			p.pending = nil
			apply()
		}
	})
}

func (p *musicPanel) clipChoices(add func(string, bool, func())) {
	r := p.root
	m := r.session.Music
	if !p.advert {
		settings, err := profile.Resolve(r.exportPanel.details.Profile)
		if err != nil {
			add("Restore profile in Show…", false, func() { r.switchWorkspace(editingShow) })
		}
		roles := settings.Bumpers()
		switch p.row {
		case introRow:
			roles = []string{"intro"}
		case outroRow:
			roles = []string{"outro"}
		}
		for _, role := range roles {
			if _, ok := settings.Music[role]; !ok {
				continue
			}
			selected := p.ready && p.clip.Profile == settings.Ref && p.clip.Role == role
			add(settings.ClipName(role), selected, func() {
				if selected {
					return
				}
				clip, err := review.OpenProfileClip(context.Background(), settings.Ref, role)
				if err != nil {
					r.notice = err.Error()
					return
				}
				p.assign(clip)
			})
		}
	}
	if p.row >= firstBreakRow && !p.advert && m.Sting != nil {
		b := m.Breaks[p.row-firstBreakRow]
		if b.Silent || b.Clip != nil {
			add("Use default", false, p.inheritSting)
		}
		add("Edit shared bumper", false, func() {
			r.stopMusicPreview()
			p.row = stingRow
		})
	}
	action := "Choose audio file…"
	if p.clip != nil {
		action = "Replace with audio file…"
	}
	add(action, false, func() { p.pickClip(false) })
	if p.clip != nil {
		action = "Detach clip"
		if p.row == stingRow {
			action = "Detach from all shared segments"
		}
		add(action, false, func() { p.assign(nil) })
	}
	if !p.advert {
		add("Reuse music from project…", false, func() { p.pickClip(true) })
	}
}

func (p *musicPanel) pickClip(project bool) {
	r := p.root
	r.stopMusicPreview()
	title := "Choose a FLAC or WAV"
	if project {
		title = "Choose a .jive project to reuse its intro, shared bumper and outro"
	}
	path, err := chooseFile(title, "")
	switch {
	case err != nil:
		r.notice = err.Error()
	case path == "":
		return
	case project != strings.EqualFold(filepath.Ext(path), ".jive"):
		// Picking a single file must never replace the whole show's music.
		r.notice = title
	default:
		p.drop(r, path)
	}
}
