package desktop

import (
	"image"
	"slices"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

type pointMenu struct {
	guigui.DefaultWidget
	studio  *studio
	popup   bw.PopupMenu[int]
	rows    menuRows
	correct correctionPanel
	pending bool
	at      image.Point
	target  pointTarget
}

type pointKind int

const (
	noPoint pointKind = iota
	transcriptWord
	markerButtons
	turnTimecode
	syncHandle
	startLabel
	endLabel
)

type pointTarget struct {
	kind              pointKind
	track, start, end int
	word              int
	selected          bool
	corrected         bool
	restore           marker // The edit that covers this word, if applied.
	audio             marker // The selection or word that Cut and Mute change.
	cut               edit   // The time that Cut removes.
	canCut, canMute   bool
	risk              string // Other voices that Cut removes.
	reviews, ignored  []marker
}

func (m *pointMenu) blocked() bool { return m.popup.IsOpen() || m.correct.popup.IsOpen() }

func (m *pointMenu) build(_ *guigui.Context, a *guigui.ChildAdder, r *studio) {
	a.AddWidget(m)
	m.studio = r
	if !m.popup.IsOpen() {
		return
	}
	t, size := m.target, r.page.size
	var selected phrase
	switch t.kind {
	case transcriptWord, markerButtons:
		var items []bw.PopupMenuItem[int]
		var glyphs []string
		var actions []func()
		add := func(glyph, text string, enabled bool, act func()) {
			items = append(items, bw.PopupMenuItem[int]{Text: text, Disabled: !enabled})
			glyphs = append(glyphs, glyph)
			actions = append(actions, act)
		}
		if t.restore.applied {
			add("restore", r.restoreTip(t.restore), true, func() { r.actOnMarker(t.restore, false) })
		}
		synced := r.session.Synced()
		if t.canCut {
			text := locale.Say(i18n.Message{
				ID:          "cut-all-voices-including",
				Description: "Names is a list of presenters.",
				Other:       "Cut all voices, including speech from {{.Names}}",
			}, locale.With{"Names": t.risk})
			if t.risk == "" {
				text = locale.Say(i18n.Message{ID: "cut-words", Description: "A verb.", Other: "Cut \"{{.Words}}\""}, locale.With{"Words": r.wordsIn(t.audio.edit)})
			}
			add("cut", text, synced, func() { r.applyMarker(t.audio, t.cut) })
		}
		if t.canMute {
			add("mute", locale.Say(muteNameText, locale.With{"Name": r.presenters[t.audio.Speaker]}), synced, func() { r.applyMarker(t.audio, t.audio.edit) })
		}
		for _, m := range t.reviews {
			add("ignore", m.ignoreText(), synced, func() { r.ignoreMarker(m, true) })
		}
		for _, m := range t.ignored {
			add("show", m.showText(), synced, func() { r.ignoreMarker(m, false) })
		}
		if t.selected {
			var valid bool
			selected, valid = r.selectedPhrase()
			add("edit", locale.Say(correctTextText), valid, func() { m.pending = valid })
		}
		if t.kind == transcriptWord && !r.session.Solo() && !r.syncLocked() {
			add("sync", locale.Say(i18n.Message{
				ID:          "set-sync-for",
				Description: "Name is a presenter.",
				Other:       "Set sync for {{.Name}}",
			}, locale.With{"Name": r.presenters[t.track]}), true, func() { r.setCueAtWord(t.track, t.start) })
		}
		m.rows.show(&m.popup, size, glyphs, items...)
		m.popup.OnItemSelected(func(_ *guigui.Context, i int) { actions[i]() })
	case turnTimecode:
		unsynced := !r.session.Synced()
		m.rows.show(&m.popup, size, []string{"start", "segment", "advert", "end"},
			bw.PopupMenuItem[int]{Text: locale.Say(i18n.Message{
				ID:          "set-start",
				Description: "Start is the start of the episode.",
				Other:       "Set Start",
			}), Disabled: unsynced},
			bw.PopupMenuItem[int]{Text: locale.Say(i18n.Message{ID: "new-segment", Other: "New segment"}), Disabled: unsynced},
			bw.PopupMenuItem[int]{Text: locale.Say(i18n.Message{
				ID:          "ad-break",
				Description: "A place for a recorded insert, such as an advert or how to contact the show.",
				Other:       "Call to action",
			}), Disabled: unsynced},
			bw.PopupMenuItem[int]{Text: locale.Say(i18n.Message{
				ID:          "set-end",
				Description: "End is the end of the episode.",
				Other:       "Set End",
			}), Disabled: unsynced},
		)
		m.popup.OnItemSelected(func(_ *guigui.Context, i int) {
			switch i {
			case 0:
				r.placeBoundary(true, false, t.start)
			case 1, 2:
				r.musicPanel.addMarker(r, review.Break{
					Anchor: t.start - r.session.OriginFrame, Advert: i == 2, Track: t.track + 1, Word: t.word,
				})
			case 3:
				r.placeBoundary(false, false, t.end)
			}
		})
	case syncHandle:
		if r.syncLocked() {
			m.rows.show(&m.popup, size, []string{"sync"}, bw.PopupMenuItem[int]{Text: locale.Say(i18n.Message{ID: "unlock-sync", Other: "Unlock sync"})})
			m.popup.OnItemSelected(func(_ *guigui.Context, _ int) { r.lockSync(false) })
			break
		}
		items := []bw.PopupMenuItem[int]{{Text: locale.Say(i18n.Message{
			ID:          "clear-sync-for",
			Description: "Name is a presenter.",
			Other:       "Clear sync for {{.Name}}",
		}, locale.With{"Name": r.presenters[t.track]})}}
		glyphs := []string{"remove"}
		if r.syncLockable() {
			items = slices.Insert(items, 0, bw.PopupMenuItem[int]{Text: locale.Say(i18n.Message{ID: "lock-sync", Other: "Lock sync"})})
			glyphs = []string{"sync", "remove"}
		}
		m.rows.show(&m.popup, size, glyphs, items...)
		m.popup.OnItemSelected(func(_ *guigui.Context, i int) {
			if i < len(items)-1 {
				r.lockSync(true)
			} else {
				r.setCueAt(t.track, true, r.player.Position())
			}
		})
	case startLabel, endLabel:
		action := locale.Say(i18n.Message{
			ID:          "clear-start",
			Description: "Remove the marker at the start of the episode.",
			Other:       "Clear Start",
		})
		if t.kind == endLabel {
			action = locale.Say(i18n.Message{
				ID:          "clear-end",
				Description: "Remove the marker at the end of the episode.",
				Other:       "Clear End",
			})
		}
		m.rows.show(&m.popup, size, []string{"remove"}, bw.PopupMenuItem[int]{Text: action})
		m.popup.OnItemSelected(func(_ *guigui.Context, _ int) {
			r.placeBoundary(t.kind == startLabel, true, 0)
		})
	}
	m.popup.OnClose(func(c *guigui.Context, _ bw.PopupCloseReason) {
		if m.pending {
			m.pending = false
			m.correct.open(&r.editor, selected)
			return
		}
		c.SetFocused(&r.page.speech, true)
	})
}

func (m *pointMenu) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	if m.popup.IsOpen() {
		a.AddWidget(&m.popup)
		c.SetFocused(m, true)
	}
	if m.correct.popup.IsOpen() {
		a.AddWidget(&m.correct.popup)
		m.correct.popup.SetContent(&m.correct)
		m.correct.popup.SetBackgroundDark(true)
		m.correct.popup.OnClose(func(c *guigui.Context, _ bw.PopupCloseReason) {
			c.SetFocused(&m.studio.page.speech, true)
		})
	}
	return nil
}

func (m *pointMenu) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	if m.popup.IsOpen() {
		size := m.popup.Measure(c, guigui.Constraints{})
		l.LayoutWidget(&m.popup, image.Rectangle{Min: m.at, Max: m.at.Add(size)})
	}
	if m.correct.popup.IsOpen() {
		u := bw.UnitSize(c)
		size := image.Pt(min(23*u, b.Bounds().Dx()-2*u), 12*u)
		at := b.Bounds().Min.Add(b.Bounds().Size().Sub(size).Div(2))
		l.LayoutWidget(&m.correct.popup, image.Rectangle{Min: at, Max: at.Add(size)})
	}
}

func (m *pointMenu) HandleButtonInput(_ *guigui.Context, _ *guigui.WidgetBounds) guigui.HandleInputResult {
	if m.blocked() {
		return guigui.AbortHandlingInputByWidget(m)
	}
	return guigui.HandleInputResult{}
}

func (m *pointMenu) HandlePointingInput(c *guigui.Context, b *guigui.WidgetBounds) guigui.HandleInputResult {
	if m.blocked() {
		return guigui.AbortHandlingInputByWidget(m)
	}
	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) || !b.IsHitAtCursor() ||
		ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		return guigui.HandleInputResult{}
	}
	m.at = image.Pt(ebiten.CursorPosition())
	m.target = m.studio.pointAt(c, m.at)
	if m.target.kind == noPoint {
		return guigui.AbortHandlingInputByWidget(m)
	}
	m.popup.SetOpen(true)
	return guigui.HandleInputByWidget(m)
}

// CursorShape shows a hand over marked words and labels, because they have a
// menu. Plain words have one too, but keep the text cursor there. It shows that
// the producer can select them.
func (m *pointMenu) CursorShape(c *guigui.Context, b *guigui.WidgetBounds) (ebiten.CursorShapeType, bool) {
	if m.blocked() || !b.IsHitAtCursor() || ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		return ebiten.CursorShapeDefault, false
	}
	switch t := m.studio.pointAt(c, image.Pt(ebiten.CursorPosition())); t.kind {
	case transcriptWord:
		return ebiten.CursorShapePointer, t.selected || t.corrected || t.restore.applied || len(t.reviews) > 0
	case startLabel, endLabel:
		return ebiten.CursorShapePointer, true
	}
	return ebiten.CursorShapeDefault, false
}

// Without a selection under the pointer, Cut and Mute change one word. Select
// it in a copy, so that the menu leaves the selection and caret alone.
func (e *editor) offerEdits(t *pointTarget, word span) {
	if !t.selected {
		one := *e
		one.from, one.to, one.window = word.start, word.end, span{}
		e = &one
	}
	a, row, canCut, canMute := e.selectedAudio()
	if !t.selected && t.restore.applied {
		canCut, canMute = canCut && t.restore.Speaker >= 0, false
	}
	t.audio, t.canCut, t.canMute = marker{edit: a, row: row}, canCut, canMute
	if canCut {
		t.cut, t.risk = e.selectionCut(a), e.atRisk(a)
	}
}

// The suggestions that style this word, in either attempt of a restart.
func (e *editor) markersOn(markers []marker, speaker int, w word) []marker {
	var found []marker
	on := func(a edit) bool { return a.Start < w.End && a.End > w.Start }
	for _, m := range markers {
		if m.applied || m.kind == review.SyncMarker || m.kind == review.PauseMarker ||
			m.Speaker >= 0 && m.Speaker != speaker && m.kind != review.OverlapMarker {
			continue
		}
		if repeat, ok := e.repeatMarker(m); on(m.edit) || ok && on(repeat.edit) {
			found = append(found, m)
		}
	}
	return found
}

// A pause or a sound has no words, and after Play the pointer is on a marker's buttons.
func (r *studio) markerPoint(i int, row *row) pointTarget {
	t := pointTarget{kind: markerButtons}
	if len(row.indices) > 0 {
		if m := r.markers[r.page.inline[row.indices[row.current]].index]; !m.applied && m.kind != review.SyncMarker {
			t.reviews = []marker{m}
		}
	}
	for _, m := range r.ignored {
		if (m.kind == review.PauseMarker || m.kind == review.SoundMarker) && m.row == i {
			t.ignored = append(t.ignored, m)
		}
	}
	if len(t.reviews)+len(t.ignored) == 0 {
		return pointTarget{}
	}
	return t
}

// Resolve the target now, but leave the caret, selection and
// playhead alone. A command can target a different turn from the caret.
func (r *studio) pointAt(c *guigui.Context, cursor image.Point) pointTarget {
	if cursor.In(r.overview.rect) {
		_, track := r.overview.sample(cursor)
		if _, hit := r.overview.hitCue(cursor, track); hit {
			return pointTarget{kind: syncHandle, track: track}
		}
		return pointTarget{}
	}
	p := &r.page
	if !cursor.In(p.visible) {
		return pointTarget{}
	}
	for i, kind := range [...]pointKind{startLabel, endLabel} {
		if d := &p.points[i]; d.row >= 0 && cursor.In(d.label) {
			return pointTarget{kind: kind}
		}
	}
	for i := p.built.start; i < p.built.end; i++ {
		row := p.rows.At(i)
		turn := r.turns[i]
		if p.folded(i) || cursor.Y < row.stampBounds.Min.Y || cursor.Y >= row.stampBounds.Min.Y+row.bounds.Dy() {
			continue
		}
		if turn.Speaker < 0 || cursor.X >= p.textBounds.Max.X {
			return r.markerPoint(i, row)
		}
		if cursor.In(row.stampBounds) && (i != p.currentRow || p.transition == "") {
			for _, box := range row.stamp.AppendBoundsOfTextRange(nil, c, row.stampBounds, 0, len(row.stamp.Value())) {
				if cursor.In(box) {
					return pointTarget{kind: turnTimecode, track: turn.Speaker, start: turn.start(), end: turn.end(), word: turn.Words[0].Source}
				}
			}
		}
		if !cursor.In(p.textBounds) {
			continue
		}
		for j, s := range r.spans[i] {
			selected := r.from < r.to && s.end > r.from && s.start < r.to && r.window.start == r.window.end
			s = p.visibleSpan(s)
			for _, box := range p.speech.AppendBoundsOfTextRange(nil, c, p.textBounds, s.start, s.end) {
				if cursor.In(box) {
					w := r.displayedWord(i, j)
					t := pointTarget{kind: transcriptWord, track: turn.Speaker, start: w.Start, selected: selected}
					t.corrected = r.text[r.spans[i][j].start:r.spans[i][j].end] != w.Text
					t.restore, _ = r.editAt(i, j)
					r.offerEdits(&t, r.spans[i][j])
					t.reviews = r.markersOn(r.markers, turn.Speaker, w)
					t.ignored = r.markersOn(r.ignored, turn.Speaker, w)
					return t
				}
			}
		}
	}
	return pointTarget{}
}
