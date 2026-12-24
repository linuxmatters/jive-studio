package desktop

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/linuxmatters/jive-studio/internal/language"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

type row struct {
	guigui.DefaultWidget
	name, stamp, count bw.Text
	pause              bw.Text
	disclosure         foldButton
	caption            bw.Text
	foldTip            bw.TooltipArea
	pauseWidth         int
	cue, action        tool
	gapTip, nextTip    bw.TooltipArea
	overlap            bool
	hasAction          bool
	bounds             image.Rectangle
	stampBounds        image.Rectangle
	indices            []int
	current            int
}

type transcript struct {
	guigui.DefaultWidget
	*editor
	now, out        int
	transition      string
	selectBreak     func(int)
	points          [3]segmentDivider
	dividers        guigui.WidgetSlice[*segmentDivider]
	rows            guigui.WidgetSlice[*row]
	inline          []inlineMarker
	corrected       []correctedText
	originals       guigui.WidgetSlice[*bw.TooltipArea]
	speech          bw.Text
	focusSpeech     bool
	view            transcriptView
	textBounds      image.Rectangle
	visible         image.Rectangle
	inView, built   span // Rows near the viewport, and the rows added in Build.
	wrapWidth, unit int
	size            int // Index into textSizes.
	playLine        int
	manualScroll    bool
}

type correctedText struct {
	visible  span
	original string
}

type segmentDivider struct {
	bw.Text
	row    int
	word   span
	point  image.Point
	line   image.Rectangle
	label  image.Rectangle
	colour tone
}

// The lead-in can span a retained pause and inserted time. Neither
// belongs to the incoming word, even when the source clock is pinned there.
func (p *transcript) transitionName() string {
	for i := len(p.player.placements) - 1; i >= 0; i-- {
		clip := p.player.placements[i]
		if p.out < clip.Output || p.out >= clip.Output+len(p.player.music[i][0]) {
			continue
		}
		if p.out >= p.player.OutputTime(clip.Anchor) && !p.player.MusicOnly(p.out) {
			continue
		}
		switch clip.Break {
		case -1:
			return locale.Say(introText)
		case -2:
			return locale.Say(outroText)
		default:
			if p.session.Music.Breaks[clip.Break].Advert {
				return locale.Say(advertText)
			}
			return locale.Say(i18n.Message{
				ID:          "sting",
				Description: "A short piece of music between two segments.",
				Other:       "Sting",
			})
		}
	}
	return ""
}

// Leave just enough room for the marker buttons. Looser lines make one
// sentence look like several rows.
func (p *transcript) lineHeight(u int) int {
	return 11 * u / 8
}

func (p *transcript) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	a.AddWidget(&p.speech)
	t := &p.speech
	t.SetEditable(true)
	t.SetSelectable(true)
	t.SetMultiline(true)
	t.SetWrapMode(bw.WrapModeNormal)
	t.SetSelectionVisibleWhenUnfocused(true)
	t.SetCaretBlinking(false)
	u := bw.UnitSize(c)
	t.SetFontSize(float64(u) * textSizes[p.size])
	t.SetLineHeight(float64(p.lineHeight(u)))
	var style bw.TextStyle
	style.SetColor(theme.ink)
	speechFont.use(&style)
	t.SetBaseStyle(&style)
	p.projectText()
	if p.resetText || t.Value() != p.view.value {
		if t.Value() != p.view.value {
			// Realigning tracks can reorder turns and add or remove pauses.
			p.inView = span{}
			p.wrapWidth = 0
			t.ForceSetValue(p.view.value)
		}
		t.SetSelection(p.visibleByte(p.from), p.visibleByte(p.to))
		p.focusSpeech = true
		p.resetText = false
	}
	t.OnValueChanged(func(_ *guigui.Context, value string, _ bool) {
		a, b := t.Selection()
		p.correctVisible(value, a, b)
		p.wrapWidth = 0
	})
	// The application history includes both speech edits and typing.
	t.OnHandleButtonInput(func(*guigui.Context, *guigui.WidgetBounds) guigui.HandleInputResult {
		shift := ebiten.IsKeyPressed(ebiten.KeyShift)
		// The text widget reads its own keys by position on a United States
		// keyboard, so keep both the position and the letter away from it.
		held := ebiten.IsKeyPressed
		paste := (held(ebiten.KeyControl) || held(ebiten.KeyMeta)) && held(ebiten.KeyV) || shift && held(ebiten.KeyInsert)
		history := commandKey() && (held(ebiten.KeyZ) || held(ebiten.KeyY) || letterHeld(ebiten.KeyZ) || letterHeld(ebiten.KeyY))
		audioCut := commandKey() && !shift && !transportModifier() && (letterHeld(ebiten.KeyK) || letterHeld(ebiten.KeyL))
		markerJump := held(ebiten.KeyArrowUp) || held(ebiten.KeyArrowDown)
		jump := transportModifier() && (markerJump || held(ebiten.KeyArrowLeft) || held(ebiten.KeyArrowRight) || held(ebiten.KeyHome))
		audioDelete := held(ebiten.KeyDelete) && (p.from != p.to || p.window.start < p.window.end)
		if paste || history || audioCut || jump || audioDelete || held(ebiten.KeyEnter) || held(ebiten.KeyNumpadEnter) {
			return guigui.HandleInputByWidget(t)
		}
		return guigui.HandleInputResult{}
	})
	var styles bw.TextStyles
	selection, _, _, _ := p.selectedAudio()
	p.rows.SetLen(len(p.turns))
	p.built = p.inView
	p.transition = p.transitionName()
	p.inline = p.inlineMarkers(p.inline)
	p.corrected = p.corrected[:0]
	p.segmentLabels(a)
	p.boundaryLabels(a)
	for i := p.built.start; i < p.built.end; i++ {
		r := p.rows.At(i)
		if f := p.foldAt(i); f != nil {
			if f.rows.start == i {
				p.disclosure(a, r, f)
			}
			if f.closed {
				r.overlap = false
				if f.rows.start == i {
					// Keep Restore in reach while its words are hidden.
					p.rowMarkers(r, f.rows, true)
					if len(r.indices) > 0 {
						p.markerTools(c, a, r)
					}
				}
				continue
			}
		}
		turn := p.turns[i]
		if turn.Speaker >= 0 {
			a.AddWidget(&r.name)
			label(&r.name, p.presenters[turn.Speaker], theme.presenter(turn.Speaker).text, 1.1, true)
			inProjectForms(&r.name)
			r.name.SetEllipsisString("…")
		} else {
			p.pauseTool(a, r, turn)
		}
		a.AddWidget(&r.stamp)
		stamp := clock(turn.start())
		active := i == p.currentRow
		clr := theme.subtle
		if active {
			clr = stampTone(turn).text
			if p.transition != "" {
				stamp, clr = p.transition, theme.music.text
			}
		}
		label(&r.stamp, stamp, clr, 0.93, active)
		r.stamp.SetHorizontalAlign(bw.HorizontalAlignCenter)
		if active && p.transition != "" {
			r.stamp.SetHotspotRanges(nil)
		} else {
			r.stamp.SetHotspotRanges([]bw.TextRange{{EndInBytes: len(stamp)}})
			r.stamp.OnHotspotDown(func(*guigui.Context, bw.TextRange) { p.seekStamp(i) })
		}
		r.overlap = p.styleWords(&styles, i, selection)

		p.rowMarkers(r, span{i, i + 1}, false)
		if len(r.indices) > 0 {
			p.markerTools(c, a, r)
		} else if turn.Speaker >= 0 && p.rowStart(i) == p.rowEnd(i) {
			r.cue.add(c, a, "play", locale.Say(i18n.Message{ID: "play-audio", Other: "Play audio"}), locale.Say(i18n.Message{
				ID:    "play-this-turn-without-transcript-text",
				Other: "Play this turn without transcript text",
			}), true, func() {
				p.seekStamp(i)
				p.previewEnd = turn.end()
				p.player.PlayUntil(turn.end())
			})
		}
	}
	t.SetOverrideStyles(&styles, false)
	// Set the length once. Shrinking it would discard a tooltip in use.
	p.originals.SetLen(len(p.corrected))
	for i, tip := range p.originals.All() {
		a.AddWidget(tip)
		tip.SetText(locale.Say(i18n.Message{
			ID:          "originally",
			Description: "The words before the producer corrected them.",
			Other:       "Originally \"{{.Words}}\"",
		}, locale.With{"Words": p.corrected[i].original}))
	}
	return nil
}

func (p *transcript) segmentLabels(a *guigui.ChildAdder) {
	if p.session == nil || !p.session.Synced() {
		p.dividers.SetLen(0)
		return
	}
	m := p.session.Music
	p.dividers.SetLen(len(m.Breaks))
	for n, i := range m.BreakOrder() {
		d := p.dividers.At(n)
		d.row, d.word = -1, span{}
		b := m.Breaks[i]
		anchor := p.session.OriginFrame + b.Anchor
		row := p.rowAt(anchor)
		for row+1 < len(p.turns) && (p.turns[row].end() <= anchor || p.turns[row].Speaker < 0) {
			row++
		}
		// During overlap the last turn to start need not own the clicked word.
		matches := b.MatchesWord(p.session)
		if b.Track > 0 && matches {
			for j := row; j >= 0; j-- {
				t := p.turns[j]
				if t.Speaker == b.Track-1 && t.Words[0].Source <= b.Word {
					row = j
					break
				}
			}
		}
		if row < p.built.start || row >= p.built.end || p.folded(row) {
			continue
		}
		d.row = row
		for j, w := range p.turns[row].Words {
			if w.End > anchor && (b.Track == 0 || matches && w.Source == b.Word) {
				d.word = p.visibleSpan(p.spans[row][j])
				break
			}
		}
		if anchor >= p.turns[row].end() {
			d.row++
		}
		a.AddWidget(&d.Text)
		title := m.BreakLabel(i)
		d.colour = theme.music
		if !matches || p.musicIssue != "" && p.issueBreak == i {
			d.colour = theme.warning
		}
		label(&d.Text, title, d.colour.text, 0.86, true)
		d.SetHotspotRanges([]bw.TextRange{{EndInBytes: len(title)}})
		d.OnHotspotDown(func(*guigui.Context, bw.TextRange) { p.selectBreak(i) })
	}
}

// A replacement phrase shares one span across its original words. Leave
// unchanged words at each end plain, including around an inserted word.
func (p *transcript) correctionSpan(i, j int) span {
	row, words := p.spans[i], p.turns[i].Words
	s := row[j]
	last := j
	for last+1 < len(row) && row[last+1] == s {
		last++
	}
	code := p.session.Language()
	for j <= last {
		text, word := p.text[s.start:s.end], words[j].Text
		rest, ok := strings.CutPrefix(text, word)
		if ok && rest != "" {
			rest, ok = strings.CutPrefix(rest, language.Gap(code, word, rest))
		}
		if !ok || rest == "" {
			break
		}
		s.start = s.end - len(rest)
		j++
	}
	for j <= last {
		text, word := p.text[s.start:s.end], words[last].Text
		rest, ok := strings.CutSuffix(text, word)
		if ok && rest != "" {
			rest, ok = strings.CutSuffix(rest, language.Gap(code, rest, word))
		}
		if !ok || rest == "" {
			break
		}
		s.end = s.start + len(rest)
		last--
	}
	if j == last && p.text[s.start:s.end] == words[j].Text {
		return span{}
	}
	return s
}

// Give the whole original phrase, because an inserted word has none.
func (p *transcript) original(i, j int) string {
	row, words := p.spans[i], p.turns[i].Words
	text := []string{words[j].Text}
	for k := j + 1; k < len(row) && row[k] == row[j]; k++ {
		text = append(text, words[k].Text)
	}
	return language.Join(p.session.Language(), text)
}

func (p *transcript) styleWords(styles *bw.TextStyles, i int, selection edit) bool {
	turn := p.turns[i]
	overlap := false
	cue, start, end := -1, 0, p.length
	if turn.Speaker >= 0 {
		cue = p.cueSample(turn.Speaker)
		start, end = p.programme()
	}
	// The end of the previous word, if it was cut or muted.
	cutEnd, muteEnd := len(p.text), len(p.text)
	for j, w := range turn.Words {
		s := p.spans[i][j]
		if s.start == s.end {
			continue
		}
		outside := s.end <= p.from || s.start >= p.to
		if (j == 0 || p.spans[i][j-1] != s) && p.text[s.start:s.end] != w.Text {
			if changed := p.correctionSpan(i, j); changed.start < changed.end {
				mark := p.visibleSpan(changed)
				styles.SetBackgroundColorInRange(mark.start, mark.end, theme.accent.wash)
				p.corrected = append(p.corrected, correctedText{mark, p.original(i, j)})
			}
		}
		s = p.visibleSpan(s)

		atRisk := false
		// Mark only saved candidates. Word times alone are not
		// evidence of an overlap on a real recording.
		if w.End <= start || w.Start >= end {
			styles.SetColorInRange(s.start, s.end, theme.subtle)
		}
		overlapWord := false
		for _, m := range p.inline {
			if m.End <= w.Start || m.Start >= w.End || m.kind == review.PauseMarker || m.kind == review.SoundMarker || m.applied {
				continue
			}
			if m.Speaker >= 0 && m.Speaker != turn.Speaker && m.kind != review.OverlapMarker {
				if p.activeMarker(m) && p.session.Synced() {
					atRisk = p.audible(i, max(m.Start, w.Start), min(m.End, w.End))
				}
				continue
			}
			overlapWord = overlapWord || m.kind == review.OverlapMarker
			overlap = overlap || overlapWord
			styles.SetUnderlineInRange(s.start, s.end, true)
			mark := theme.warning
			if !overlapWord {
				mark = theme.candidate
			}
			styles.SetColorInRange(s.start, s.end, mark.text)
			if p.activeMarker(m) {
				styles.SetBackgroundColorInRange(s.start, s.end, mark.wash)
				styles.SetColorInRange(s.start, s.end, theme.ink)
			}
		}
		if w.Start <= cue && cue < w.End {
			styles.SetUnderlineInRange(s.start, s.end, true)
			styles.SetColorInRange(s.start, s.end, theme.sync.text)
		}
		hit := p.audible(i, max(selection.Start, w.Start), min(selection.End, w.End))
		switch {
		case !p.audible(i, w.Start, w.End):
			cut := p.duration(edit{w.Start, w.End, turn.Speaker}) == 0
			styles.SetStrikethroughInRange(s.start, s.end, cut)
			styles.SetItalicInRange(s.start, s.end, !cut)
			// Join neighbouring words, so that a phrase reads as one edit.
			if cut {
				styles.SetColorInRange(s.start, s.end, theme.struck)
				styles.SetBackgroundColorInRange(min(s.start, cutEnd), s.end, theme.end.wash)
				cutEnd, muteEnd = s.end, len(p.text)
			} else {
				styles.SetColorInRange(s.start, s.end, theme.ink)
				styles.SetBackgroundColorInRange(min(s.start, muteEnd), s.end, theme.warning.wash)
				cutEnd, muteEnd = len(p.text), s.end
			}
			continue
		case hit && p.window.end > p.window.start:
			styles.SetBackgroundColorInRange(s.start, s.end, theme.sync.wash)
			styles.SetColorInRange(s.start, s.end, theme.ink)
		case atRisk || hit && outside:
			styles.SetBackgroundColorInRange(s.start, s.end, theme.end.wash)
			styles.SetColorInRange(s.start, s.end, theme.ink)
		case p.transition == "" && p.now >= w.Start && p.now < w.End && p.player.Playing() && p.audible(i, p.now, p.now+1) && (outside || p.from == p.to):
			styles.SetBackgroundColorInRange(s.start, s.end, theme.presenter(turn.Speaker).text)
			styles.SetColorInRange(s.start, s.end, theme.paper)
		}
		cutEnd, muteEnd = len(p.text), len(p.text)
	}
	return overlap
}

func stampTone(t turn) tone {
	if t.Speaker < 0 {
		return tone{fill: theme.ink, text: theme.ink}
	}
	return theme.presenter(t.Speaker)
}

func (p *transcript) pauseTool(a *guigui.ChildAdder, r *row, t turn) {
	if t.Speaker != pauseRow {
		p.soundTool(a, r, t)
		return
	}
	duration := p.duration(edit{t.start(), t.end(), -1})
	selected := p.window.start < p.window.end && p.window.start < t.end() && p.window.end > t.start()
	selectPause := func() { p.selectTime(t.start(), t.end(), -1) }
	tip := locale.Say(i18n.Message{
		ID:    "select-this-pause-on-all-tracks",
		Other: "Select this pause on all tracks",
	})
	text := locale.Say(i18n.Message{
		ID:          "pause-seconds",
		Description: "A noun: the silence between words.",
		Other:       "Pause   {{.Seconds}} s",
	}, locale.With{"Seconds": locale.Decimal(float64(duration)/playbackRate, 2)})
	clr := theme.subtle
	if selected {
		clr = theme.sync.text
	}
	if duration < t.end()-t.start() {
		text = locale.Say(i18n.Message{
			ID:          "pause-shortened",
			Description: "A noun: the silence between words, before and after the edit.",
			Other:       "Pause   {{.Before}} s → {{.After}} s",
		}, locale.With{"Before": locale.Decimal(float64(t.end()-t.start())/playbackRate, 2), "After": locale.Decimal(float64(duration)/playbackRate, 2)})
	}
	r.gapLine(a, text, tip, clr, selected, selectPause)
}

// A sound can be a laugh, a cough or missed speech, so only name the presenter.
func (p *transcript) soundTool(a *guigui.ChildAdder, r *row, t turn) {
	track := soundRow(t.Speaker) // The same sum gives the track back.
	name := p.presenters[track]
	clr := theme.presenter(track).text
	selected := p.selectedTrack == track && p.window.start < t.end() && p.window.end > t.start()
	if selected {
		clr = theme.sync.text
	}
	r.gapLine(a, locale.Say(i18n.Message{
		ID:          "sound-seconds",
		Description: "Name is a presenter. The sound has no words, for example a laugh or a cough.",
		Other:       "{{.Name}}   Sound   {{.Seconds}} s",
	}, locale.With{"Name": name, "Seconds": locale.Decimal(float64(t.end()-t.start())/playbackRate, 2)}),
		locale.Say(i18n.Message{
			ID:          "select-this-sound",
			Description: "Name is a presenter. The sound has no words, for example a laugh or a cough.",
			Other:       "Sound without words. Select it on {{.Name}}'s microphone",
		}, locale.With{"Name": name}), clr, selected,
		func() { p.selectTime(t.start(), t.end(), track) })
}

func (r *row) gapLine(a *guigui.ChildAdder, text, tip string, clr color.Color, selected bool, choose func()) {
	a.AddWidget(&r.pause)
	a.AddWidget(&r.gapTip)
	r.gapTip.SetText(tip)
	label(&r.pause, text, clr, 1, selected)
	r.pause.SetHotspotRanges([]bw.TextRange{{EndInBytes: len(text)}})
	r.pause.OnHotspotDown(func(*guigui.Context, bw.TextRange) { choose() })
}

func (p *transcript) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	k.WriteInt(p.generation)
	k.WriteInt(p.size)
	for i := range p.points {
		k.WriteInt(p.points[i].row)
	}
	k.WriteString(p.view.value)
	k.WriteInt(p.currentRow)
	k.WriteString(p.transition)
	k.WriteInt(p.reviewIndex)
	k.WriteInt(p.secondAttempt.start)
	k.WriteInt(p.inView.start)
	k.WriteInt(p.inView.end)
	k.WriteInt(p.from)
	k.WriteInt(p.to)
}

func (p *transcript) Draw(c *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	u := bw.UnitSize(c)
	x := p.textBounds.Min.X - u/2
	if p.session.Synced() {
		p.drawBreaks(dst, u)
	}
	// Keep the insertion point visible at the left edge and after a
	// preview, even when Guigui does not draw its own caret.
	if p.from == p.to && p.transition == "" && !p.folded(p.currentRow) {
		top, bottom, ok := p.speech.CaretPositionAtTextIndexInBytes(c, p.visibleByte(p.from))
		if ok {
			width := max(2, u/11)
			vector.FillRect(dst, float32(top.X-width), float32(top.Y), float32(width), float32(bottom.Y-top.Y), theme.ink, false)
		}
	}
	for i := p.built.start; i < p.built.end; i++ {
		r := p.rows.At(i)
		box := r.bounds.Add(b.Bounds().Min)
		if f := p.foldAt(i); f != nil {
			if i == f.rows.start {
				f.drawTriangle(dst, box.Min.X-u/2, box.Min.Y+p.lineHeight(u)/2, u)
			}
			if f.closed {
				continue
			}
		}
		if i == p.currentRow {
			clr := stampTone(p.turns[i]).fill
			if p.transition != "" {
				clr = theme.music.fill
			}
			left, top := p.textBounds.Min.X-11*u/2, box.Min.Y+(p.lineHeight(u)-u)/2
			vector.FillRect(dst, float32(left), float32(top), float32(5*u/2), float32(u), color.NRGBA{clr.R, clr.G, clr.B, 40}, false)
			vector.FillRect(dst, float32(left), float32(top), float32(max(2, u/10)), float32(u), clr, false)
		}
		if p.turns[i].Speaker < 0 {
			left := p.textBounds.Min.X + r.pauseWidth + u/2
			vector.FillRect(dst, float32(left), float32(box.Min.Y+p.lineHeight(u)/2), float32(max(0, p.textBounds.Max.X-left)), 1, theme.line, false)
		}
		if !r.overlap {
			continue
		}
		top, bottom := box.Min.Y, box.Max.Y
		if i == 0 || !p.rows.At(i-1).overlap {
			top += u / 2
			vector.FillRect(dst, float32(x), float32(top), float32(u/4), 2, theme.warning.fill, false)
		}
		if i+1 == len(p.turns) || !p.rows.At(i+1).overlap {
			bottom -= u / 2
			vector.FillRect(dst, float32(x), float32(bottom-2), float32(u/4), 2, theme.warning.fill, false)
		}
		vector.FillRect(dst, float32(x), float32(top), 2, float32(bottom-top), theme.warning.fill, false)
	}
}

// Boundaries are labels, not transcript text. Their positions follow the
// same wrapped rows as the timecodes, even when a cue is in silence.
func (p *transcript) boundaryLabels(a *guigui.ChildAdder) {
	for i := range p.points {
		p.points[i].row = -1
	}
	if p.session == nil || !p.session.Synced() {
		return
	}
	// Turns are ordered by start, not end. Bracket every turn that
	// contributes, including partial turns and simultaneous speakers.
	start, end := p.programme()
	first := 0
	for first < len(p.turns) && p.turns[first].end() <= start {
		first++
	}
	after := first
	for after < len(p.turns) && p.turns[after].start() < end {
		after++
	}
	// Use the original shared marker, even if a cut hides its preview.
	sync := -1
	for _, m := range p.suggestions {
		if m.kind == review.SyncMarker {
			sync = m.row
			if p.turns[sync].end() <= p.cueSample(0) {
				sync++ // A clap in the gap after this turn.
			}
			break
		}
	}

	add := func(index, edge int, name string, tint tone) {
		if edge < p.built.start || edge > p.built.end {
			return
		}
		d := &p.points[index]
		d.row, d.colour = edge, tint
		a.AddWidget(&d.Text)
		label(&d.Text, name, tint.text, 0.86, false)
	}
	if p.session.StartFrame != nil {
		add(0, first, locale.Say(segment1Text), theme.start)
	}
	if p.session.EndFrame != nil {
		add(1, after, locale.Say(endText), theme.end)
	}
	if sync >= 0 && !p.folded(sync) {
		add(2, sync, locale.Say(syncText), theme.sync)
	}
}

func (p *transcript) drawBreaks(dst *ebiten.Image, u int) {
	fill := func(x, y, w, h int, clr color.Color) {
		vector.FillRect(dst, float32(x), float32(y), float32(w), float32(h), clr, false)
	}
	tab, stroke := u/3, max(2, u/9)
	draw := func(d *segmentDivider) {
		if d.row < 0 {
			return
		}
		clr := d.colour.fill
		fill(d.line.Min.X, d.line.Min.Y, d.line.Dx(), 1, color.NRGBA{clr.R, clr.G, clr.B, 96})
		if d.point != (image.Point{}) {
			fill(d.point.X, d.point.Y, stroke, tab, clr)
		}
	}
	for i := range p.points {
		draw(&p.points[i])
	}
	for _, d := range p.dividers.All() {
		draw(d)
	}
}

func (p *transcript) rowEnd(i int) int {
	if i+1 < len(p.turns) {
		return p.rowStart(i+1) - 1
	}
	return len(p.text)
}

// Point the buttons at the marker in use, or at the word under the caret.
// During playback the caret moves by itself, so leave the buttons alone.
func (p *transcript) rowMarkers(r *row, rows span, appliedOnly bool) {
	clicked := -1
	active := false
	r.indices = r.indices[:0]
	for j, m := range p.inline {
		if m.row < rows.start || m.row >= rows.end || appliedOnly && !m.applied {
			continue
		}
		if p.activeMarker(m) {
			r.current, active = len(r.indices), true
		}
		if clicked < 0 && !p.player.Playing() && p.atCaret(m) {
			clicked = len(r.indices)
		}
		r.indices = append(r.indices, j)
	}
	if !active && clicked >= 0 {
		r.current = clicked
	}
}

func (p *transcript) atCaret(m inlineMarker) bool {
	t := p.turns[m.row]
	if t.Speaker < 0 || m.Speaker >= 0 && m.Speaker != t.Speaker {
		return false
	}
	for j, w := range t.Words {
		if s := p.spans[m.row][j]; s.start <= p.from && p.from <= s.end && m.covers(w) {
			return true
		}
	}
	return false
}

func (p *transcript) markerTools(c *guigui.Context, a *guigui.ChildAdder, r *row) {
	r.current = min(r.current, len(r.indices)-1)
	m := p.inline[r.indices[r.current]]
	title, tint := m.name(), theme.candidate.fill
	act, risk, _ := p.markerAction(m.marker)
	switch m.kind {
	case review.OverlapMarker, muteMarker:
		tint = theme.warning.fill
	case cutMarker:
		tint = theme.end.fill
	case review.SyncMarker:
		tint = theme.sync.fill
	}
	glyph, tip := p.previewIcon(m.index, m.second)
	if p.activeMarker(m) {
		if m.second {
			tip = withKeys(tip, locale.Say(keyShiftText)+"+"+locale.Say(keyEnterText))
		} else {
			tip = withKeys(tip, locale.Say(keyEnterText))
		}
	}
	// The action names most markers, so an icon is enough beside it.
	if act != noAction {
		if !m.applied && m.kind != review.PauseMarker {
			tip = locale.Sentences([]string{title, tip})
		}
		title = ""
	}
	r.cue.add(c, a, glyph, title, tip, true, func() {
		p.preview(m.index, m.second)
		p.reveal = false // Only a keyboard jump should centre the other attempt.
	})
	r.cue.tint(c, tint)
	if n := len(r.indices); n > 1 {
		count := fmt.Sprintf("%d/%d", r.current+1, n)
		a.AddWidget(&r.count)
		a.AddWidget(&r.nextTip)
		r.nextTip.SetText(locale.Say(i18n.Message{ID: "next-marker-in-this-turn", Other: "Next marker in this turn"}))
		label(&r.count, count, theme.subtle, 0.93, false)
		r.count.SetHorizontalAlign(bw.HorizontalAlignCenter)
		r.count.SetHotspotRanges([]bw.TextRange{{EndInBytes: len(count)}})
		r.count.OnHotspotDown(func(*guigui.Context, bw.TextRange) {
			p.seekInline(p.inline[r.indices[(r.current+1)%n]])
		})
	}
	r.hasAction = act != noAction
	if !r.hasAction {
		return
	}
	action, description, warning := m.cutTexts(risk)
	glyph = "cut"
	var colour color.Color
	confirm := risk != "" && p.activeMarker(m)
	switch {
	case m.applied:
		glyph, action, description = "restore", locale.Say(i18n.Message{
			ID:          "restore",
			Description: "A button that takes back one edit.",
			Other:       "Restore",
		}), p.restoreTip(m.marker)
	case act == muteAction:
		name := p.presenters[m.Speaker]
		glyph, action, description = "mute", locale.Say(muteNameText, locale.With{"Name": name}), locale.Say(muteNameTipText, locale.With{"Name": name})
		if len([]rune(action)) > 12 {
			action = locale.Say(i18n.Message{ID: "mute-voice", Other: "Mute voice"})
		}
	case risk != "":
		description = warning
		colour = theme.warning.fill
		if confirm {
			glyph, action = "", locale.Say(cutAllVoicesText)
		}
	case act == shortenAction:
		description = locale.Say(i18n.Message{
			ID:    "remove-the-middle-of-the-pause",
			Other: "Remove the middle of the pause",
		})
		if _, faint, _ := p.pauseCut(m.marker); faint {
			description = locale.Say(i18n.Message{
				ID:    "remove-the-middle-of-the-pause-listen-first",
				Other: "Remove the middle of the pause. Listen first: it contains faint sound",
			})
		}
	}
	r.action.add(c, a, glyph, action, description, true, func() {
		if risk != "" && !confirm {
			p.requestCut(m)
		}
		p.actOnMarker(m.marker, confirm)
	})
	r.action.tint(c, colour)
	if least := markerToolWidth(bw.UnitSize(c)); wide(c, least, &r.action.button) > least {
		r.action.button.SetIcon(nil) // A long label needs the room.
	}
}

// markerToolWidth is the width of the button beside a suggestion.
func markerToolWidth(u int) int { return 9 * u / 2 }

func (p *transcript) textRect(c *guigui.Context, width int) image.Rectangle {
	u := bw.UnitSize(c)
	x := max(u, (width-41*u)/2)
	left := x + 11*u/2
	right := width - x - 8*u
	h := p.speech.Measure(c, guigui.FixedWidthConstraints(right-left)).Y
	return image.Rect(left, u/3, right, u/3+h)
}

func (p *transcript) Measure(c *guigui.Context, constraints guigui.Constraints) image.Point {
	width, _ := constraints.FixedWidth()
	return image.Pt(width, p.textRect(c, width).Max.Y+bw.UnitSize(c)/3+p.view.padding)
}

func (p *transcript) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	width := b.Bounds().Dx()
	x := max(u, (width-41*u)/2)
	right := width - x
	tr := p.textRect(c, width)
	origin := b.Bounds().Min
	p.textBounds = tr.Add(origin)
	p.visible = b.VisibleBounds()
	l.LayoutWidget(&p.speech, p.textBounds)

	// Corrections reset wrapWidth. Otherwise reuse the layout of a long recording.
	// Keep all row positions for navigation but build only nearby controls.
	measure := p.wrapWidth != tr.Dx() || p.unit != u
	p.wrapWidth, p.unit = tr.Dx(), u
	first, last := len(p.turns), 0
	y := tr.Min.Y
	for i, r := range p.rows.All() {
		h := r.bounds.Dy()
		if f := p.foldAt(i); f != nil && f.closed {
			h = 0
			if i == f.rows.start {
				h = p.lineHeight(u)
			}
		} else if measure {
			boxes := p.speech.AppendBoundsOfTextRange(nil, c, p.textBounds, p.visibleByte(p.rowStart(i)), p.visibleByte(p.rowEnd(i)))
			h = max(1, len(boxes)) * p.lineHeight(u)
		}
		r.bounds = image.Rect(x, y, right, y+h)
		y += h
		if r.bounds.Add(origin).Overlaps(p.visible) {
			first, last = min(first, i), i+1
		}
	}
	p.inView = span{max(0, first-1), min(len(p.turns), last+1)}
	// Labels on one line share a rule. An advert and its segment remain
	// separate targets even when both start at the same word.
	lines := make(map[int]*segmentDivider)
	placeDivider := func(d *segmentDivider) {
		if d.row < 0 {
			return
		}
		y := p.textBounds.Min.Y
		if d.row > 0 {
			y = origin.Y + p.rows.At(d.row-1).bounds.Max.Y
		}
		d.point = image.Point{}
		if d.word.start != d.word.end {
			boxes := p.speech.AppendBoundsOfTextRange(nil, c, p.textBounds, d.word.start, d.word.end)
			if len(boxes) > 0 {
				y += (boxes[0].Min.Y - y) / p.lineHeight(u) * p.lineHeight(u)
				d.point = image.Pt(boxes[0].Min.X, y)
			}
		}
		start := origin.X + x
		if prev := lines[y]; prev != nil {
			start = prev.line.Min.X
			prev.line = image.Rectangle{}
		}
		end := start + d.Text.Measure(c, guigui.Constraints{}).X + u/2
		d.label = image.Rect(start, y-u/3, end, y+u/3)
		l.LayoutWidget(&d.Text, d.label)
		d.line = image.Rect(end, y, origin.X+right, y+1)
		lines[y] = d
	}
	for i := range p.points {
		placeDivider(&p.points[i])
	}
	for _, d := range p.dividers.All() {
		placeDivider(d)
	}
	for i, m := range p.corrected {
		// A phrase can wrap, so limit the tooltip to its own words.
		boxes := p.speech.AppendBoundsOfTextRange(nil, c, p.textBounds, m.visible.start, m.visible.end)
		var all image.Rectangle
		for _, box := range boxes {
			all = all.Union(box)
		}
		p.originals.At(i).SetHitAreas(boxes)
		l.LayoutWidget(p.originals.At(i), all)
	}
	placeTools := func(r *row) {
		mid := r.bounds.Min.Y + p.lineHeight(u)/2
		box := func(x, w int) image.Rectangle {
			return image.Rect(x, mid-3*u/5, x+w, mid+3*u/5).Add(origin)
		}
		// Keep Play in one column and the counter still between markers.
		x := right - 6*u
		if r.hasAction {
			r.action.place(l, box(x, markerToolWidth(u)))
			r.cue.place(l, box(right-5*u/4, 5*u/4))
		} else {
			r.cue.place(l, box(right-9*u/2, 9*u/2))
		}
		if len(r.indices) > 1 {
			bounds := box(x-3*u/2, 5*u/4)
			l.LayoutWidget(&r.count, bounds)
			l.LayoutWidget(&r.nextTip, bounds)
		}
	}
	for i := p.built.start; i < p.built.end; i++ {
		r := p.rows.At(i)
		y := r.bounds.Min.Y
		place := func(x, w int) image.Rectangle {
			return image.Rect(x, y, x+w, y+p.lineHeight(u)).Add(origin)
		}
		if f := p.foldAt(i); f != nil {
			if f.rows.start == i {
				target := place(x-u, u)
				if f.closed {
					w := r.caption.Measure(c, guigui.Constraints{}).X
					l.LayoutWidget(&r.caption, place(x, w))
					target.Max.X += w
				}
				l.LayoutWidget(&r.disclosure, target)
				l.LayoutWidget(&r.foldTip, target)
				if f.closed && len(r.indices) > 0 {
					placeTools(r)
				}
			}
			if f.closed {
				continue
			}
		}
		r.stampBounds = place(x, 5*u/2)
		l.LayoutWidget(&r.stamp, r.stampBounds)
		gap := p.turns[i].Speaker < 0
		if !gap {
			l.LayoutWidget(&r.name, place(x+3*u, 2*u))
		}
		box := func(x, w int) image.Rectangle {
			mid := y + p.lineHeight(u)/2
			return image.Rect(x, mid-3*u/5, x+w, mid+3*u/5).Add(origin)
		}
		if gap {
			r.pauseWidth = r.pause.Measure(c, guigui.Constraints{}).X
			bounds := box(tr.Min.X, r.pauseWidth)
			l.LayoutWidget(&r.pause, bounds)
			l.LayoutWidget(&r.gapTip, bounds)
		}
		switch {
		case len(r.indices) > 0:
			placeTools(r)
		case !gap && p.rowStart(i) == p.rowEnd(i):
			r.cue.place(l, box(right-4*u, 4*u))
		}
	}
}

func (p *transcript) pageBy(c *guigui.Context, panel *bw.Panel, direction int) {
	top, bottom, ok := p.speech.CaretPositionAtTextIndexInBytes(c, p.visibleByte(p.from))
	if !ok {
		return
	}
	line := p.lineHeight(p.unit)
	y := max(p.visible.Min.Y, min(top.Y, p.visible.Max.Y-(bottom.Y-top.Y)))
	target := y + direction*max(1, p.visible.Dy()/line)*line

	// A closed fold occupies a line but cannot be a destination. Skip
	// gaps and folds in the requested direction, stopping at either end.
	row := -1
	origin := p.textBounds.Min.Y - p.unit/3
	for i, r := range p.rows.All() {
		if p.folded(i) || p.turns[i].Speaker < 0 || p.rowStart(i) == p.rowEnd(i) {
			continue
		}
		if direction < 0 && row >= 0 && r.bounds.Min.Y+origin > target {
			break
		}
		row = i
		if direction > 0 && r.bounds.Max.Y+origin > target {
			break
		}
	}
	if row < 0 {
		return
	}
	// Use the measured word positions to retain the column on wrapped lines.
	best, index, dest := -1, -1, 0
	for j, s := range p.spans[row] {
		if s.start == s.end || j > 0 && s == p.spans[row][j-1] {
			continue
		}
		pos, _, ok := p.speech.CaretPositionAtTextIndexInBytes(c, p.visibleByte(s.start))
		if !ok {
			continue
		}
		distance := max(pos.X-top.X, top.X-pos.X)
		if pos.Y > target+line/2 && index >= 0 {
			break
		}
		if index < 0 || pos.Y != dest || pos.Y < target-line/2 || distance < best {
			best, index, dest = distance, j, pos.Y
		}
	}
	if index >= 0 {
		w := p.displayedWord(row, index)
		p.seek(w.Start, row, p.spans[row][index].start)
		p.wordEnd = w.End
		panel.ForceSetScrollOffsetByDelta(0, float64(y-dest))
	}
}

func (p *transcript) revealCaret(c *guigui.Context, panel *bw.Panel) {
	top, bottom, ok := p.speech.CaretPositionAtTextIndexInBytes(c, p.visibleByte(p.to))
	if !ok {
		return
	}
	y := top.Y - p.textBounds.Min.Y + bw.UnitSize(c)/3
	panel.EnsureRectangleVisible(image.Rect(0, y, 1, y+bottom.Y-top.Y))
}

func (p *transcript) followLine(c *guigui.Context, panel *bw.Panel, starting bool) {
	if starting {
		p.manualScroll = false
	}
	cursor := image.Pt(ebiten.CursorPosition())
	down := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	_, wheel := ebiten.Wheel()
	if cursor.In(p.visible) && (wheel != 0 || down && cursor.X >= p.visible.Max.X-p.unit/2) {
		p.manualScroll = true
		return
	}
	if down || p.transition != "" || p.folded(p.currentRow) {
		return
	}
	top, bottom, ok := p.speech.CaretPositionAtTextIndexInBytes(c, p.visibleByte(p.from))
	if !ok {
		return
	}
	mid := (top.Y + bottom.Y) / 2
	y := mid - p.textBounds.Min.Y + p.unit/3
	if !starting && !p.manualScroll && p.playLine == y {
		return
	}
	p.playLine = y
	// Resume if the producer scrolls back to the spoken line or the
	// conversation catches up. Otherwise leave their reading position alone.
	h := p.visible.Dy()
	if offset := mid - p.visible.Min.Y; offset >= 2*h/5 && offset <= 3*h/5 {
		p.manualScroll = false
	} else if !p.manualScroll {
		panel.EnsureRectangleVisible(image.Rect(0, y-h/2, 1, y+h/2))
	}
}
