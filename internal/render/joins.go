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

// Window returns the output frames that a preview of a clip plays, and where the
// clip starts. A call to action and a segment at the same marker share one window.
// Longer music gets more speech on each side, with room for at least a sentence.
func (a Arrangement) Window(m review.Music, index, rate int) (from, to, clipAt int) {
	const least, most = 4, 8 // Seconds.
	first, last := a.Frames, 0
	from = a.Frames
	for _, p := range a.Clips {
		if p.Break != index && (index < 0 || p.Break < 0 || m.Breaks[p.Break].Anchor != m.Breaks[index].Anchor) {
			continue
		}
		end := p.Output + media.Frames(p.Clip.Frames, p.Clip.Rate, rate)
		first, last = min(first, p.Output), max(last, end)
		// A long pause can put either word outside the clip.
		from = min(from, p.Output, a.output(p.Outgoing))
		to = max(to, end, a.output(p.Incoming-1)+1)
		if p.Break == index {
			clipAt = p.Output
		}
	}
	if from >= to {
		return 0, 0, 0
	}
	context := max(least*rate, min((last-first)/3, most*rate))
	return max(0, from-context), min(a.Frames, to+context), clipAt
}

// Joins lists what a producer checks before an export. An advert belongs to the
// segment after it.
func Joins(s *review.Session, mix Arrangement, rate int) []Join {
	if mix.Frames == 0 {
		return nil
	}
	const usual, before = 8, 2.5 // Seconds around a join without a clip.
	total := media.Frames(mix.Frames, rate, video.FPS)
	if media.Frames(total, video.FPS, rate) < mix.Frames {
		total++ // The last picture can cover less than its full time.
	}
	var list []Join
	add := func(name, title string, index, voice int) {
		start, end, _ := mix.Window(s.Music, index, rate)
		from, to := media.Frames(start, rate, video.FPS), min(total, media.Frames(end, rate, video.FPS))
		if start == end {
			from = media.Frames(voice, rate, video.FPS) - before*video.FPS
			to = min(total, max(0, from)+usual*video.FPS)
			from = max(0, min(from, to-usual*video.FPS))
		}
		list = append(list, Join{name, strings.Join(strings.Fields(title), " "), false, video.Span{From: from, To: to}})
	}
	m := s.Music
	if m.Intro != nil {
		add(locale.Say(i18n.Message{
			ID:          "intro",
			Description: "The music at the start of the episode.",
			Other:       "Intro",
		}), m.OpeningTitle, -1, 0)
	} else {
		add(locale.Say(i18n.Message{
			ID:          "start",
			Description: "A noun. The start of the episode.",
			Other:       "Start",
		}), m.OpeningTitle, -1, 0)
		list[0].Edge = true
	}
	for _, i := range m.BreakOrder() {
		at := media.Frames(s.OriginFrame+m.Breaks[i].Anchor, review.PlaybackRate, rate)
		if m.Breaks[i].Advert || at < mix.Parts[0].Start || at >= mix.Parts[len(mix.Parts)-1].Start {
			continue
		}
		add(m.BreakLabel(i), m.Breaks[i].Title, i, mix.output(at))
	}
	last := locale.Say(i18n.Message{ID: "the-last-words", Other: "The last words"})
	if m.Outro != nil {
		add(locale.Say(i18n.Message{
			ID:          "outro",
			Description: "The music at the end of the episode.",
			Other:       "Outro",
		}), last, -2, mix.Frames)
	} else if total > usual*video.FPS {
		add(locale.Say(i18n.Message{ID: "end", Description: "A noun. The end of the episode.", Other: "End"}), last, -2, mix.Frames)
		list[len(list)-1].Edge = true
	}
	return list
}
