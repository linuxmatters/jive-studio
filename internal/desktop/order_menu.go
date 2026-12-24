package desktop

import (
	"context"
	"path/filepath"
	"slices"
	"strings"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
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
			add(locale.Say(i18n.Message{
				ID:          "move-to-source",
				Description: "Time is a time in the recordings.",
				Other:       "Move to {{.Time}} in source",
			}, locale.With{"Time": exactClock(sampleMS(at))}), false, func() {
				p.placeBreak(r, r.markerTarget(), index)
			})
		} else {
			add(locale.Say(i18n.Message{ID: "choose-a-new-position-in-edit", Other: "Choose a new position in Edit"}), false, nil)
		}
		add(locale.Say(i18n.Message{ID: "remove-marker", Other: "Remove marker"}), false, func() {
			m.Breaks = slices.Delete(slices.Clone(m.Breaks), index, index+1)
			if r.changeMusic(m) {
				p.row = introRow
			}
		})
	case &p.gap:
		b := m.Breaks[index]
		// Joining can sit over a gap that an older mix shortened. Offer that
		// treatment too, because it exists only in saved projects.
		choices := []review.Break{{Join: true, Close: true}, {Join: true}, {Shorten: true}, {}}
		for _, choice := range choices {
			name, selected := gapName(choice), gapOf(choice) == gapOf(b)
			if choice.Shorten && !b.Shorten {
				continue
			}
			var act func()
			if !selected && (r.musicIssue == "" || !choice.Join) {
				act = func() {
					m.Breaks = slices.Clone(m.Breaks)
					next := &m.Breaks[index]
					next.Join, next.Close = choice.Join, choice.Close
					next.Shorten = b.Shorten && (choice.Join || choice.Shorten)
					r.changeMusic(m)
				}
			}
			add(name, selected, act)
		}
	case &p.lane:
		p.clipChoices(add)
	}
	p.menuRows.show(&p.menu, r.page.size, nil, items...)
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
		settings := r.exportPanel.details.Profile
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
			selected := p.ready && p.clip.Profile == settings.ID && p.clip.Role == role
			add(settings.ClipName(role), selected, func() {
				if selected {
					return
				}
				clip, err := review.OpenProfileClip(context.Background(), settings, role)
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
			add(locale.Say(i18n.Message{
				ID:          "use-default-clip",
				Description: "Use the clip from the profile again.",
				Other:       "Use default",
			}), false, p.inheritSting)
		}
		add(locale.Say(i18n.Message{ID: "edit-shared-bumper", Other: "Edit shared bumper"}), false, func() {
			r.stopMusicPreview()
			p.row = stingRow
		})
	}
	action := locale.Say(i18n.Message{ID: "choose-audio-file", Other: "Choose audio file…"})
	if p.clip != nil {
		action = locale.Say(i18n.Message{ID: "replace-with-audio-file", Other: "Replace with audio file…"})
	}
	add(action, false, func() { p.pickClip(false) })
	if p.clip != nil {
		action = locale.Say(i18n.Message{ID: "detach-clip", Other: "Detach clip"})
		if p.row == stingRow {
			action = locale.Say(i18n.Message{
				ID:    "detach-from-all-shared-segments",
				Other: "Detach from all shared segments",
			})
		}
		add(action, false, func() { p.assign(nil) })
	}
	if !p.advert {
		add(locale.Say(i18n.Message{ID: "reuse-music-from-project", Other: "Reuse music from project…"}), false, func() { p.pickClip(true) })
	}
}

func (p *musicPanel) pickClip(project bool) {
	r := p.root
	r.stopMusicPreview()
	title := locale.Say(i18n.Message{ID: "choose-a-flac-or-wav", Other: "Choose a FLAC or WAV"})
	if project {
		title = locale.Say(i18n.Message{
			ID:    "choose-a-jive-project-to-reuse-its-intro",
			Other: "Choose a .jive project to reuse its intro, shared bumper and outro",
		})
	}
	r.chooser.file(title, "", &r.notice, func(path string) {
		// Picking a single file must never replace the whole show's music.
		if project != strings.EqualFold(filepath.Ext(path), ".jive") {
			r.notice = title
			return
		}
		p.drop(r, path)
	})
}
