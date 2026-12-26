package desktop

import (
	"context"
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
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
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
		r.notice = locale.Say(i18n.Message{
			ID:          "clip-peaks-clipped",
			Description: "The loudest sound was too loud for the format. Name is a clip.",
			Other:       "Peaks above full scale in {{.Name}} are now clipped",
		}, locale.With{"Name": clip.Title})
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
		r.notice = locale.Say(i18n.Message{
			ID:    "sync-the-microphones-before-placing-a-marker",
			Other: "Sync the recordings before placing a marker",
		})
		return
	}
	at := b.Anchor + r.session.OriginFrame
	lo, hi := r.programme()
	if at < lo || at >= hi {
		r.notice = locale.Say(i18n.Message{
			ID:    "choose-a-point-between-start-and-end",
			Other: "Choose a point between Start and End",
		})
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
		r.notice = locale.Say(i18n.Message{ID: "segment-1-already-starts-here", Other: "Segment 1 already starts here"})
		return
	}
	for i, other := range m.Breaks {
		if i != moving && other.Anchor == b.Anchor && other.Advert == b.Advert {
			r.notice = locale.Say(i18n.Message{
				ID:          "marker-already-here",
				Description: "Marker is a name such as Segment 2 or CTA 1.",
				Other:       "{{.Marker}} is already here",
			}, locale.With{"Marker": m.BreakLabel(i)})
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
	label(&p.title, locale.Say(i18n.Message{
		ID:          "programme",
		Description: "The list of everything in the episode, in order.",
		Other:       "Programme",
	}), theme.ink, 1.1, true)
	label(&p.inMix, locale.Say(i18n.Message{
		ID:          "in-mix",
		Description: "The heading of a column with times in the finished episode.",
		Other:       "In mix",
	}), theme.subtle, .96, false)
	p.inMix.SetHorizontalAlign(bw.HorizontalAlignEnd)

	index := p.row - firstBreakRow
	var heading string
	switch p.row {
	case introRow:
		heading = locale.Say(segment1Text)
	case outroRow:
		heading = locale.Say(endText)
	case stingRow:
		heading = locale.Say(i18n.Message{
			ID:          "shared-bumper",
			Description: "A bumper is a short piece of music between two segments. This one plays before several segments.",
			Other:       "Shared bumper",
		})
	default:
		heading = m.BreakLabel(index)
		p.dropdown(c, a, &p.marker, locale.Say(i18n.Message{
			ID:          "marker",
			Description: "The button that opens the menu for this marker.",
			Other:       "Marker",
		}), locale.Say(i18n.Message{ID: "move-or-remove-this-marker", Other: "Move or remove this marker"}))
	}
	label(&p.heading, heading, theme.ink, 1.25, true)
	if p.row != stingRow {
		p.jump.add(c, a, "document", locale.Say(i18n.Message{ID: "show-in-edit", Other: "Show in Edit"}), locale.Say(i18n.Message{
			ID:    "show-this-marker-in-the-transcript",
			Other: "Show this marker in the transcript",
		}), r.session.Synced(), func() {
			r.closePanel()
			r.jumpMusic(p.previewIndex)
		})
	}
	if p.hasChapter() {
		a.AddWidget(&p.chapterLabel)
		a.AddWidget(&p.chapter)
		label(&p.chapterLabel, locale.Say(i18n.Message{ID: "chapter-title", Other: "Chapter title"}), theme.ink, 1, true)
		p.chapter.SetVerticalAlign(bw.VerticalAlignMiddle)
		title := m.OpeningTitle
		if index >= 0 {
			title = m.Breaks[index].Title
		}
		p.chapter.SetValue(title)
		inProjectForms(&p.chapter)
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
		originalGap: locale.Say(i18n.Message{
			ID:          "gap-original",
			Description: "The silence before a segment stays as recorded.",
			Other:       "Original gap",
		}), shortenedGap: locale.Say(i18n.Message{
			ID:          "gap-shortened",
			Description: "The silence before a segment is shorter than recorded.",
			Other:       "Shortened gap",
		}),
		joinedGap: locale.Say(i18n.Message{
			ID:          "gap-with-sounds",
			Description: "The gap before a segment loses its silence but keeps its sounds.",
			Other:       "Gap with sounds",
		}), closedGap: locale.Say(i18n.Message{
			ID:          "gap-closed",
			Description: "The gap before a segment is gone.",
			Other:       "Closed gap",
		}),
	}[gapOf(b)]
}

func (p *musicPanel) beforeClip(c *guigui.Context, a *guigui.ChildAdder) {
	r := p.root
	m := r.session.Music
	title, message, colour := "", "", theme.subtle
	if p.hasGap() {
		b := m.Breaks[p.previewIndex]
		p.dropdown(c, a, &p.gap, gapName(b), locale.Say(i18n.Message{ID: "choose-when-the-bumper-starts", Other: "Choose when the bumper starts"}))
		title = locale.Say(beforeTheBumperText)
		check := i18n.Message{
			ID:    "check-sound-before-clip",
			Other: "Check the {{.Seconds}} s of sound kept before the clip.",
		}
		for _, other := range m.Breaks {
			if other.Anchor == b.Anchor && other.Advert && other.Clip != nil {
				title = strings.Join([]string{locale.Say(beforeTheBumperText), locale.Say(i18n.Message{ID: "the-advert-plays-in-full", Other: "The call to action plays in full"})}, "  ·  ")
				check = i18n.Message{
					ID:    "check-sound-before-advert",
					Other: "Check the {{.Seconds}} s of sound kept before the call to action.",
				}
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
				message = locale.Say(i18n.Message{
					ID:          "removed-sound-from",
					Description: "Names is a list of presenters. Gap with sounds is an option in the same screen.",
					Other:       "Removed sound from {{.Names}} at {{.Time}}. Gap with sounds restores it.",
				}, locale.With{"Names": named(names), "Time": clock(place.LostAt)})
				colour = theme.warning.text
			case b.Close:
				message = locale.Say(i18n.Message{
					ID:    "removed-and-kept",
					Other: "Removed {{.Removed}} s and kept {{.Kept}} s after the last word.",
				}, locale.With{"Removed": locale.Decimal(float64(place.Quiet)/playbackRate, 2), "Kept": locale.Decimal(float64(place.Retained)/playbackRate, 2)})
			case place.Review:
				message = locale.Say(check, locale.With{"Seconds": locale.Decimal(float64(place.Retained)/playbackRate, 2)})
				colour = theme.warning.text
			case b.Join || b.Shorten:
				message = locale.Say(i18n.Message{ID: "quiet-removed", Other: "{{.Seconds}} s of quiet removed."}, locale.With{"Seconds": locale.Decimal(float64(place.Quiet)/playbackRate, 2)})
			default:
				message = locale.Say(i18n.Message{ID: "the-original-gap-is-unchanged", Other: "The original gap is unchanged."})
			}
			break
		}
	} else if p.row == stingRow {
		title, message = locale.Say(i18n.Message{ID: "shared-assignment", Other: "Shared assignment"}), locale.Say(i18n.Message{
			ID:    "changes-apply-to-all-segments-that-use-this",
			Other: "Changes apply to all segments that use this bumper.",
		})
	}
	if r.musicIssue != "" {
		message, colour = r.musicIssue, theme.warning.text
		a.AddWidget(&p.issue)
		p.issue.SetText(message)
	} else if !r.session.Synced() {
		message, colour = locale.Say(i18n.Message{
			ID:    "sync-the-microphones-in-edit-to-hear-the",
			Other: "Sync the recordings in Edit to hear the transition.",
		}), theme.warning.text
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
	name, tip := locale.Say(i18n.Message{ID: "choose-bumper", Other: "Choose bumper"}), locale.Say(i18n.Message{
		ID:    "choose-a-clip-or-drop-a-flac-or",
		Other: "Choose a clip or drop a FLAC or WAV",
	})
	into := i18n.Message{
		ID:    "into-the-bumper",
		Other: "{{.Seconds}} s into the bumper",
	}
	switch {
	case p.row == introRow:
		name, into = locale.Say(i18n.Message{ID: "choose-intro", Other: "Choose intro"}), i18n.Message{
			ID:    "into-the-intro",
			Other: "{{.Seconds}} s into the intro",
		}
	case p.row == outroRow:
		name = locale.Say(i18n.Message{ID: "choose-outro", Other: "Choose outro"})
	case p.advert:
		name = locale.Say(i18n.Message{ID: "choose-advert", Other: "Choose CTA"})
	}
	if p.clip != nil {
		name = p.clip.Title
		tip = name
		switch {
		case p.row == introRow:
			name = locale.Say(introText)
		case p.row == outroRow:
			name = locale.Say(outroText)
		case p.advert:
			name = locale.Say(advertText)
		}
		if p.row >= firstBreakRow && !p.advert && p.root.session.Music.Breaks[p.previewIndex].Clip == nil {
			tip = locale.Say(i18n.Message{
				ID:          "clip-default",
				Description: "Name is a clip that comes from the profile.",
				Other:       "{{.Name}} (default)",
			}, locale.With{"Name": tip})
		}
		tip = facts(tip, locale.Say(i18n.Message{ID: "replace-or-detach-this-clip", Other: "Replace or detach this clip"}))
	}
	p.dropdown(c, a, &p.lane, name, tip)
	p.lane.tint(c, theme.music.fill)
	if !p.ready {
		a.AddWidget(&p.prompt)
		p.prompt.SetHorizontalAlign(bw.HorizontalAlignCenter)
		switch {
		case p.clip == nil:
			label(&p.prompt, locale.Say(i18n.Message{
				ID:    "choose-a-file-or-drop-a-flac-or",
				Other: "Choose a file or drop a FLAC or WAV here.",
			}), theme.subtle, 1, false)
		case p.clip.Role != "":
			label(&p.prompt, locale.Say(i18n.Message{
				ID:    "restore-the-profile-in-show-or-replace-this",
				Other: "Restore the profile in Show or replace this clip.",
			}), theme.warning.text, 1, true)
		default:
			label(&p.prompt, locale.Say(i18n.Message{
				ID:    "clip-unavailable-drop-a-flac-or-wav-to",
				Other: "Clip unavailable. Drop a FLAC or WAV to replace it.",
			}), theme.warning.text, 1, true)
		}
		return
	}
	if p.canPreview {
		p.ruler.build(a, p.from-p.clipAt, p.to-p.clipAt, playbackRate)
		a.AddWidget(&p.speech)
		label(&p.speech, locale.Say(i18n.Message{
			ID:          "speech",
			Description: "The label of the voices, below the music.",
			Other:       "Speech",
		}), theme.sync.text, .96, true)
	} else {
		p.ruler.build(a, 0, p.clip.Frames, p.clip.Rate)
	}
	a.AddWidget(&p.cue)
	if !p.hasCue() {
		message := locale.Say(i18n.Message{
			ID:    "the-outro-plays-in-full-after-the-closing",
			Other: "The outro plays in full after the closing speech.",
		})
		if p.advert {
			message = locale.Say(i18n.Message{
				ID:    "the-advert-plays-in-full-before-the-next",
				Other: "The call to action plays in full before the next bumper or speech.",
			})
		}
		label(&p.cue, message, theme.subtle, 1, false)
		return
	}
	a.AddWidget(&p.voice)
	label(&p.voice, locale.Say(i18n.Message{ID: "voice-entry-point", Other: "Voice entry point"}), theme.sync.text, 1, true)
	clip := p.clip
	at := p.voiceEntry()
	when := locale.Say(into, locale.With{"Seconds": locale.Decimal(float64(at)/float64(clip.Rate), 3)})
	state := locale.Say(i18n.Message{
		ID:          "seconds-overlap",
		Description: "The voice and the music play together for this time.",
		Other:       "{{.Seconds}} s overlap",
	}, locale.With{"Seconds": locale.Decimal(float64(clip.Frames-at)/float64(clip.Rate), 3)})
	glyph, action := "undo", locale.Say(i18n.Message{ID: "start-voice-at-clip-end", Other: "Start voice at clip end"})
	if at == clip.Frames {
		state = locale.Say(i18n.Message{ID: "confirmed-clip-end", Other: "Confirmed clip end"})
		if clip.Cue < 0 && !p.dragging {
			state, glyph, action = locale.Say(i18n.Message{ID: "automatic-clip-end", Other: "Automatic clip end"}), "check", locale.Say(i18n.Message{ID: "confirm-clip-end", Other: "Confirm clip end"})
		}
	}
	label(&p.cue, when+"  ·  "+state, theme.ink, 1, false)
	var styles bw.TextStyles
	styles.SetColorInRange(len(when), len(p.cue.Value()), theme.subtle)
	p.cue.SetOverrideStyles(&styles, false)
	if clip.Cue != clip.Frames {
		p.wait.add(c, a, glyph, action, locale.Say(i18n.Message{
			ID:    "play-the-whole-clip-before-speech-starts",
			Other: "Play the whole clip before speech starts",
		}), true, func() { p.setEntry(clip.Frames) })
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
		return locale.Say(pauseText)
	case p.root.mixEnd > p.root.out:
		return locale.Say(i18n.Message{
			ID:          "resume",
			Description: "A button that continues the sound after a pause.",
			Other:       "Resume",
		})
	default:
		return locale.Say(i18n.Message{ID: "play-transition", Other: "Play transition"})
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
		width := wide(c, 7*u/2, &p.marker.button)
		x -= width
		place(&p.marker, box(x, y, width, size))
		x -= u / 3
	}
	if p.row != stingRow {
		width := wide(c, 5*u, &p.jump.button)
		x -= width
		p.jump.place(l, box(x, y, width, size))
	}
	l.LayoutWidget(&p.heading, box(left, y, x-left-u/2, size))
	y += size + gap
	if p.hasChapter() {
		width := wide(c, 4*u-u/3, &p.chapterLabel) + u/3
		l.LayoutWidget(&p.chapterLabel, box(left, y, width, size))
		l.LayoutWidget(&p.chapter, box(left+width, y, right-left-width, size))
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
