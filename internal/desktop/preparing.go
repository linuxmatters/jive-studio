package desktop

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/linuxmatters/jive-studio/internal/language"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/transcription"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

const heardFor = 2500 * time.Millisecond // Long enough to read one phrase.

// preparing draws the progress of an import: a row for each recording, the
// time that remains and some of the words that Studio heard.
type preparing struct {
	now     review.Progress
	last    time.Time
	rows    []preparingRow
	parts   int
	step    time.Time     // When the newest part arrived.
	work    time.Duration // The time for the parts so far, without rare long waits.
	finish  time.Time     // The estimated end of transcription.
	speaker int
	heard   string
	since   time.Time // When the phrase appeared.
}

type preparingRow struct {
	bars        []float64 // Heights from 0 to 1, for the width that Draw last used.
	grown, done float64   // Eased towards the latest report.
}

func (v *preparing) update(p review.Progress) {
	now := time.Now()
	ease := 1 - math.Exp(-6*now.Sub(v.last).Seconds())
	if p.Started != v.now.Started {
		v.parts, v.step, v.work, v.finish = 0, p.Started, 0, time.Time{}
	}
	if fraction := p.Fraction(); fraction > v.now.Fraction() {
		wait := now.Sub(v.step)
		if v.parts > 0 {
			// The recogniser can need 30 times longer for one quiet part.
			wait = min(wait, 3*v.work/time.Duration(v.parts))
		}
		v.parts, v.step, v.work = v.parts+1, now, v.work+wait
		if v.parts >= 5 {
			v.finish = now.Add(time.Duration(float64(v.work) * (1 - fraction) / fraction))
		}
	}
	v.last, v.now = now, p
	if len(v.rows) != len(p.Tracks) {
		v.rows = make([]preparingRow, len(p.Tracks))
	}
	for i, t := range p.Tracks {
		row := &v.rows[i]
		row.done += (t.Done - row.done) * ease
		if len(t.Levels) != 0 {
			row.grown += (1 - row.grown) * ease
		}
		if t.Done > 0 && t.Done < 1 && t.Heard != "" && now.Sub(v.since) > heardFor {
			v.speaker, v.heard, v.since = i, longestSentence(p.Language, t.Heard), now
		}
	}
}

// longestSentence picks the longest sentence that fits on one line.
func longestSentence(code, heard string) string {
	const limit = 64
	var best string
	for _, sentence := range language.Sentences(code, heard) {
		if n := language.Width(sentence); n <= limit && n > language.Width(best) {
			best = sentence
		}
	}
	if best == "" {
		best = heard
		if language.Width(heard) > limit {
			// A line holds half as many Chinese, Japanese or Korean characters.
			best = shorten(heard, limit*utf8.RuneCountInString(heard)/language.Width(heard))
			if language.Spaced(code) {
				best = best[:max(0, strings.LastIndexByte(best, ' '))] + "…"
			}
		}
	}
	return best
}

func shorten(s string, limit int) string {
	r := []rune(s)
	if len(r) <= limit {
		return s
	}
	return strings.TrimSpace(string(r[:limit-1])) + "…"
}

const preparingEditor transcription.Stage = "editor"

func stageText(s transcription.Stage) string {
	switch s {
	case review.CheckingRecordings:
		return locale.Say(checkingRecordingsText)
	case review.LoadingReview:
		return locale.Say(i18n.Message{ID: "loading-saved-review", Other: "Loading saved review"})
	case review.PreparingWaveforms:
		return locale.Say(i18n.Message{ID: "preparing-waveforms", Other: "Preparing waveforms"})
	case review.StoringAudio:
		return locale.Say(i18n.Message{ID: "storing-the-audio", Other: "Storing the audio"})
	case transcription.CheckingModel:
		return locale.Say(checkingTheModelText)
	case transcription.LoadingModel:
		return locale.Say(i18n.Message{ID: "loading-the-model", Other: "Loading the model"})
	case transcription.Transcribing:
		return locale.Say(i18n.Message{
			ID:          "transcribing",
			Description: "Studio is turning the speech into text.",
			Other:       "Transcribing",
		})
	case preparingEditor:
		return locale.Say(i18n.Message{ID: "preparing-the-editor", Other: "Preparing the editor"})
	}
	return ""
}

func (v *preparing) rowHeight(u int) int { return min(9*u/4, 8*u/max(1, len(v.now.Tracks))) }

func (v *preparing) height(u int) int { return len(v.now.Tracks)*v.rowHeight(u) + 7*u/2 }

func (v *preparing) draw(c liveCanvas, r image.Rectangle, ticks int) {
	u := c.u
	y := r.Min.Y + u/2
	transcribing := v.now.Stage == transcription.Transcribing
	x := r.Min.X + c.write(stageText(v.now.Stage), r.Min.X, y, 1, theme.ink, text.AlignStart)
	if v.now.Fallback {
		x += c.write("   ·   ", x, y, 1, theme.warning.text, text.AlignStart)
		c.write(locale.Say(i18n.Message{
			ID:    "acceleration-failed-using-the-processor",
			Other: "Acceleration failed, using the processor",
		}), x, y, 1, theme.warning.text, text.AlignStart)
	}
	if transcribing && !v.finish.IsZero() {
		left := int(max(0, time.Until(v.finish)).Round(time.Second) / time.Second)
		c.write(locale.Say(i18n.Message{
			ID:    "time-left",
			Other: "About {{.Time}} left",
		}, locale.With{"Time": fmt.Sprintf("%d:%02d", left/60, left%60)}), r.Max.X, y, 1, theme.subtle, text.AlignEnd)
	}
	var fraction, total float64
	for i, t := range v.now.Tracks {
		fraction += v.rows[i].done * float64(len(t.Levels))
		total += float64(len(t.Levels))
	}
	bar := image.Rect(r.Min.X, y+3*u/4, r.Max.X, y+5*u/4)
	c.progress(bar, fraction/max(1, total), transcribing, float64(ticks)/60)

	names := 0
	for _, t := range v.now.Tracks {
		names = max(names, c.width(shorten(t.Name, 16)))
	}
	left, right := r.Min.X+names+u/2, r.Max.X-2*u
	y = bar.Max.Y + u/2
	for i, t := range v.now.Tracks {
		row, tone, h := &v.rows[i], theme.presenter(i), v.rowHeight(u)
		middle := y + h/2
		c.write(shorten(t.Name, 16), r.Min.X, middle, 1, tone.text, text.AlignStart)
		if t.Done > 0 {
			c.write(fmt.Sprintf("%d%%", int(100*t.Done)), r.Max.X, middle, 1, theme.subtle, text.AlignEnd)
		}
		row.draw(c, image.Rect(left, y+u/8, right, y+h-u/8), t.Levels, tone)
		active := transcribing && t.Done < 1 && (i == 0 || v.now.Tracks[i-1].Done == 1)
		if active {
			// A slow processor needs many seconds for each part. Show that it works.
			pulse := 0.6 + 0.4*math.Sin(float64(ticks)/12)
			x := left + int(row.done*float64(right-left))
			vector.FillRect(c.dst, float32(x), float32(y+u/8), float32(max(2, u/12)), float32(h-u/4), blend(theme.chrome, theme.ink, pulse), false)
		}
		y += h
	}
	if transcribing && v.heard != "" {
		name := shorten(v.now.Tracks[v.speaker].Name, 16) + ":  "
		words := "“" + v.heard + "”"
		seen := min(1, time.Since(v.since).Seconds()*4)
		wide := c.width(name)
		x := (r.Min.X + r.Max.X - wide - c.width(words)) / 2
		c.write(name, x, y+3*u/4, 1, blend(theme.chrome, theme.presenter(v.speaker).text, seen), text.AlignStart)
		c.write(words, x+wide, y+3*u/4, 1, blend(theme.chrome, theme.ink, seen), text.AlignStart)
	}
}

func (row *preparingRow) draw(c liveCanvas, r image.Rectangle, levels []float64, tone tone) {
	step := max(3, c.u/7)
	n := r.Dx() / step
	if n <= 0 {
		return
	}
	if len(row.bars) != n && len(levels) >= n {
		row.bars = loudness(levels, n)
	}
	middle := float64(r.Min.Y+r.Max.Y) / 2
	bar := func(x, width, height float64, clr color.RGBA) {
		vector.FillRect(c.dst, float32(x), float32(middle-height/2), float32(width), float32(height), clr, false)
	}
	edge, wait := row.done*float64(r.Dx()), blend(theme.chrome, tone.fill, 0.35)
	if len(row.bars) == 0 {
		bar(float64(r.Min.X), float64(r.Dx()), 1, theme.line)
	}
	for i, v := range row.bars {
		x, width := float64(r.Min.X+i*step), float64(step-1)
		height := max(2, v*row.grown*float64(r.Dy()))
		bar(x, width, height, wait)
		if filled := min(width, edge-float64(i*step)); filled > 0 {
			bar(x, filled, height, tone.fill)
		}
	}
}

// loudness reduces the levels to n bars. The loudest bar has a height of 1.
func loudness(levels []float64, n int) []float64 {
	bars := make([]float64, n)
	var peak float64
	for i := range bars {
		from, to := i*len(levels)/n, (i+1)*len(levels)/n
		for _, db := range levels[from:to] {
			bars[i] += math.Pow(10, db/10)
		}
		bars[i] = math.Sqrt(bars[i] / float64(to-from))
		peak = max(peak, bars[i])
	}
	for i := range bars {
		bars[i] /= max(peak, 1e-6)
	}
	return bars
}
