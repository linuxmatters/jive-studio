package desktop

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"path/filepath"
	"slices"
	"strings"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/review"
)

const (
	introRow = iota
	stingRow
	outroRow
	firstBreakRow
)

type musicPanel struct {
	guigui.DefaultWidget
	root *studio
	row  int

	roles                                      bw.List[int]
	rows                                       guigui.WidgetSlice[*orderRow]
	title, inMix, heading, chapterLabel        bw.Text
	chapter                                    bw.TextInput
	before, detail, prompt, voice, cue, speech bw.Text
	issue                                      bw.TooltipArea
	marker, jump, lane, gap, wait              tool
	menu                                       bw.PopupMenu[int]
	menuRows                                   menuRows
	menuFor                                    *tool
	pending                                    func()
	ruler                                      cueRuler
	showDetail                                 bool
	divider                                    int
	separator                                  image.Rectangle

	previewIndex      int
	returnTo, breakAt int
	canPreview        bool
	advert            bool
	clip              *review.Clip
	checked           int
	ready             bool
	wave, bed         image.Rectangle
	from, to, clipAt  int // Output frames in the preview.
	unplaced          []float32
	dragging          bool
	entry             int
}

func (p *musicPanel) selectBreak(index int) {
	p.row = firstBreakRow + index
}

// Selecting a row does not seek. The producer can choose a destination
// in the transcript, then select the break to move without losing it.
func (p *musicPanel) configure(r *studio) {
	p.root = r
	m := r.session.Music
	if p.row >= firstBreakRow+len(m.Breaks) {
		p.row = introRow
	}
	var clip *review.Clip
	p.previewIndex = p.row - firstBreakRow
	p.advert = false
	switch p.row {
	case introRow:
		clip, p.previewIndex = m.Intro, -1
	case stingRow:
		clip = m.Sting
		for _, i := range m.BreakOrder() {
			b := m.Breaks[i]
			if !b.Advert && !b.Silent && b.Clip == nil {
				p.previewIndex = i
				break
			}
		}
	case outroRow:
		clip, p.previewIndex = m.Outro, -2
	default:
		b := m.Breaks[p.row-firstBreakRow]
		clip, p.advert = b.EffectiveClip(m), b.Advert
	}
	if clip == nil || p.clip != clip || p.checked != r.generation {
		old := p.clip
		p.clip, p.checked, p.dragging = clip, r.generation, false
		p.ready = clip != nil
		if !p.ready || old == nil || old.SHA256 != clip.SHA256 {
			p.unplaced = nil
		}
	}
	p.canPreview = r.session.Synced() && r.musicIssue == "" && p.ready && (p.row != stingRow || p.previewIndex >= 0)
	if p.canPreview {
		p.from, p.to, p.clipAt = r.musicWindow(p.previewIndex)
		p.canPreview = p.from < p.to
	}
}

func (p *musicPanel) hasCue() bool {
	return p.row != outroRow && !p.advert && p.ready
}

// Detaching a segment opts it out of future default stings too.
func (p *musicPanel) assign(clip *review.Clip) {
	m := p.root.session.Music
	switch p.row {
	case introRow:
		m.Intro = clip
	case stingRow:
		m.Sting = clip
	case outroRow:
		m.Outro = clip
	default:
		m.Breaks = slices.Clone(m.Breaks)
		b := &m.Breaks[p.row-firstBreakRow]
		b.Clip, b.Silent = clip, clip == nil && !b.Advert
	}
	p.root.changeMusic(m)
}

func (p *musicPanel) inheritSting() {
	m := p.root.session.Music
	m.Breaks = slices.Clone(m.Breaks)
	b := &m.Breaks[p.row-firstBreakRow]
	b.Clip, b.Silent = nil, false
	p.root.changeMusic(m)
}

func (p *musicPanel) drop(r *studio, path string) {
	p.configure(r)
	ctx := context.Background()
	if strings.EqualFold(filepath.Ext(path), ".jive") {
		roles, err := review.ReuseMusic(ctx, path)
		if err != nil {
			r.notice = err.Error()
			return
		}
		m := r.session.Music
		m.Intro, m.Sting, m.Outro = roles.Intro, roles.Sting, roles.Outro
		r.changeMusic(m)
		return
	}
	clip, err := review.OpenClip(ctx, path)
	if err != nil {
		r.notice = err.Error()
		return
	}
	same := func(c *review.Clip) bool {
		return c != nil && c.SHA256 == clip.SHA256
	}
	if same(p.clip) {
		return
	}
	if p.row >= firstBreakRow && !p.advert && same(r.session.Music.Sting) {
		p.inheritSting()
		return
	}
	if p.advert || p.row == outroRow {
		clip.Cue = clip.Frames // No incoming alignment for these roles.
	}
	p.assign(clip)
	if clip.Clipped && r.notice == "" {
		r.notice = fmt.Sprintf("Peaks above full scale in %s are now clipped", clip.Title)
	}
}

func (r *studio) markerTarget() review.Break {
	r.stopMusicPreview()
	b := review.Break{Anchor: r.markSample() - r.session.OriginFrame}
	if r.wordEnd > 0 && r.selectedTrack >= 0 {
		b.Track, b.Word = r.selectedTrack+1, r.caretWord().Source
	}
	return b
}

func (p *musicPanel) addMarker(r *studio, b review.Break) {
	p.placeBreak(r, b, -1)
}

func (p *musicPanel) placeBreak(r *studio, b review.Break, moving int) {
	if !r.session.Synced() {
		r.notice = "Sync the microphones before placing a marker"
		return
	}
	at := b.Anchor + r.session.OriginFrame
	lo, hi := r.programme()
	if at < lo || at >= hi {
		r.notice = "Choose a point between Start and End"
		return
	}
	m := r.session.Music
	if moving >= 0 {
		old := m.Breaks[moving]
		b.Title = old.Title
		b.Shorten, b.Join, b.Close = old.Shorten, old.Join, old.Close
		b.Advert, b.Silent, b.Clip = old.Advert, old.Silent, old.Clip
	} else {
		b.Join = !b.Advert && b.EffectiveClip(m) != nil
		b.Close = b.Join
	}
	if r.opensProgramme(b, lo) {
		r.notice = "Segment 1 already starts here"
		return
	}
	for i, other := range m.Breaks {
		if i != moving && other.Anchor == b.Anchor && other.Advert == b.Advert {
			r.notice = fmt.Sprintf("%s is already here", m.BreakLabel(i))
			return
		}
	}
	// The list and mix use BreakOrder. Moving a marker changes its
	// position, not the project index that identifies its assignment.
	m.Breaks = slices.Clone(m.Breaks)
	if moving < 0 {
		moving = len(m.Breaks)
		m.Breaks = append(m.Breaks, b)
	} else {
		m.Breaks[moving] = b
	}
	if r.changeMusic(m) {
		p.selectBreak(moving)
	}
}

func (p *musicPanel) setEntry(at int) {
	if at != p.clip.Cue {
		clip := *p.clip
		clip.Cue = at
		p.assign(&clip)
	}
}

func (p *musicPanel) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	r := p.root
	m := r.session.Music
	a.AddWidget(&p.roles)
	p.list(c)
	for _, t := range []*bw.Text{&p.title, &p.inMix, &p.heading} {
		a.AddWidget(t)
		t.SetEllipsisString("…")
	}
	label(&p.title, "Programme", theme.ink, 1.1, true)
	label(&p.inMix, "In mix", theme.subtle, .96, false)
	p.inMix.SetHorizontalAlign(bw.HorizontalAlignEnd)

	index := p.row - firstBreakRow
	var heading string
	switch p.row {
	case introRow:
		heading = "Segment 1"
	case outroRow:
		heading = "End"
	case stingRow:
		heading = "Shared bumper"
	default:
		heading = m.BreakLabel(index)
		p.dropdown(c, a, &p.marker, "Marker", "Move or remove this marker")
	}
	label(&p.heading, heading, theme.ink, 1.25, true)
	if p.row != stingRow {
		p.jump.add(c, a, "document", "Show in Edit", "Show this marker in the transcript", r.session.Synced(), func() {
			r.closePanel()
			r.jumpMusic(p.previewIndex)
		})
	}
	if p.hasChapter() {
		a.AddWidget(&p.chapterLabel)
		a.AddWidget(&p.chapter)
		label(&p.chapterLabel, "Chapter title", theme.ink, 1, true)
		p.chapter.SetVerticalAlign(bw.VerticalAlignMiddle)
		title := m.OpeningTitle
		if index >= 0 {
			title = m.Breaks[index].Title
		}
		p.chapter.SetValue(title)
		p.chapter.OnValueChanged(func(_ *guigui.Context, value string, committed bool) {
			value = strings.TrimSpace(value)
			if !committed || value == title {
				return
			}
			next := r.session.Music
			if index < 0 {
				next.OpeningTitle = value
			} else {
				next.Breaks = slices.Clone(next.Breaks)
				next.Breaks[index].Title = value
			}
			r.changeMusic(next)
		})
	}
	if p.ready && !p.canPreview && len(p.unplaced) == 0 {
		// A broken assignment elsewhere can prevent preview. Draw the
		// selected clip on its own until the mix is available again.
		samples, _, err := p.clip.Decode(context.Background())
		if err != nil {
			r.notice = err.Error()
		}
		p.unplaced = clipPeaks(samples)
		p.ready = len(p.unplaced) > 0
	}
	p.beforeClip(c, a)
	p.lanes(c, a)
	if p.menu.IsOpen() {
		p.buildMenu(c, a)
	}
	return nil
}

func (p *musicPanel) hasChapter() bool {
	return p.row == introRow || p.row >= firstBreakRow && !p.advert
}

func (p *musicPanel) hasGap() bool {
	return p.row >= firstBreakRow && p.hasCue()
}

// What happens to the pause before a bumper.
type gapKind int

const (
	originalGap gapKind = iota
	shortenedGap
	joinedGap
	closedGap
)

func gapOf(b review.Break) gapKind {
	switch {
	case b.Close:
		return closedGap
	case b.Join:
		return joinedGap
	case b.Shorten:
		return shortenedGap
	default:
		return originalGap
	}
}

func gapName(b review.Break) string {
	return [...]string{
		originalGap: "Original gap", shortenedGap: "Shortened gap",
		joinedGap: "Gap with sounds", closedGap: "Closed gap",
	}[gapOf(b)]
}

func (p *musicPanel) beforeClip(c *guigui.Context, a *guigui.ChildAdder) {
	r := p.root
	m := r.session.Music
	title, message, colour := "", "", theme.subtle
	if p.hasGap() {
		b := m.Breaks[p.previewIndex]
		p.dropdown(c, a, &p.gap, gapName(b), "Choose when the bumper starts")
		title = "Before the bumper"
		check := "Check the %.2f s of sound kept before the clip."
		for _, other := range m.Breaks {
			if other.Anchor == b.Anchor && other.Advert && other.Clip != nil {
				title = strings.Join([]string{"Before the bumper", "The advert plays in full"}, "  ·  ")
				check = "Check the %.2f s of sound kept before the advert."
			}
		}
		for _, place := range r.player.placements {
			if place.Break != p.previewIndex {
				continue
			}
			switch {
			case len(place.Lost) > 0:
				var names []string
				for _, i := range place.Lost {
					names = append(names, r.presenters[i])
				}
				message = fmt.Sprintf("Removed sound from %s at %s. Gap with sounds restores it.", named(names), clock(place.LostAt))
				colour = theme.warning.text
			case b.Close:
				message = fmt.Sprintf("Removed %.2f s and kept %.2f s after the last word.",
					float64(place.Quiet)/playbackRate, float64(place.Retained)/playbackRate)
			case place.Review:
				message = fmt.Sprintf(check, float64(place.Retained)/playbackRate)
				colour = theme.warning.text
			case b.Join || b.Shorten:
				message = fmt.Sprintf("%.2f s of quiet removed.", float64(place.Quiet)/playbackRate)
			default:
				message = "The original gap is unchanged."
			}
			break
		}
	} else if p.row == stingRow {
		title, message = "Shared assignment", "Changes apply to all segments that use this bumper."
	}
	if r.musicIssue != "" {
		message, colour = r.musicIssue, theme.warning.text
		a.AddWidget(&p.issue)
		p.issue.SetText(message)
	} else if !r.session.Synced() {
		message, colour = "Sync the microphones in Edit to hear the transition.", theme.warning.text
	}
	p.showDetail = message != ""
	if p.showDetail {
		a.AddWidget(&p.before)
		a.AddWidget(&p.detail)
		label(&p.before, title, theme.ink, 1, true)
		label(&p.detail, message, colour, 1, false)
		p.detail.SetEllipsisString("…")
	}
}

func (p *musicPanel) lanes(c *guigui.Context, a *guigui.ChildAdder) {
	name, tip := "Choose bumper", "Choose a clip or drop a FLAC or WAV"
	into := "%.3f s into the bumper"
	switch {
	case p.row == introRow:
		name, into = "Choose intro", "%.3f s into the intro"
	case p.row == outroRow:
		name = "Choose outro"
	case p.advert:
		name = "Choose advert"
	}
	if p.clip != nil {
		name = p.clip.Title
		tip = name
		switch {
		case p.row == introRow:
			name = "Intro"
		case p.row == outroRow:
			name = "Outro"
		case p.advert:
			name = "Advert"
		}
		if p.row >= firstBreakRow && !p.advert && p.root.session.Music.Breaks[p.previewIndex].Clip == nil {
			tip = fmt.Sprintf("%s (default)", tip)
		}
		tip = facts(tip, "Replace or detach this clip")
	}
	p.dropdown(c, a, &p.lane, name, tip)
	p.lane.tint(c, theme.music.fill)
	if !p.ready {
		a.AddWidget(&p.prompt)
		p.prompt.SetHorizontalAlign(bw.HorizontalAlignCenter)
		switch {
		case p.clip == nil:
			label(&p.prompt, "Choose a file or drop a FLAC or WAV here.", theme.subtle, 1, false)
		case p.clip.Role != "":
			label(&p.prompt, "Restore the profile in Show or replace this clip.", theme.warning.text, 1, true)
		default:
			label(&p.prompt, "Clip unavailable. Drop a FLAC or WAV to replace it.", theme.warning.text, 1, true)
		}
		return
	}
	if p.canPreview {
		p.ruler.build(a, p.from-p.clipAt, p.to-p.clipAt, playbackRate)
		a.AddWidget(&p.speech)
		label(&p.speech, "Speech", theme.sync.text, .96, true)
	} else {
		p.ruler.build(a, 0, p.clip.Frames, p.clip.Rate)
	}
	a.AddWidget(&p.cue)
	if !p.hasCue() {
		message := "The outro plays in full after the closing speech."
		if p.advert {
			message = "The advert plays in full before the next bumper or speech."
		}
		label(&p.cue, message, theme.subtle, 1, false)
		return
	}
	a.AddWidget(&p.voice)
	label(&p.voice, "Voice entry point", theme.sync.text, 1, true)
	clip := p.clip
	at := p.voiceEntry()
	when := fmt.Sprintf(into, float64(at)/float64(clip.Rate))
	state := fmt.Sprintf("%.3f s overlap", float64(clip.Frames-at)/float64(clip.Rate))
	glyph, action := "undo", "Start voice at clip end"
	if at == clip.Frames {
		state = "Confirmed clip end"
		if clip.Cue < 0 && !p.dragging {
			state, glyph, action = "Automatic clip end", "check", "Confirm clip end"
		}
	}
	label(&p.cue, when+"  ·  "+state, theme.ink, 1, false)
	var styles bw.TextStyles
	styles.SetColorInRange(len(when), len(p.cue.Value()), theme.subtle)
	p.cue.SetOverrideStyles(&styles, false)
	if clip.Cue != clip.Frames {
		p.wait.add(c, a, glyph, action, "Play the whole clip before speech starts", true, func() { p.setEntry(clip.Frames) })
	}
}

func (p *musicPanel) voiceEntry() int {
	if !p.hasCue() {
		return -1
	}
	if p.dragging {
		return p.entry
	}
	return p.clip.VoiceEntry()
}

func (p *musicPanel) previewAvailable() bool {
	return p.canPreview && !p.dragging
}

func (p *musicPanel) previewLabel() string {
	switch {
	case p.root.playing:
		return "Pause"
	case p.root.mixEnd > p.root.out:
		return "Resume"
	default:
		return "Play transition"
	}
}

func (p *musicPanel) restartPreview() {
	if !p.previewAvailable() {
		return
	}
	r := p.root
	r.stopMusicPreview()
	r.previewMusic(p.previewIndex)
}

func (p *musicPanel) togglePreview() {
	if !p.previewAvailable() {
		return
	}
	r := p.root
	switch {
	case r.player.Playing():
		r.player.Pause()
	case r.mixEnd > 0:
		r.player.PlayUntilOutput(r.mixEnd)
	default:
		p.restartPreview()
	}
}

func (p *musicPanel) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u, line := bw.UnitSize(c), bw.LineHeight(c)
	size := line + 2*bw.RoundedCornerRadius(c)
	rect := b.Bounds()
	box := func(x, y, w, h int) image.Rectangle {
		return image.Rect(x, y, x+w, y+h).Add(rect.Min)
	}
	padding := min(5*u/6, rect.Dx()/50)
	gap := min(2*u/3, rect.Dy()/40)
	sidebar := min(23*u/2, 23*rect.Dx()/100)
	left, right := sidebar+padding, rect.Dx()-padding
	row := func(y, h int) image.Rectangle {
		return box(left, y, right-left, h)
	}
	y := gap + u/6
	p.divider = sidebar + rect.Min.X
	l.LayoutWidget(&p.title, box(padding, y, sidebar-2*padding-2*u, size))
	l.LayoutWidget(&p.inMix, box(sidebar-padding-2*u, y, 2*u, size))
	l.LayoutWidget(&p.roles, box(u/3, y+size+gap, sidebar-2*u/3, rect.Dy()-y-size-gap))
	var menuAt image.Point
	place := func(t *tool, bounds image.Rectangle) {
		t.place(l, bounds)
		if p.menuFor == t {
			menuAt = image.Pt(bounds.Min.X, bounds.Max.Y+u/8)
		}
	}
	x := right
	if p.row >= firstBreakRow {
		x -= 7 * u / 2
		place(&p.marker, box(x, y, 7*u/2, size))
		x -= u / 3
	}
	if p.row != stingRow {
		x -= 5 * u
		p.jump.place(l, box(x, y, 5*u, size))
	}
	l.LayoutWidget(&p.heading, box(left, y, x-left-u/2, size))
	y += size + gap
	if p.hasChapter() {
		l.LayoutWidget(&p.chapterLabel, box(left, y, 4*u, size))
		l.LayoutWidget(&p.chapter, box(left+4*u, y, right-left-4*u, size))
		y += size + gap
	}
	p.separator = row(y, 1)
	y += gap
	if p.showDetail {
		x = right
		if p.hasGap() {
			width := max(11*u/2, p.gap.button.Measure(c, guigui.Constraints{}).X)
			place(&p.gap, box(x-width, y+line-size/2, width, size))
			x -= width + u/3
		}
		if p.before.Value() != "" {
			l.LayoutWidget(&p.before, box(left, y, x-left, line))
			y += line
		}
		detail := box(left, y, x-left, line)
		l.LayoutWidget(&p.detail, detail)
		if p.root.musicIssue != "" {
			l.LayoutWidget(&p.issue, detail)
		}
		y += line + gap/2
	}
	end := rect.Dy() - gap
	if p.ready {
		l.LayoutWidget(&p.ruler, row(y, line+u/3))
		y += line + u/3
		x = right
		if p.hasCue() {
			if p.clip.Cue != p.clip.Frames {
				width := max(7*u, p.wait.button.Measure(c, guigui.Constraints{}).X)
				p.wait.place(l, box(x-width, end-line-size/2, width, size))
				x -= width + u/3
			}
			l.LayoutWidget(&p.voice, box(left, end-2*line, x-left, line))
		}
		l.LayoutWidget(&p.cue, box(left, end-line, x-left, line))
		end -= line + gap
		if p.hasCue() {
			end -= line
		}
	}
	p.wave = row(y, end-y)
	p.bed = p.wave
	if !p.ready {
		l.LayoutWidget(&p.prompt, p.wave)
	} else if p.canPreview {
		mid := y + p.wave.Dy()/2
		l.LayoutWidget(&p.speech, box(left+u/2, mid+u/4, 4*u, line))
		p.bed.Min.X = p.position(p.clipAt)
		p.bed.Max.X = p.position(p.clipAt+media.Frames(p.clip.Frames, p.clip.Rate, playbackRate)) + 1
	}
	width := min((right-left)/2, p.lane.button.Measure(c, guigui.Constraints{}).X)
	place(&p.lane, box(left+u/4, y+u/6, width, size))
	if p.menu.IsOpen() {
		measured := p.menu.Measure(c, guigui.Constraints{})
		l.LayoutWidget(&p.menu, image.Rectangle{Min: menuAt, Max: menuAt.Add(measured)})
	}
}

func (p *musicPanel) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	k.WriteInt(p.row)
	k.WriteBool(p.dragging)
	k.WriteInt(p.entry)
	k.WriteInt(p.checked)
	k.WriteBool(p.ready)
	k.WriteBool(p.canPreview)
	k.WriteBool(p.showDetail)
	k.WriteInt(p.from)
	k.WriteInt(p.to)
	k.WriteInt(p.clipAt)
	k.WriteInt(p.root.mixEnd)
	k.WriteInt(p.root.out)
	if p.clip != nil {
		k.WriteString(p.clip.SHA256)
		k.WriteInt(p.clip.Cue)
	}
}

func (p *musicPanel) position(out int) int {
	return p.wave.Min.X + media.Frames(out-p.from, p.to-p.from, p.wave.Dx()-1)
}

func (p *musicPanel) overWave(c *guigui.Context, b *guigui.WidgetBounds) bool {
	// The grip straddles the clip boundary at automatic or confirmed end.
	cursor := image.Pt(ebiten.CursorPosition())
	return !p.menu.IsOpen() && p.hasCue() && b.IsHitAtCursor() && cursor.In(p.bed.Inset(-bw.UnitSize(c)/4))
}

func (p *musicPanel) CursorShape(c *guigui.Context, b *guigui.WidgetBounds) (ebiten.CursorShapeType, bool) {
	return ebiten.CursorShapeEWResize, p.dragging || p.overWave(c, b)
}

func (p *musicPanel) HandlePointingInput(c *guigui.Context, b *guigui.WidgetBounds) guigui.HandleInputResult {
	if !p.dragging && (!inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) || !p.overWave(c, b)) {
		return guigui.HandleInputResult{}
	}
	if !p.dragging {
		p.root.stopMusicPreview()
	}
	// Commit the displayed frame, not the pointer after release.
	released := inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft)
	if !p.dragging || !released {
		x, _ := ebiten.CursorPosition()
		p.entry = cueFrame(p.bed, x, p.clip.Frames, p.clip.Cue)
	}
	if released {
		p.dragging = false
		p.setEntry(p.entry)
	} else {
		p.dragging = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	}
	return guigui.HandleInputByWidget(p)
}

func (p *musicPanel) Draw(c *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	u := bw.UnitSize(c)
	rect, w := b.Bounds(), p.wave
	fill := func(x, y, width, height int, clr color.Color) {
		vector.FillRect(dst, float32(x), float32(y), float32(width), float32(height), clr, false)
	}
	fill(rect.Min.X, rect.Min.Y, p.divider-rect.Min.X, rect.Dy(), theme.chrome)
	fill(p.divider, rect.Min.Y, 1, rect.Dy(), theme.line)
	fill(p.separator.Min.X, p.separator.Min.Y, p.separator.Dx(), 1, theme.line)
	fill(w.Min.X, w.Min.Y, w.Dx(), w.Dy(), theme.chrome)
	// A dropped file or closing menu can replace the mix during Tick,
	// after Layout. Do not index new peaks with the previous time range.
	if !p.ready || w.Empty() || p.checked != p.root.generation {
		return
	}
	step := max(2, u/10)
	if !p.canPreview {
		drawClipWave(dst, w, p.unplaced, step)
	} else {
		height := w.Dy() / 2
		fill(p.bed.Min.X, w.Min.Y, p.bed.Dx(), height, color.NRGBA{theme.music.fill.R, theme.music.fill.G, theme.music.fill.B, 24})
		for _, y := range []int{w.Min.Y, w.Min.Y + height, w.Max.Y - 1} {
			fill(w.Min.X, y, w.Dx(), 1, theme.line)
		}
		p.drawTransition(dst, step, u)
	}
	drawCue(dst, p.bed, p.voiceEntry(), p.clip.Frames, u)
	if p.canPreview && p.root.mixEnd > 0 && p.root.out >= p.from && p.root.out <= p.to {
		x := min(p.position(p.root.out), w.Max.X-step)
		fill(x, w.Min.Y, step, w.Dy(), theme.ink)
	}
}

func (p *musicPanel) drawTransition(dst *ebiten.Image, step, u int) {
	// Read the same post-edit peaks as Edit. While dragging, keep the
	// music and outgoing context fixed and slide only the incoming audio.
	played := waveform{editor: &p.root.editor}
	incoming, offset := 0, 0
	if p.dragging {
		incoming = p.clipAt + media.Frames(p.entry, p.clip.Rate, playbackRate)
		offset = p.clipAt + media.Frames(p.clip.VoiceEntry(), p.clip.Rate, playbackRate) - incoming
	}
	_, end := p.root.programme()
	limit := p.root.player.SpeechEnd(end)
	w := p.wave
	laneHeight := w.Dy() / 2
	height := laneHeight - u
	mid := w.Min.Y + u + height/2
	for _, y := range []int{mid, mid + laneHeight} {
		vector.FillRect(dst, float32(w.Min.X), float32(y), float32(w.Dx()), 1, theme.line, false)
	}
	for x := 0; x < w.Dx(); x += step {
		from := p.from + x*(p.to-p.from)/w.Dx()
		to := p.from + min(x+step, w.Dx())*(p.to-p.from)/w.Dx()
		width := min(step-1, w.Dx()-x)
		drawPeak(dst, w.Min.X+x, mid, width, height, played.peak(len(played.player.tracks), from, to), theme.music.fill)
		if offset != 0 && from >= p.clipAt {
			from, to = max(from, incoming)+offset, to+offset
		}
		var speech float32
		for track := range played.player.tracks {
			speech = max(speech, played.peak(track, from, min(to, limit)))
		}
		drawPeak(dst, w.Min.X+x, mid+laneHeight, width, height, speech, theme.sync.fill)
	}
}
