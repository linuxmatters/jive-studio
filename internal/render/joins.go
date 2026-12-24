package render

import (
	"strings"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/video"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// A Join is a place where the programme starts, moves to another segment or
// ends, with the pictures of the video around it.
type Join struct {
	Name, Title string
	Edge        bool // The start or the end of the programme, without a clip.
	video.Span
}

// Joins lists what a producer checks before an export. An advert belongs to the
// segment after it.
func Joins(s *review.Session, mix Arrangement, rate int) []Join {
	if mix.Frames == 0 {
		return nil
	}
	const usual, before, after = 8, 2.5, 2 // Seconds.
	total := media.Frames(mix.Frames, rate, video.FPS)
	if media.Frames(total, video.FPS, rate) < mix.Frames {
		total++ // The last picture can cover less than its full time.
	}
	var list []Join
	// The clip or the voice starts at one frame, and the voice is clear of the
	// clip at the other.
	add := func(name, title string, start, voice int) {
		from := media.Frames(start, rate, video.FPS) - before*video.FPS
		to := max(max(0, from)+usual*video.FPS, media.Frames(voice, rate, video.FPS)+after*video.FPS)
		to = min(total, to)
		from = max(0, min(from, to-usual*video.FPS))
		list = append(list, Join{name, strings.Join(strings.Fields(title), " "), false, video.Span{From: from, To: to}})
	}
	clips := make(map[int]Placement)
	for _, p := range mix.Clips {
		clips[p.Break] = p
	}
	m := s.Music
	if p, ok := clips[-1]; ok {
		add(locale.Say(i18n.Message{
			ID:          "intro",
			Description: "The music at the start of the episode.",
			Other:       "Intro",
		}), m.OpeningTitle, 0, mix.output(p.Anchor))
	} else {
		add(locale.Say(i18n.Message{
			ID:          "start",
			Description: "A noun. The start of the episode.",
			Other:       "Start",
		}), m.OpeningTitle, 0, 0)
		list[0].Edge = true
	}
	for _, i := range m.BreakOrder() {
		at := media.Frames(s.OriginFrame+m.Breaks[i].Anchor, review.PlaybackRate, rate)
		if m.Breaks[i].Advert || at < mix.Parts[0].Start || at >= mix.Parts[len(mix.Parts)-1].Start {
			continue
		}
		voice := mix.output(at)
		start := voice
		if p, ok := clips[i]; ok {
			start = p.Output
		}
		add(m.BreakLabel(i), m.Breaks[i].Title, start, voice)
	}
	last := locale.Say(i18n.Message{ID: "the-last-words", Other: "The last words"})
	if p, ok := clips[-2]; ok {
		add(locale.Say(i18n.Message{
			ID:          "outro",
			Description: "The music at the end of the episode.",
			Other:       "Outro",
		}), last, p.Output, p.Output)
	} else if total > usual*video.FPS {
		add(locale.Say(i18n.Message{ID: "end", Description: "A noun. The end of the episode.", Other: "End"}), last, mix.Frames, mix.Frames)
		list[len(list)-1].Edge = true
	}
	return list
}
