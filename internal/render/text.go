package render

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/review"
)

// Document uses the master's timeline. Warnings identify gaps to review
// without putting editorial notes or excluded speech in the published file.
func Document(s *review.Session, mix Arrangement, rate int, suffix string) ([]byte, string, error) {
	switch suffix {
	case ".chapters.json":
		list, err := Chapters(s, mix, rate)
		if err != nil {
			return nil, "", err
		}
		if len(list) == 0 {
			return nil, "", errors.New("name a chapter in Running order first")
		}
		data, err := json.MarshalIndent(map[string]any{"version": "1.2.0", "chapters": list}, "", "  ")
		return data, "", err
	case ".md", ".vtt":
		cues, warning := transcript(s, mix, rate, suffix == ".vtt")
		if suffix == ".vtt" {
			return webVTT(cues, rate, false), warning, nil
		}
		var out strings.Builder
		md := strings.NewReplacer("\\", "\\\\", "*", "\\*", "_", "\\_", "[", "\\[", "]", "\\]", "<", "&lt;", ">", "&gt;", "&", "&amp;", "`", "\\`")
		for _, c := range cues {
			fmt.Fprintf(&out, "**%s:** %s\n\n", md.Replace(c.name), md.Replace(c.text))
		}
		return []byte(out.String()), warning, nil
	default:
		return nil, "", fmt.Errorf("unknown document format: %s", suffix)
	}
}

type caption struct {
	start, end int
	name, text string
}

func stamp(ms int) string {
	return fmt.Sprintf("%02d:%02d:%02d.%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
}

func transcript(s *review.Session, mix Arrangement, rate int, timed bool) ([]caption, string) {
	corrections := review.CorrectionIndex(s.Corrections)
	var cues []caption
	var untimed int
	var partial, adverts []string
	for speaker, t := range s.Tracks {
		name := strings.Join(strings.Fields(t.Name), " ")
		at := func(ms int64) int {
			return media.Frames(t.PaddingFrames+review.Frame(ms), review.PlaybackRate, rate)
		}
		var prev *caption
		var shift, width int
		var sentenceEnd bool
		for i, word := range t.Words {
			if word.StartMS == nil || word.EndMS == nil || *word.EndMS <= *word.StartMS {
				untimed++
				prev = nil
				continue
			}
			first, last := *word.StartMS, *word.EndMS
			text := word.Text
			lastWord := i
			if c, ok := corrections[[2]int{speaker, i}]; ok {
				if i != c.Word {
					continue
				}
				text = c.Text
				first, last = c.RangeMS(t)
				lastWord = c.End() - 1
			}
			start, end := at(first), at(last)
			out, audible, whole := mix.Speech(start, end, speaker)
			if !whole {
				if audible {
					partial = append(partial, name+" "+stamp(media.Frames(out, rate, 1000)))
				}
				prev = nil
				continue
			}
			text = strings.Join(strings.Fields(text), " ")
			// Spelling, punctuation and insertions must not move the next
			// caption. Group by the original words, then display the edit.
			size, ending := utf8.RuneCountInString(text), text
			if timed {
				size = lastWord - i // spaces between the original words
				for _, source := range t.Words[i : lastWord+1] {
					size += utf8.RuneCountInString(source.Text)
				}
				ending = t.Words[lastWord].Text
			}
			stop := strings.HasSuffix(ending, ".") || strings.HasSuffix(ending, "?") || strings.HasSuffix(ending, "!")
			until := out + end - start
			if prev != nil && !sentenceEnd && out-start == shift && out >= prev.start && out-prev.end < 3*rate/4 {
				if !timed || until-prev.start <= 6*rate && width+size < 80 {
					prev.text += " " + text
					prev.end = max(prev.end, until)
					width, sentenceEnd = width+1+size, stop
					continue
				}
			}
			cues = append(cues, caption{out, until, name, text})
			width, sentenceEnd = size, stop
			prev, shift = &cues[len(cues)-1], out-start
		}
	}
	slices.SortStableFunc(cues, func(a, b caption) int { return cmp.Compare(a.start, b.start) })
	for _, p := range mix.Clips {
		if p.Break >= 0 && s.Music.Breaks[p.Break].Advert {
			adverts = append(adverts, stamp(media.Frames(p.Output, rate, 1000)))
		}
	}
	var warnings []string
	if len(cues) == 0 {
		warnings = append(warnings, "No timed speech in the finished programme")
	}
	if untimed > 0 {
		warnings = append(warnings, fmt.Sprintf("Untimed words omitted: %d", untimed))
	}
	if len(partial) > 0 {
		warnings = append(warnings, "Split words or phrases omitted: "+strings.Join(partial, ", "))
	}
	if len(adverts) > 0 {
		warnings = append(warnings, "Adverts without captions: "+strings.Join(adverts, ", "))
	}
	return cues, strings.Join(warnings, ". ")
}

func webVTT(cues []caption, rate int, mp4 bool) []byte {
	var out strings.Builder
	out.WriteString("WEBVTT\n\n")
	escape := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	write := func(start, end int, active []caption) {
		from, to := media.Frames(start, rate, 1000), media.Frames(end, rate, 1000)
		if from >= to {
			return
		}
		fmt.Fprintf(&out, "%s --> %s\n", stamp(from), stamp(to))
		for _, c := range active {
			fmt.Fprintf(&out, "%s: %s\n", escape.Replace(c.name), escape.Replace(c.text))
		}
		out.WriteByte('\n')
	}
	if !mp4 {
		for i, c := range cues {
			write(c.start, c.end, cues[i:i+1])
		}
		return []byte(out.String())
	}
	// mov_text ends the current subtitle when the next one starts.
	// At every cue edge, show all the speakers still talking together.
	var active []caption
	var at int
	for len(cues) > 0 || len(active) > 0 {
		if len(active) == 0 {
			at = cues[0].start
		}
		for len(cues) > 0 && cues[0].start == at {
			active = append(active, cues[0])
			cues = cues[1:]
		}
		next := active[0].end
		if len(cues) > 0 {
			next = min(next, cues[0].start)
		}
		for _, c := range active {
			next = min(next, c.end)
		}
		write(at, next, active)
		at = next
		active = slices.DeleteFunc(active, func(c caption) bool { return c.end <= at })
	}
	return []byte(out.String())
}

// Chapter links a named mix position in seconds to its marker in Order.
type Chapter struct {
	Start       float64 `json:"startTime"`
	Title       string  `json:"title"`
	Break       int     `json:"-"` // -1 for the opening segment.
	afterAdvert bool
}

// Chapters uses the same finished timeline for inspection, embeds and feed JSON.
func Chapters(s *review.Session, mix Arrangement, rate int) ([]Chapter, error) {
	m := s.Music
	var list []Chapter
	var issues []error
	if title := strings.Join(strings.Fields(m.OpeningTitle), " "); title != "" {
		list = append(list, Chapter{Title: title, Break: -1})
	}
	for _, i := range m.BreakOrder() {
		b := m.Breaks[i]
		title := strings.Join(strings.Fields(b.Title), " ")
		if b.Advert || title == "" {
			continue
		}
		at := media.Frames(s.OriginFrame+b.Anchor, review.PlaybackRate, rate)
		speakers := mix.speakersAt(at)
		if !b.MatchesWord(s) || len(speakers) == 0 || b.Track > 0 && !slices.Contains(speakers, b.Track-1) {
			issues = append(issues, fmt.Errorf("%s: move the marker or restore its incoming passage", m.BreakLabel(i)))
			continue
		}
		start := mix.output(at)
		shared := false
		for _, p := range mix.Clips {
			if p.Anchor == at && p.Break >= 0 && m.Breaks[p.Break].Advert {
				shared = true
			}
			if p.Break == i {
				start = p.Output
				break
			}
		}
		seconds := float64(start) / float64(rate)
		if len(list) > 0 && seconds <= list[len(list)-1].Start {
			issues = append(issues, fmt.Errorf("%s: move the chapter after the previous start", m.BreakLabel(i)))
			continue
		}
		list = append(list, Chapter{seconds, title, i, shared})
	}
	if len(issues) > 0 {
		return nil, errors.Join(issues...)
	}
	return list, nil
}

// Timestamps produces description text, never an extra file on disk.
func Timestamps(ctx context.Context, s *review.Session) ([]byte, string, error) {
	m, err := master(ctx, s, nil)
	if err != nil {
		return nil, "", err
	}
	list, err := Chapters(s, m.arrangement, m.rate)
	if err != nil {
		return nil, "", err
	}
	if len(list) == 0 {
		return nil, "", errors.New("name a chapter in Running order first")
	}
	for i, c := range list {
		if c.afterAdvert {
			// A whole-second video link must not start inside the advert.
			list[i].Start = math.Ceil(c.Start)
		}
	}
	var out strings.Builder
	invalid := len(list) < 3 || int(list[0].Start) != 0
	for i, c := range list {
		sec := int(c.Start)
		end := m.arrangement.Frames / m.rate
		if i+1 < len(list) {
			end = int(list[i+1].Start)
		}
		invalid = invalid || end-sec < 10
		if sec >= 3600 {
			fmt.Fprintf(&out, "%d:", sec/3600)
		}
		fmt.Fprintf(&out, "%02d:%02d %s\n", sec/60%60, sec%60, c.Title)
	}
	var warning string
	if invalid {
		warning = "YouTube needs 3 or more chapters from 00:00, each at least 10 seconds."
	}
	return []byte(out.String()), warning, nil
}
