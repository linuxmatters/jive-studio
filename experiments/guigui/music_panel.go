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
	"github.com/linuxmatters/jive-studio/internal/profile"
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

	roles                                    bw.List[int]
	rows                                     guigui.WidgetSlice[*orderRow]
	chapterLabel                             bw.Text
	chapter                                  bw.TextInput
	title, source, file, detail, prompt, cue bw.Text
	stingFile, hint                          bw.Text
	profileName                              bw.Text
	choices                                  [2]tool
	choiceCount                              int
	issue                                    bw.TooltipArea
	preview, detach, sting, useDefault, wait tool
	jump, move, remove, gap, restore         tool

	previewIndex      int
	returnTo, breakAt int
	canPreview        bool
	advert            bool
	clip              *review.Clip
	checked           int
	ready             bool
	music, speech     bw.Text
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
	p.advert = false
	switch p.row {
	case introRow:
		clip = m.Intro
	case stingRow:
		clip = m.Sting
	case outroRow:
		clip = m.Outro
	default:
		b := m.Breaks[p.row-firstBreakRow]
		clip, p.advert = b.EffectiveClip(m), b.Advert
	}
	if clip != nil && p.clip == clip && p.checked == r.generation {
		return
	}
	old := p.clip
	p.clip, p.checked, p.dragging = clip, r.generation, false
	// Keep the assignment for repair. Never draw a replacement file's
	// waveform against the timing and cue saved for the original.
	ctx := context.Background()
	p.ready = clip != nil && clip.Check(ctx) == nil
	if !p.ready || old == nil || old.SHA256 != clip.SHA256 {
		p.unplaced = nil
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
		return c != nil && c.File == clip.File && c.SHA256 == clip.SHA256
	}
	if same(p.clip) {
		if r.musicIssue != "" || !p.ready {
			// The producer restored the original file. Retry its saved cue.
			r.stopMusicPreview()
			r.remixInPlace(r.player.Position())
		}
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
		b.Shorten, b.Join = old.Shorten, old.Join
		b.Advert, b.Silent, b.Clip = old.Advert, old.Silent, old.Clip
	} else {
		b.Join = !b.Advert && b.EffectiveClip(m) != nil
	}
	if r.opensProgramme(b, lo) {
		r.notice = "Segment 1 already starts here"
		return
	}
	for i, other := range m.Breaks {
		if i != moving && other.Anchor == b.Anchor && other.Advert == b.Advert {
			r.notice = m.BreakLabel(i) + " is already here"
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
	for _, t := range []*bw.Text{&p.title, &p.source, &p.file, &p.detail, &p.cue, &p.stingFile} {
		a.AddWidget(t)
		t.SetEllipsisString("…")
	}
	label(&p.title, "Programme", ink, 1.14, true)
	label(&p.source, "Source time", subtle, 0.96, false)
	p.source.SetHorizontalAlign(bw.HorizontalAlignEnd)
	p.sting.add(c, a, "", "Default sting", "Set the shared sting and voice entry for later segments", true, func() {
		r.stopMusicPreview()
		p.row = stingRow
	})
	p.sting.button.SetToggleable(true)
	p.sting.button.SetPressed(p.row == stingRow)
	sting := "Not set"
	if m.Sting != nil {
		sting = m.Sting.Name()
	}
	label(&p.stingFile, sting, subtle, 1, false)

	index := p.row - firstBreakRow
	preview := index
	var name string
	hint := "Right-click a timecode in the transcript to start a segment or mark an ad break."
	switch p.row {
	case introRow:
		name, preview = "Segment 1   ·   Intro", -1
	case outroRow:
		name, preview = "End   ·   Outro", -2
	case stingRow:
		name, preview = "Default sting", -1
		hint = "Mark a new segment in the transcript to hear this sting."
		for _, i := range m.BreakOrder() {
			b := m.Breaks[i]
			if b.Advert {
				continue
			}
			if b.Silent || b.Clip != nil {
				hint = "Choose Use default on a later segment to hear this sting."
				continue
			}
			preview = i
			hint = "Preview plays " + m.BreakLabel(i) + ". Changes apply to all segments that use the default sting."
			break
		}
	default:
		name = m.BreakLabel(index)
		if !p.advert {
			name += "   ·   " + stingRole(m.Breaks[index])
		}
	}
	p.previewIndex = preview
	synced := r.session.Synced()
	p.canPreview = synced && r.musicIssue == "" && p.ready && (p.row != stingRow || preview >= 0)
	if p.canPreview {
		p.from, p.to, p.clipAt = r.musicWindow(preview)
		p.canPreview = p.from < p.to
	}
	if p.canPreview {
		a.AddWidget(&p.music)
		a.AddWidget(&p.speech)
		lane := "Music"
		if p.advert {
			lane = "Advert"
		}
		label(&p.music, lane, musicColour, 0.96, true)
		label(&p.speech, "Speech", syncColour, 0.96, true)
	} else if p.ready && len(p.unplaced) == 0 {
		// Placed clips already have peaks in the played mix. Only decode
		// a standalone waveform when there is no preview yet.
		samples, _, err := p.clip.Decode(context.Background())
		if err != nil {
			r.notice = err.Error()
		}
		p.unplaced = clipPeaks(samples)
		p.ready = len(p.unplaced) > 0
	}
	glyph, action := "play", "Preview"
	if r.playing {
		glyph, action = "pause", "Pause"
	} else if r.mixEnd > r.out {
		action = "Resume"
	}
	p.preview.add(c, a, glyph, action, "Hear this transition with speech  Enter", p.canPreview, p.togglePreview)
	p.preview.button.SetTintColor(musicColour)
	detach := "Keep the marker without its clip"
	if p.row == stingRow {
		detach = "Remove the sting from all segments that use the default"
	}
	p.detach.add(c, a, "", "Detach clip", detach, p.clip != nil, func() { p.assign(nil) })
	p.clipDetails(c, a, name)
	p.choiceCount = 0
	if !p.advert {
		settings, err := profile.Resolve(r.exportPanel.details.Profile)
		if err != nil {
			if r.musicIssue == "" {
				label(&p.detail, err.Error(), amber, 1, true)
			}
		} else if len(settings.Music) > 0 {
			add := func(role, name string) {
				if _, ok := settings.Music[role]; !ok {
					return
				}
				choice := &p.choices[p.choiceCount]
				p.choiceCount++
				selected := p.ready && p.clip.Profile == settings.Ref && p.clip.Role == role
				choice.add(c, a, "", name, "Use "+name+" from "+settings.Name, true, func() {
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
				choice.button.SetToggleable(true)
				choice.button.SetPressed(selected)
			}
			switch p.row {
			case introRow:
				add("intro", "Intro")
			case outroRow:
				add("outro", "Outro")
			default:
				add("bumper-1", "Bumper 1")
				add("bumper-2", "Bumper 2")
			}
			if p.choiceCount > 0 {
				a.AddWidget(&p.profileName)
				label(&p.profileName, settings.Name, ink, 1, true)
				p.profileName.SetEllipsisString("…")
			}
		}
	}
	if p.row == introRow || index >= 0 && !p.advert {
		a.AddWidget(&p.chapterLabel)
		a.AddWidget(&p.chapter)
		label(&p.chapterLabel, "Chapter title", ink, 1, true)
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
	if index < 0 {
		a.AddWidget(&p.hint)
		label(&p.hint, hint, subtle, 1, false)
		p.hint.SetEllipsisString("…")
		return nil
	}

	b := m.Breaks[index]
	at := r.markSample()
	if r.mixEnd > 0 {
		at = p.breakAt
	}
	p.jump.add(c, a, "", "Go to", "Show the marker in the transcript", synced, func() { r.closePanel(); r.jumpMusic(index) })
	moved := b.Anchor != at-r.session.OriginFrame || !b.MatchesWord(r.session)
	lo, hi := r.programme()
	p.move.add(c, a, "", "Move to "+exactClock(sampleMS(at)), "First choose a word or waveform point between Start and End", synced && moved && at >= lo && at < hi, func() {
		p.placeBreak(r, r.markerTarget(), index)
	})
	if !b.Advert {
		p.useDefault.add(c, a, "", "Use default", "Follow the shared sting and cue again", b.Silent || b.Clip != nil, p.inheritSting)
		if p.hasCue() {
			for _, placement := range r.player.placements {
				if placement.Break != index {
					continue
				}
				detail := "Original gap"
				if b.Join {
					detail = "Joined at outgoing end"
				} else if b.Shorten {
					detail = "Shortened gap"
				}
				colour := subtle
				if placement.Review {
					detail += fmt.Sprintf("   ·   %.2f s kept. Preview to check unlabelled sound.", float64(placement.Retained)/playbackRate)
					colour = amber
				} else if b.Join || b.Shorten {
					detail += fmt.Sprintf("   ·   %.2f s of quiet removed", float64(placement.Quiet)/playbackRate)
				}
				label(&p.detail, detail, colour, 1, false)
			}
			change := func(join, shorten bool) {
				m := r.session.Music
				m.Breaks = slices.Clone(m.Breaks)
				m.Breaks[index].Join, m.Breaks[index].Shorten = join, shorten
				r.changeMusic(m)
			}
			if b.Join {
				p.gap.add(c, a, "", "Restore gap", "Restore the previous timing before this transition", true, func() { change(false, b.Shorten) })
			} else {
				p.gap.add(c, a, "", "Join ends", "Start after the outgoing speech and any advert. Keep unidentified sounds.", r.musicIssue == "", func() { change(true, b.Shorten) })
				if b.Shorten {
					p.restore.add(c, a, "", "Restore gap", "Restore the original gap instead of shortening it", true, func() { change(false, false) })
				}
			}
		}
	}
	p.remove.add(c, a, "", "Remove marker", "Remove this marker and its assignment without cutting speech", true, func() {
		m.Breaks = slices.Delete(slices.Clone(m.Breaks), index, index+1)
		if r.changeMusic(m) {
			p.row = introRow
		}
	})
	return nil
}

func (p *musicPanel) clipDetails(c *guigui.Context, a *guigui.ChildAdder, name string) {
	clip := p.clip
	if clip != nil {
		name += "   ·   " + clip.Name()
	}
	label(&p.file, name, ink, 1.14, true)
	stamp := func(frame int) string { return exactClock(int64(media.Frames(frame, clip.Rate, 1000))) }
	detail := "Drop a .jive project to reuse its intro, default sting, outro and voice cues."
	if !p.ready {
		a.AddWidget(&p.prompt)
		p.prompt.SetHorizontalAlign(bw.HorizontalAlignCenter)
		switch {
		case clip == nil:
			label(&p.prompt, "Drop a FLAC or WAV to assign a clip", subtle, 1.1, true)
		case clip.Role != "":
			label(&p.prompt, "Restore the profile in Show or replace this clip.", amber, 1.1, true)
		default:
			label(&p.prompt, "Clip unavailable. Drop a FLAC or WAV to replace it.", amber, 1.1, true)
		}
	} else {
		channels := "Mono"
		if clip.Channels == 2 {
			channels = "Stereo"
		}
		detail = channels + "   ·   " + stamp(clip.Frames) + "   ·   Drop a FLAC or WAV to replace, or a .jive to reuse music."
	}
	if p.root.musicIssue != "" {
		a.AddWidget(&p.issue)
		p.issue.SetText(p.root.musicIssue)
		label(&p.detail, p.root.musicIssue, amber, 1, true)
	} else {
		label(&p.detail, detail, subtle, 1, false)
	}
	if !p.hasCue() {
		cue := ""
		switch {
		case p.advert:
			cue = "An advert plays in full before the next sting or speech."
		case p.row == outroRow:
			cue = "The outro starts at End and plays in full."
		case p.row >= firstBreakRow:
			cue = "Drop a clip here for this segment only."
			if p.root.session.Music.Sting == nil {
				cue = "Choose Default sting below to share a clip across segments."
			}
		case p.row == introRow:
			cue = "The voice entry marks where the opening voice comes in."
		}
		label(&p.cue, cue, subtle, 1, false)
		return
	}
	at := clip.VoiceEntry()
	if p.dragging {
		at = p.entry
	}
	cue := "Voice at " + stamp(at) + " · Overlap"
	if at == clip.Frames {
		cue = "Confirmed end " + stamp(at)
		if clip.Cue == -1 && !p.dragging {
			cue = "Automatic end " + stamp(at)
		}
	}
	label(&p.cue, cue+" · Drag cue", syncColour, 1, true)
	p.wait.add(c, a, "", "Clip end", "Confirm that speech starts at clip end", clip.Cue != clip.Frames, func() { p.setEntry(clip.Frames) })
}

func (p *musicPanel) togglePreview() {
	if !p.canPreview {
		return
	}
	r := p.root
	switch {
	case r.player.Playing():
		r.player.Pause()
	case r.mixEnd > 0:
		r.player.PlayUntilOutput(r.mixEnd)
	default:
		if err := r.session.Music.Check(context.Background()); err != nil {
			r.remixInPlace(r.player.Position())
			return
		}
		r.previewMusic(p.previewIndex)
	}
}

func (p *musicPanel) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	size := bw.LineHeight(c) + 2*bw.RoundedCornerRadius(c)
	rect := b.Bounds()
	box := func(x, y, w, h int) image.Rectangle {
		return image.Rect(x, y, x+w, y+h).Add(rect.Min)
	}
	left, right := 11*u, rect.Dx()-u
	top, foot := u/2, rect.Dy()-size-u/2
	l.LayoutWidget(&p.title, box(u, top, 5*u, size))
	l.LayoutWidget(&p.source, box(6*u, top, 7*u/2, size))
	l.LayoutWidget(&p.roles, box(3*u/4, top+size+u/4, 37*u/4, foot-size-3*u/2))
	l.LayoutWidget(&p.file, box(left, top, right-left-9*u, size))
	p.preview.place(l, box(right-35*u/4, top, 4*u, size))
	p.detach.place(l, box(right-9*u/2, top, 9*u/2, size))
	detail := box(left, top+size, right-left, u)
	l.LayoutWidget(&p.detail, detail)
	if p.root.musicIssue != "" {
		l.LayoutWidget(&p.issue, detail)
	}
	y := foot - size - 3*u/4
	p.wave = box(left, top+size+5*u/4, right-left, y-top-size-3*u/2)
	if p.row == introRow || p.row >= firstBreakRow && !p.advert {
		l.LayoutWidget(&p.chapterLabel, box(left, top+size+5*u/4, 4*u, size))
		l.LayoutWidget(&p.chapter, box(left+4*u, top+size+5*u/4, right-left-4*u, size))
		p.wave.Min.Y += size + u/2
	}
	if p.choiceCount > 0 {
		y := p.wave.Min.Y - rect.Min.Y
		l.LayoutWidget(&p.profileName, box(left, y, right-left-5*u*p.choiceCount, size))
		for i := range p.choiceCount {
			p.choices[i].place(l, box(right-5*u*(p.choiceCount-i)+u/4, y, 19*u/4, size))
		}
		p.wave.Min.Y += size + u/2
	}
	if !p.ready {
		l.LayoutWidget(&p.prompt, p.wave)
	}
	p.bed = p.wave
	if p.canPreview {
		p.wave.Min.X += 5 * u / 2
		mid := p.wave.Min.Y + p.wave.Dy()/2
		l.LayoutWidget(&p.music, image.Rect(p.bed.Min.X, p.wave.Min.Y, p.wave.Min.X, mid))
		l.LayoutWidget(&p.speech, image.Rect(p.bed.Min.X, mid, p.wave.Min.X, p.wave.Max.Y))
		p.bed.Min.X = p.position(p.clipAt)
		p.bed.Max.X = p.position(p.clipAt+media.Frames(p.clip.Frames, p.clip.Rate, playbackRate)) + 1
	}
	cueRight := right
	if p.hasCue() {
		cueRight -= 7 * u / 2
		p.wait.place(l, box(cueRight, y, 7*u/2, size))
		if p.row >= firstBreakRow {
			cueRight -= 17 * u / 4
			p.gap.place(l, box(cueRight, y, 4*u, size))
			if br := p.root.session.Music.Breaks[p.row-firstBreakRow]; br.Shorten && !br.Join {
				cueRight -= 17 * u / 4
				p.restore.place(l, box(cueRight, y, 4*u, size))
			}
		}
	}
	l.LayoutWidget(&p.cue, box(left, y, cueRight-left-u/4, size))
	p.sting.place(l, box(u, foot, 5*u, size))
	l.LayoutWidget(&p.stingFile, box(25*u/4, foot, 15*u/4, size))
	if p.row >= firstBreakRow {
		p.jump.place(l, box(left, foot, 3*u, size))
		p.move.place(l, box(left+13*u/4, foot, 7*u, size))
		if !p.advert {
			p.useDefault.place(l, box(right-43*u/4, foot, 9*u/2, size))
		}
		p.remove.place(l, box(right-11*u/2, foot, 11*u/2, size))
	} else {
		l.LayoutWidget(&p.hint, box(left, foot, right-left, size))
	}
}

func (p *musicPanel) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	k.WriteInt(p.row)
	k.WriteBool(p.dragging)
	k.WriteInt(p.entry)
	k.WriteInt(p.checked)
	k.WriteBool(p.ready)
	k.WriteBool(p.canPreview)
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
	return p.hasCue() && b.IsHitAtCursor() && cursor.In(p.wave) && cursor.In(p.bed.Inset(-bw.UnitSize(c)/4))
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
		width := max(1, p.bed.Dx()-1)
		x = min(width, max(0, x-p.bed.Min.X))
		p.entry = media.Frames(x, width, p.clip.Frames)
		if p.clip.Cue >= 0 && x == media.Frames(p.clip.Cue, p.clip.Frames, width) {
			p.entry = p.clip.Cue // A click on the cue must not round the saved frame.
		}
	}
	if released {
		p.dragging = false
		p.setEntry(p.entry)
	} else {
		p.dragging = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	}
	return guigui.HandleInputByWidget(p)
}

// Take the larger channel peak. Averaging the channels can hide a fade
// in a stereo clip whose channels have opposite polarity.
func clipPeaks(samples [][]float32) []float32 {
	if len(samples) == 0 {
		return nil
	}
	peaks := make([]float32, (len(samples[0])+peakBlock-1)/peakBlock)
	for _, channel := range samples {
		for i, v := range channel {
			peaks[i/peakBlock] = max(peaks[i/peakBlock], v, -v)
		}
	}
	return peaks
}

func (p *musicPanel) Draw(c *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	u := bw.UnitSize(c)
	rect, w := b.Bounds(), p.wave
	fill := func(x, y, width, height int, clr color.Color) {
		vector.FillRect(dst, float32(x), float32(y), float32(width), float32(height), clr, false)
	}
	y := rect.Max.Y - bw.LineHeight(c) - 2*bw.RoundedCornerRadius(c) - u
	fill(rect.Min.X+u, y, rect.Dx()-2*u, 1, line)
	fill(rect.Min.X+11*u-u/2, rect.Min.Y+u/2, 1, y-rect.Min.Y-u, line)
	fill(w.Min.X, w.Min.Y, w.Dx(), w.Dy(), chrome)
	if !p.ready || w.Empty() {
		return
	}
	step, height := max(2, u/10), w.Dy()
	if p.canPreview {
		height /= 2
		fill(w.Min.X, w.Min.Y+height, w.Dx(), 1, line)
		fill(w.Min.X, w.Min.Y+height+height/2, w.Dx(), 1, line)
		fill(p.bed.Min.X, w.Min.Y, p.bed.Dx(), height, color.NRGBA{musicColour.R, musicColour.G, musicColour.B, 24})
		fill(p.bed.Min.X, w.Min.Y, step, height, musicColour)
	}
	mid := w.Min.Y + height/2
	fill(w.Min.X, mid, w.Dx(), 1, line)
	bar := func(x, y int, peak float32, colour color.Color) {
		h := min(height/2-1, int(peak*float32(height)/2))
		if h > 0 {
			fill(w.Min.X+x, y-h, min(step-1, w.Dx()-x), 2*h, colour)
		}
	}
	entry := p.clip.VoiceEntry()
	if p.dragging {
		entry = p.entry
	}
	// Read the same post-edit peaks as Edit. While dragging, keep the
	// music and outgoing context fixed and slide only the incoming audio.
	played := waveform{editor: &p.root.editor}
	incoming := p.clipAt + media.Frames(entry, p.clip.Rate, playbackRate)
	offset := p.clipAt + media.Frames(p.clip.VoiceEntry(), p.clip.Rate, playbackRate) - incoming
	_, end := p.root.programme()
	limit := p.root.player.SpeechEnd(end)
	for x := 0; x < w.Dx(); x += step {
		if !p.canPreview {
			from := x * len(p.unplaced) / w.Dx()
			to := min(x+step, w.Dx()) * len(p.unplaced) / w.Dx()
			bar(x, mid, slices.Max(p.unplaced[from:max(from+1, to)]), musicColour)
			continue
		}
		from := p.from + x*(p.to-p.from)/w.Dx()
		to := p.from + min(x+step, w.Dx())*(p.to-p.from)/w.Dx()
		bar(x, mid, played.peak(len(played.player.tracks), from, to), musicColour)
		if offset != 0 && from >= p.clipAt {
			from, to = max(from, incoming)+offset, to+offset
		}
		var speech float32
		for track := range played.player.tracks {
			speech = max(speech, played.peak(track, from, min(to, limit)))
		}
		bar(x, mid+height, speech, syncColour)
	}
	if p.hasCue() {
		x := p.bed.Min.X + media.Frames(entry, p.clip.Frames, p.bed.Dx()-1)
		fill(x, w.Min.Y, p.bed.Max.X-x, w.Dy(), color.NRGBA{syncColour.R, syncColour.G, syncColour.B, 30})
		fill(min(x, w.Max.X-step), w.Min.Y, step, w.Dy(), syncColour)
		fill(min(max(x-u/4, w.Min.X), w.Max.X-u/2), w.Min.Y, u/2, u/4, syncColour)
	}
	if p.canPreview && p.root.mixEnd > 0 && p.root.out >= p.from && p.root.out <= p.to {
		x := min(p.position(p.root.out), w.Max.X-step)
		fill(x, w.Min.Y, step, w.Dy(), ink)
	}
}
