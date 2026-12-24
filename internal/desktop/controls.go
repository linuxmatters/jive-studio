package desktop

import (
	"fmt"
	"image"
	"slices"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/guigui-gui/guigui/basicwidget/basicwidgetdraw"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// A navigator is one row of the arrow group: a chevron at each end, and an icon
// with the count between them.
type navigator struct {
	steps    [2]chevron
	tips     [2]bw.TooltipArea
	count    bw.Text
	countTip bw.TooltipArea
}

func (n *navigator) add(a *guigui.ChildAdder, prev, next, total int, hints [2]string, jump func(int)) {
	a.AddWidget(&n.count)
	a.AddWidget(&n.countTip)
	for i, index := range [2]int{prev, next} {
		s := &n.steps[i]
		a.AddWidget(s)
		a.AddWidget(&n.tips[i])
		n.tips[i].SetText(hints[i])
		s.down, s.act = i == 1, nil
		if index >= 0 && index < total {
			s.act = func() { jump(index) }
		}
	}
}

func (n *navigator) place(l *guigui.ChildLayouter, row image.Rectangle, u int) {
	for i, x := range [2]int{row.Min.X, row.Max.X - 5*u/4} {
		box := image.Rect(x, row.Min.Y, x+5*u/4, row.Max.Y)
		l.LayoutWidget(&n.steps[i], box)
		l.LayoutWidget(&n.tips[i], box)
	}
	row.Min.X += 5 * u / 4
	row.Max.X -= 9 * u / 8
	l.LayoutWidget(&n.countTip, row)
	row.Max.X += u / 3 // The chevron is narrower than its box.
	row.Min.X += 9 * u / 8
	l.LayoutWidget(&n.count, row)
}

// The tooltips give the total, or the position when there is one.
type countTips struct{ total, position i18n.Message }

func (n *navigator) setCount(tips countTips, current, total int) {
	count, tip := fmt.Sprint(total), locale.Say(tips.total, locale.With{"Count": total})
	if current >= 0 && current < total {
		count = fmt.Sprintf("%d/%d", current+1, total)
		tip = locale.Say(tips.position, locale.With{"Position": current + 1, "Total": total})
	}
	scale := 0.92
	switch {
	case len(count) > 7: // 1000 markers or more.
		scale = 0.72
	case len(count) == 7: // 100 or more, with the position.
		scale = 0.84
	}
	label(&n.count, count, theme.ink, scale, false)
	n.countTip.SetText(tip)
}

// A chevron moves to the previous or next place. Without an action it is dim.
type chevron struct {
	guigui.DefaultWidget
	down bool
	act  func()
}

func (v *chevron) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	k.WriteBool(v.down)
	k.WriteBool(v.act != nil)
}

func (v *chevron) HandlePointingInput(_ *guigui.Context, b *guigui.WidgetBounds) guigui.HandleInputResult {
	if v.act == nil || !b.IsHitAtCursor() || !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return guigui.HandleInputResult{}
	}
	v.act()
	return guigui.HandleInputByWidget(v)
}

func (v *chevron) CursorShape(*guigui.Context, *guigui.WidgetBounds) (ebiten.CursorShapeType, bool) {
	return ebiten.CursorShapePointer, v.act != nil
}

func (v *chevron) Draw(c *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	r, q := b.Bounds(), float32(bw.UnitSize(c))/7
	x, y, rise := float32(r.Min.X+r.Max.X)/2, float32(r.Min.Y+r.Max.Y)/2, q/2
	clr := theme.ink
	if v.act == nil {
		clr = theme.line
	}
	if v.down {
		rise = -rise
	}
	var path vector.Path
	path.MoveTo(x-1.3*q, y+rise)
	path.LineTo(x, y-rise)
	path.LineTo(x+1.3*q, y+rise)
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(clr)
	vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: q / 2, LineCap: vector.LineCapRound, LineJoin: vector.LineJoinRound}, op)
}

// drawArrows draws the surface and icons behind the two rows of arrows.
func (r *studio) drawArrows(c *guigui.Context, dst *ebiten.Image) {
	u, g := bw.UnitSize(c), r.arrows
	basicwidgetdraw.DrawRoundedRect(c, dst, g.Inset(-1), theme.line, 2*u/5+1)
	basicwidgetdraw.DrawRoundedRect(c, dst, g, theme.raised, 2*u/5)
	middle := (g.Min.Y + g.Max.Y) / 2
	vector.FillRect(dst, float32(g.Min.X), float32(middle), float32(g.Dx()), 1, theme.line, false)
	size := 5 * u / 8
	for i, glyph := range [2]string{"start", "segment"} {
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(float64(g.Min.X+7*u/4-size/2), float64(middle+(2*i-1)*g.Dy()/4-size/2))
		dst.DrawImage(iconImage(glyph, [2]tone{theme.warning, theme.accent}[i].fill, size), &op)
	}
}

func (r *studio) segmentTools(a *guigui.ChildAdder) {
	var segments []int
	current := -1
	if s := r.session; s != nil && s.Synced() {
		// Go to uses -1 for the opening and project indices for later segments.
		segments = append(segments, -1)
		if start, _ := r.programme(); r.now >= start {
			current = 0
		}
		for _, i := range s.Music.BreakOrder() {
			b := s.Music.Breaks[i]
			if b.Advert {
				continue
			}
			if r.now >= s.OriginFrame+b.Anchor {
				current = len(segments)
			}
			segments = append(segments, i)
		}
	}
	r.segmentNav.add(a, current-1, current+1, len(segments), [2]string{locale.Say(i18n.Message{ID: "previous-segment", Other: "Previous segment"}), locale.Say(i18n.Message{ID: "next-segment", Other: "Next segment"})}, func(index int) {
		r.jumpMusic(segments[index])
	})
	r.segmentNav.setCount(countTips{
		i18n.Message{
			ID:    "segments",
			One:   "{{.Count}} segment",
			Other: "{{.Count}} segments",
		},
		i18n.Message{
			ID:    "segment-position",
			Other: "Segment {{.Position}} of {{.Total}}",
		},
	}, current, len(segments))
}

func exactClock(ms int64) string {
	return fmt.Sprintf("%02d:%02d.%03d", ms/60000, ms/1000%60, ms%1000)
}

func (r *studio) sessionTools(a *guigui.ChildAdder) {
	s := r.session
	begin, finish := r.mixBounds()
	inProgramme := s.Synced() && r.out >= begin && r.out <= finish
	elapsed := locale.Say(sourceTimeText, locale.With{"Time": clock(r.now)})
	detail := locale.Say(sourceTimeText, locale.With{"Time": exactClock(sampleMS(r.now))})
	var styles bw.TextStyles
	if inProgramme {
		current := clock(r.out - begin)
		elapsed = current + "  /  " + clock(finish-begin)
		styles.SetColorInRange(len(current), len(elapsed), theme.subtle)
		detail += "\n" + locale.Say(i18n.Message{
			ID:          "mix-time",
			Description: "The time in the finished episode.",
			Other:       "Mix {{.Time}}  /  {{.Length}}",
		}, locale.With{"Time": exactClock(sampleMS(r.out - begin)), "Length": exactClock(sampleMS(finish - begin))})
	}
	label(&r.elapsed, elapsed, theme.ink, 1, true)
	r.elapsed.SetOverrideStyles(&styles, false)
	a.AddWidget(&r.elapsedTip)
	r.elapsedTip.SetText(detail)

	hint, colour := "", theme.subtle
	blockedTimecode := !s.Synced() && r.points.popup.IsOpen() && r.points.target.kind == turnTimecode
	switch {
	case r.cueDrag:
		at := r.now - s.Tracks[r.selectedTrack].PaddingFrames
		hint = locale.Say(i18n.Message{
			ID:          "release-to-move-sync",
			Description: "Release the mouse button. Name is a presenter.",
			Other:       "Release to move sync on {{.Name}} to {{.Time}}",
		}, locale.With{"Name": r.presenters[r.selectedTrack], "Time": exactClock(sampleMS(at))})
	case !s.Synced():
		var missing []string
		untimed := false
		for i, cue := range s.CueFrames {
			if cue != nil {
				continue
			}
			name := r.presenters[i]
			if !slices.ContainsFunc(r.turns, func(t turn) bool { return t.Speaker == i }) {
				name = locale.Say(i18n.Message{
					ID:          "no-timed-words",
					Description: "Name is a presenter.",
					Other:       "{{.Name}} (no timed words)",
				}, locale.With{"Name": name})
				untimed = true
			}
			missing = append(missing, name)
		}
		hint, colour = locale.Say(i18n.Message{
			ID:          "sync-needed",
			Description: "Names is a list of presenters.",
			Other:       "Sync needed: {{.Names}}",
		}, locale.With{"Names": locale.List(missing)}), theme.warning.text
		if untimed || blockedTimecode {
			hint = facts(hint, locale.Say(i18n.Message{ID: "timecode-commands-need-sync", Other: "Timecode commands need sync"}))
		} else {
			hint = facts(hint, locale.Say(i18n.Message{
				ID:    "right-click-the-same-spoken-cue-on-each",
				Other: "Right-click the same spoken cue on each microphone",
			}))
		}
	case r.from != r.to || r.window.start < r.window.end:
		if selection, _, canCut, _ := r.selectedAudio(); canCut {
			hint = locale.Say(i18n.Message{ID: "seconds-selected", Other: "{{.Seconds}} s selected"}, locale.With{"Seconds": locale.Decimal(float64(r.duration(selection))/playbackRate, 2)})
			if risk := r.atRisk(selection); risk != "" {
				hint = facts(hint, locale.Say(cutAlsoRemovesText, locale.With{"Names": risk}))
				colour = theme.warning.text
			}
		} else {
			hint = facts(locale.Say(i18n.Message{ID: "already-cut", Other: "Already cut"}), locale.Say(i18n.Message{ID: "use-restore-beside-the-cut", Other: "Use Restore beside the cut"}))
		}
	case r.syncUnlocked && r.syncLockable():
		hint, colour = facts(locale.Say(i18n.Message{ID: "sync-unlocked", Other: "Sync unlocked"}), locale.Say(i18n.Message{
			ID:    "moving-it-moves-every-edit-to-other-words",
			Other: "Moving it moves every edit to other words",
		})), theme.warning.text
	case !inProgramme:
		hint = locale.Say(i18n.Message{
			ID:          "outside-programme",
			Description: "Before the start or after the end of the episode.",
			Other:       "Outside programme",
		})
	}
	if r.unplaced > 0 {
		hint = facts(hint, locale.Say(i18n.Message{
			ID:          "untimed-words",
			Description: "Words without a time in the recording.",
			Other:       "Untimed words: {{.Count}}",
		}, locale.With{"Count": r.unplaced}))
	}
	switch {
	case r.notice != "" && !blockedTimecode:
		hint, colour = r.notice, theme.warning.text
	case r.musicIssue != "":
		hint, colour = r.musicIssue, theme.warning.text
	case s.Synced() && r.from == r.to && !r.cueDrag:
		if issue := r.correctionIssue(); issue != "" {
			hint, colour = issue, theme.warning.text
		}
	}
	if r.notice != "" || r.musicIssue != "" || !s.Synced() {
		a.AddWidget(&r.messageTip)
		r.messageTip.SetText(hint)
	}
	label(&r.hint, hint, colour, 1, false)
	r.hint.SetHorizontalAlign(bw.HorizontalAlignStart)
	r.hint.SetEllipsisString("…")
}

func (e *editor) jumpToCue(track int) {
	at := e.cueSample(track)
	if at < 0 {
		at = e.player.Position()
	}
	e.selectTime(at, at, track)
	for i, m := range e.markers {
		if m.kind == review.SyncMarker {
			e.reviewIndex = i
			break
		}
	}
}
