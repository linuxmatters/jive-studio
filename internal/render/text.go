package render

import (
	"cmp"
	"encoding/json"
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
	case ".chapters.json", ".chapters.txt":
		return chapters(s, mix, rate, suffix)
	case ".txt", ".md", ".vtt":
		data, warning := transcript(s, mix, rate, suffix)
		return data, warning, nil
	default:
		return nil, "", fmt.Errorf("unknown document format: %s", suffix)
	}
}

type caption struct {
	start, end int
	name, text string
}

func transcript(s *review.Session, mix Arrangement, rate int, suffix string) ([]byte, string) {
	corrections := review.CorrectionIndex(s.Corrections)
	var cues []caption
	var untimed int
	var partial, adverts []string
	stamp := func(frame int) string {
		ms := media.Frames(frame, rate, 1000)
		return fmt.Sprintf("%02d:%02d:%02d.%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
	}
	for speaker, t := range s.Tracks {
		at := func(ms int64) int {
			return media.Frames(t.PaddingFrames+review.Frame(ms), review.PlaybackRate, rate)
		}
		var prev *caption
		var shift int
		for i, word := range t.Words {
			if word.StartMS == nil || word.EndMS == nil {
				untimed++
				prev = nil
				continue
			}
			first, last := *word.StartMS, *word.EndMS
			text := word.Text
			if c, ok := corrections[[2]int{speaker, i}]; ok {
				if i != c.Word {
					continue
				}
				text = c.Text
				first, last = c.RangeMS(t)
			}
			start, end := at(first), at(last)
			out, audible, whole := mix.Speech(start, end, speaker)
			if !whole {
				if audible {
					partial = append(partial, t.Name+" "+stamp(out))
				}
				prev = nil
				continue
			}
			text = strings.Join(strings.Fields(text), " ")
			until := out + end - start
			if prev != nil && out-start == shift && out >= prev.start && out-prev.end < 3*rate/4 {
				full := suffix == ".vtt" && (until-prev.start > 6*rate || utf8.RuneCountInString(prev.text)+utf8.RuneCountInString(text) >= 80)
				if !full && !strings.HasSuffix(prev.text, ".") && !strings.HasSuffix(prev.text, "?") && !strings.HasSuffix(prev.text, "!") {
					prev.text += " " + text
					prev.end = max(prev.end, until)
					continue
				}
			}
			cues = append(cues, caption{out, until, t.Name, text})
			prev, shift = &cues[len(cues)-1], out-start
		}
	}
	slices.SortStableFunc(cues, func(a, b caption) int { return cmp.Compare(a.start, b.start) })
	var out strings.Builder
	if suffix == ".vtt" {
		out.WriteString("WEBVTT\n\n")
	}
	vtt := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	md := strings.NewReplacer("\\", "\\\\", "*", "\\*", "_", "\\_", "[", "\\[", "]", "\\]", "<", "&lt;", ">", "&gt;", "&", "&amp;", "`", "\\`")
	for _, c := range cues {
		name := strings.Join(strings.Fields(c.name), " ")
		switch suffix {
		case ".vtt":
			fmt.Fprintf(&out, "%s --> %s\n<v %s>%s</v>\n\n", stamp(c.start), stamp(c.end), vtt.Replace(name), vtt.Replace(c.text))
		case ".md":
			fmt.Fprintf(&out, "**%s:** %s\n\n", md.Replace(name), md.Replace(c.text))
		case ".txt":
			fmt.Fprintf(&out, "%s: %s\n\n", name, c.text)
		}
	}
	for _, p := range mix.Clips {
		if p.Break >= 0 && s.Music.Breaks[p.Break].Advert {
			adverts = append(adverts, stamp(p.Output))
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
	return []byte(out.String()), strings.Join(warnings, ". ")
}

func chapters(s *review.Session, mix Arrangement, rate int, suffix string) ([]byte, string, error) {
	type chapter struct {
		Start float64 `json:"startTime"`
		Title string  `json:"title"`
	}
	m := s.Music
	list := []chapter{{0, m.OpeningTitle}}
	for _, i := range m.BreakOrder() {
		b := m.Breaks[i]
		if b.Advert {
			continue
		}
		at := media.Frames(s.OriginFrame+b.Anchor, review.PlaybackRate, rate)
		speakers := mix.speakersAt(at)
		if !b.MatchesWord(s) || len(speakers) == 0 || b.Track > 0 && !slices.Contains(speakers, b.Track-1) {
			return nil, "", fmt.Errorf("%s: move the marker or restore its incoming passage", m.BreakLabel(i))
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
		if suffix == ".chapters.txt" && shared {
			// A whole-second video link must not start inside the advert.
			seconds = math.Ceil(seconds)
		}
		if seconds <= list[len(list)-1].Start {
			return nil, "", fmt.Errorf("%s: move the chapter after the previous start", m.BreakLabel(i))
		}
		list = append(list, chapter{seconds, b.Title})
	}
	var warnings []string
	for i, c := range list {
		list[i].Title = strings.Join(strings.Fields(c.Title), " ")
		if list[i].Title == "" {
			list[i].Title = fmt.Sprintf("Segment %d", i+1)
			if len(warnings) == 0 {
				warnings = append(warnings, "Unnamed chapters use segment numbers")
			}
		}
	}
	if suffix == ".chapters.json" {
		data, err := json.MarshalIndent(map[string]any{"version": "1.2.0", "chapters": list}, "", "  ")
		return data, strings.Join(warnings, ". "), err
	}
	var out strings.Builder
	short := len(list) < 3
	for i, c := range list {
		sec := int(c.Start)
		end := mix.Frames / rate
		if i+1 < len(list) {
			end = int(list[i+1].Start)
		}
		if i+1 < len(list) && end <= sec || sec*rate >= mix.Frames {
			return nil, "", fmt.Errorf("%s: YouTube chapter starts need distinct whole seconds within the programme", c.Title)
		}
		short = short || end-sec < 10
		if sec >= 3600 {
			fmt.Fprintf(&out, "%d:", sec/3600)
		}
		fmt.Fprintf(&out, "%02d:%02d %s\n", sec/60%60, sec%60, c.Title)
	}
	if short {
		warnings = append(warnings, "YouTube needs at least three chapters of ten seconds or more")
	}
	return []byte(out.String()), strings.Join(warnings, ". "), nil
}
