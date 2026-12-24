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

	"github.com/linuxmatters/jive-studio/internal/language"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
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
			return nil, "", locale.Error(i18n.Message{
				ID:    "name-a-chapter-in-running-order-first",
				Other: "name a chapter in Running order first",
			})
		}
		data, err := json.MarshalIndent(map[string]any{"version": "1.2.0", "chapters": list}, "", "  ")
		return data, "", err
	case ".md", ".vtt":
		cues, warning := transcript(s, mix, rate, suffix == ".vtt")
		if suffix == ".vtt" {
			return webVTT(cues, rate), warning, nil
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

func transcript(s *review.Session, mix Arrangement, rate int, timed bool) ([]caption, string) {
	corrections, code := review.CorrectionIndex(s.Corrections), s.Language()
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
					partial = append(partial, name+" "+media.Stamp(media.Frames(out, rate, 1000)))
				}
				prev = nil
				continue
			}
			text = strings.Join(strings.Fields(text), " ")
			// Spelling, punctuation and insertions must not move the next
			// caption. Group by the original words, then display the edit.
			size, ending := language.Width(text), text
			if timed {
				words := make([]string, 0, lastWord+1-i)
				for _, source := range t.Words[i : lastWord+1] {
					words = append(words, source.Text)
				}
				size, ending = language.Width(language.Join(code, words)), t.Words[lastWord].Text
			}
			stop := language.Ends(code, ending)
			until := out + end - start
			if prev != nil && !sentenceEnd && out-start == shift && out >= prev.start && out-prev.end < 3*rate/4 {
				if !timed || until-prev.start <= 6*rate && width+size < 80 {
					gap := language.Gap(code, prev.text, text)
					prev.text += gap + text
					prev.end = max(prev.end, until)
					width, sentenceEnd = width+len(gap)+size, stop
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
			adverts = append(adverts, media.Stamp(media.Frames(p.Output, rate, 1000)))
		}
	}
	var warnings []string
	if len(cues) == 0 {
		warnings = append(warnings, locale.Say(i18n.Message{
			ID:    "no-timed-speech-in-the-finished-programme",
			Other: "No timed speech in the finished programme",
		}))
	}
	if untimed > 0 {
		warnings = append(warnings, locale.Say(i18n.Message{ID: "untimed-words-omitted", Other: "Untimed words omitted: {{.Count}}"}, locale.With{"Count": untimed}))
	}
	if len(partial) > 0 {
		warnings = append(warnings, locale.Say(i18n.Message{
			ID:          "split-words-omitted",
			Description: "A cut goes through these words.",
			Other:       "Split words or phrases omitted: {{.Words}}",
		}, locale.With{"Words": locale.List(partial)}))
	}
	if len(adverts) > 0 {
		warnings = append(warnings, locale.Say(i18n.Message{
			ID:    "adverts-without-captions",
			Other: "Adverts without captions: {{.Times}}",
		}, locale.With{"Times": locale.List(adverts)}))
	}
	return cues, locale.Sentences(warnings)
}

func webVTT(cues []caption, rate int) []byte {
	var out strings.Builder
	out.WriteString("WEBVTT\n\n")
	escape := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	for _, c := range cues {
		from, to := media.Frames(c.start, rate, 1000), media.Frames(c.end, rate, 1000)
		if from >= to {
			continue
		}
		fmt.Fprintf(&out, "%s --> %s\n%s: %s\n\n", media.Stamp(from), media.Stamp(to), escape.Replace(c.name), escape.Replace(c.text))
	}
	return []byte(out.String())
}

func movieCaptions(cues []caption, rate int) []media.Interval {
	// mov_text ends the current subtitle when the next one starts.
	// At every cue edge, show all the speakers still talking together.
	var intervals []media.Interval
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
		from, to := media.Frames(at, rate, 1000), media.Frames(next, rate, 1000)
		if from < to {
			lines := make([]string, len(active))
			for i, c := range active {
				lines[i] = c.name + ": " + c.text
			}
			intervals = append(intervals, media.Interval{StartMS: from, EndMS: to, Text: strings.Join(lines, "\n")})
		}
		at = next
		active = slices.DeleteFunc(active, func(c caption) bool { return c.end <= at })
	}
	return intervals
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
			issues = append(issues, m.BreakError(i, locale.Error(i18n.Message{
				ID:          "move-or-restore-incoming",
				Description: "The incoming passage is the speech after a marker.",
				Other:       "move the marker or restore its incoming passage",
			})))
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
			issues = append(issues, m.BreakError(i, locale.Error(i18n.Message{
				ID:    "move-the-chapter-after-the-previous-start",
				Other: "move the chapter after the previous start",
			})))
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
		return nil, "", locale.Error(i18n.Message{
			ID:    "name-a-chapter-in-running-order-first",
			Other: "name a chapter in Running order first",
		})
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
		warning = locale.Say(i18n.Message{
			ID:    "youtube-needs-3-or-more-chapters-from-00",
			Other: "YouTube needs 3 or more chapters from 00:00, each at least 10 seconds.",
		})
	}
	return []byte(out.String()), warning, nil
}
