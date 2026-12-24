package desktop

import (
	"strings"

	"github.com/guigui-gui/guigui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// Why a passage is not in the programme.
type foldReason int

const (
	preambleFold foldReason = iota
	cutFold
	endingFold
)

type passageFold struct {
	rows, samples span
	reason        foldReason
	closed        bool
}

// Gaps between retained source passages are shared cuts. Mutes and music
// change the speakers or the output clock, never these source intervals.
func (e *editor) excludedPassages() []passageFold {
	if e.session == nil || !e.session.Synced() {
		return nil
	}
	var folds []passageFold
	i := 0
	add := func(start, end int, reason foldReason) {
		if end <= start {
			return
		}
		for i < len(e.turns) && e.turns[i].start() < start {
			i++
		}
		first, speech := i, 0
		flush := func() {
			if speech >= 2 {
				folds = append(folds, passageFold{rows: span{first, i}, samples: span{start, end}, reason: reason})
			}
			first, speech = i+1, 0
		}
		for ; i < len(e.turns) && e.turns[i].start() < end; i++ {
			t := e.turns[i]
			// A partial turn breaks the run, even when another microphone
			// starts later and finishes before the excluded interval ends.
			whole := true
			for _, w := range t.Words {
				whole = whole && w.Start >= start && w.End <= end
			}
			if !whole {
				flush()
			} else if t.Speaker >= 0 {
				speech++
			}
		}
		flush()
	}
	lo, hi := e.programme()
	add(0, lo, preambleFold)
	previous := lo
	for _, part := range e.player.parts {
		add(previous, min(part.Start, hi), cutFold)
		previous = max(previous, part.End)
	}
	add(hi, e.length, endingFold)
	return folds
}

// Only the native text widget uses projected offsets. The document, edit
// history, selection and row widgets keep their original indices.
type transcriptView struct {
	session       *review.Session
	folds         []passageFold
	source, value string
	hidden        []span // Source byte ranges, each replaced by one space.
	padding       int
	centre        bool
}

func (r *studio) openTranscript() {
	r.page.view = transcriptView{session: r.session, folds: r.excludedPassages()}
	for i := range r.page.view.folds {
		r.page.view.folds[i].closed = true
	}
	for i, m := range r.markers {
		if m.kind == review.SyncMarker {
			r.seekMarker(i)
			break
		}
	}
	r.reveal = false // Initial positioning is not a jump into hidden speech.
}

func (p *transcript) projectText() {
	v := &p.view
	if v.session != p.session {
		next := p.excludedPassages()
		for i, f := range next {
			for _, old := range v.folds {
				if old.rows == f.rows && old.samples == f.samples && old.reason == f.reason {
					next[i].closed = old.closed
					break
				}
			}
		}
		v.session, v.folds, v.source = p.session, next, ""
	}
	if v.source == p.text {
		return
	}
	v.source, v.value = p.text, p.text
	v.hidden = v.hidden[:0]
	var text strings.Builder
	at := 0
	for _, f := range v.folds {
		if !f.closed {
			continue
		}
		s := span{p.rowStart(f.rows.start), p.rowEnd(f.rows.end - 1)}
		v.hidden = append(v.hidden, s)
		text.WriteString(p.text[at:s.start])
		text.WriteByte(' ')
		at = s.end
	}
	if len(v.hidden) > 0 {
		text.WriteString(p.text[at:])
		v.value = text.String()
	} else {
		v.padding = 0
	}
}

func (p *transcript) foldAt(i int) *passageFold {
	for j, f := range p.view.folds {
		if i >= f.rows.start && i < f.rows.end {
			return &p.view.folds[j]
		}
	}
	return nil
}

func (p *transcript) folded(i int) bool {
	f := p.foldAt(i)
	return f != nil && f.closed
}

func (p *transcript) visibleByte(pos int) int {
	removed := 0
	for _, s := range p.view.hidden {
		if pos < s.end {
			return min(pos, s.start) - removed
		}
		removed += s.end - s.start - 1
	}
	return pos - removed
}

func (p *transcript) visibleSpan(s span) span {
	return span{p.visibleByte(s.start), p.visibleByte(s.end)}
}

func (p *transcript) sourceSelection(a, b int) (int, int) {
	if len(p.view.hidden) == 0 {
		return a, b
	}
	// Several hidden words share one display position. Reading back an
	// unchanged native selection must not snap it to the first hidden word.
	old, next := p.visibleSpan(span{p.from, p.to}), span{a, b}
	if next == old {
		return p.from, p.to
	}
	for _, s := range p.view.hidden {
		if a > s.start {
			a += s.end - s.start - 1
		}
		if b > s.start {
			b += s.end - s.start - 1
		}
	}
	// Preserve the stationary endpoint of a range as it grows or shrinks.
	// A new caret and Select All both replace the previous anchor.
	if a != b && (a != 0 || b != len(p.text)) {
		if next.start == old.start {
			a = p.from
		}
		if next.end == old.end {
			b = p.to
		}
	}
	return a, b
}

// Reinsert only the line being corrected. A native edit that also replaces
// a fold must never change an unseen word.
func (p *transcript) correctVisible(value string, a, b int) {
	if len(p.view.hidden) != 0 {
		i := p.textRow()
		line := span{p.rowStart(i), p.rowEnd(i)}
		v := p.visibleSpan(line)
		start, end := p.view.value[:v.start], p.view.value[v.end:]
		if p.folded(i) || len(value) < len(start)+len(end) || !strings.HasPrefix(value, start) || !strings.HasSuffix(value, end) {
			p.resetText = true
			return
		}
		value = p.text[:line.start] + value[len(start):len(value)-len(end)] + p.text[line.end:]
		offset := line.start - v.start
		a, b = a+offset, b+offset
	}
	p.correct(value, a, b)
}

func (f passageFold) caption() string {
	reason := [...]string{preambleFold: locale.Say(i18n.Message{
		ID:          "fold-preamble",
		Description: "The heading of the closed part of the transcript before the start of the episode.",
		Other:       "Preamble",
	}), cutFold: locale.Say(i18n.Message{
		ID:          "fold-cut",
		Description: "A noun. The heading of a closed part of the transcript that is cut from the episode.",
		Other:       "Cut",
	}), endingFold: locale.Say(i18n.Message{
		ID:          "fold-ending",
		Description: "The heading of the closed part of the transcript after the end of the episode.",
		Other:       "Ending",
	})}[f.reason]
	seconds := (f.samples.end - f.samples.start + playbackRate/2) / playbackRate
	if seconds < 60 {
		return locale.Say(i18n.Message{
			ID:          "fold-seconds",
			Description: "Part is Preamble, Cut or Ending.",
			Other:       "{{.Part}} · {{.Seconds}} s",
		}, locale.With{"Part": reason, "Seconds": locale.Decimal(float64(f.samples.end-f.samples.start)/playbackRate, 2)})
	}
	return locale.Say(i18n.Message{
		ID:          "fold-minutes",
		Description: "Part is Preamble, Cut or Ending.",
		Other:       "{{.Part}} · {{.Minutes}}m {{.Seconds}}s",
	}, locale.With{"Part": reason, "Minutes": seconds / 60, "Seconds": seconds % 60})
}

type foldButton struct {
	guigui.DefaultWidget
	toggle func()
}

func (b *foldButton) HandlePointingInput(_ *guigui.Context, bounds *guigui.WidgetBounds) guigui.HandleInputResult {
	if bounds.IsHitAtCursor() && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		b.toggle()
		return guigui.HandleInputByWidget(b)
	}
	return guigui.HandleInputResult{}
}

func (b *foldButton) CursorShape(_ *guigui.Context, bounds *guigui.WidgetBounds) (ebiten.CursorShapeType, bool) {
	return ebiten.CursorShapePointer, bounds.IsHitAtCursor()
}

func (p *transcript) disclosure(a *guigui.ChildAdder, r *row, f *passageFold) {
	tip := i18n.Message{
		ID:          "fold",
		Description: "The action that closes a part of the transcript.",
		Other:       "Fold {{.Part}}",
	}
	if f.closed {
		tip = i18n.Message{
			ID:          "expand",
			Description: "The action that opens a closed part of the transcript.",
			Other:       "Expand {{.Part}}",
		}
		a.AddWidget(&r.caption)
		clr := theme.subtle
		if p.from != p.to && p.from < p.rowEnd(f.rows.end-1) && p.to > p.rowStart(f.rows.start) {
			clr = theme.sync.text
		}
		label(&r.caption, f.caption(), clr, 1, true)
	}
	a.AddWidget(&r.disclosure)
	a.AddWidget(&r.foldTip)
	r.foldTip.SetText(locale.Say(tip, locale.With{"Part": f.caption()}))
	r.disclosure.toggle = func() {
		p.toggleFold(f)
		// Leave room below a folded ending so the panel cannot clamp
		// its scroll offset and pull the disclosure away from the pointer.
		if f.closed {
			removed := p.rows.At(f.rows.end-1).bounds.Max.Y - r.bounds.Min.Y - p.lineHeight(p.unit)
			p.view.padding = max(0, p.visible.Max.Y-p.textBounds.Max.Y-p.unit/3+removed)
		}
	}
}

func (p *transcript) toggleFold(f *passageFold) {
	f.closed = !f.closed
	p.view.source = ""
	p.view.padding = 0
}

// The transcript font does not contain disclosure glyphs.
func (f passageFold) drawTriangle(dst *ebiten.Image, x, y, size int) {
	midX, midY, d := float32(x), float32(y), float32(size)/5
	var triangle vector.Path
	triangle.MoveTo(midX-d, midY-d)
	if f.closed {
		triangle.LineTo(midX+d, midY)
		triangle.LineTo(midX-d, midY+d)
	} else {
		triangle.LineTo(midX+d, midY-d)
		triangle.LineTo(midX, midY+d)
	}
	op := vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(theme.subtle)
	vector.FillPath(dst, &triangle, nil, &op)
}
