package desktop

import (
	"image"
	"path/filepath"
	"strings"
	"time"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

const (
	coverTab = iota
	videoTab
)

type exportPreview struct {
	previewPlayer
	root                                           *studio
	tab                                            int
	video, bound                                   bool
	revision                                       int
	arrangement                                    render.Arrangement
	image                                          bw.Image
	thumbnail                                      *ebiten.Image
	thumbnailKey                                   thumbnailKey
	heading, source, show, title, chapter, message bw.Text
	restart, play, next                            tool
	timeline                                       previewTimeline
	reel                                           previewReel
	origin                                         string
	press                                          func() // Play or pause, or nil when neither is possible.
}

type thumbnailKey struct {
	profile             profile.Ref
	show, title, number string
}

// Cover & tags and the preview of the joins share one rendered thumbnail.
func (v *exportPreview) thumbnailImage(pub review.Publication) (*ebiten.Image, error) {
	key := thumbnailKey{pub.Profile.Ref, pub.Show, pub.Title, pub.Number}
	if v.thumbnail != nil && v.thumbnailKey == key {
		return v.thumbnail, nil
	}
	img, err := render.Thumbnail(pub, v.root.session.Language())
	if err != nil {
		return nil, err
	}
	v.thumbnail, v.thumbnailKey = ebiten.NewImageFromImage(img), key
	return v.thumbnail, nil
}

func (v *exportPreview) bind(s review.Session, video bool) {
	p := &v.root.exportPanel
	v.video, v.bound, v.revision = video, true, p.browser.revision
	v.timeline.preview, v.timeline.chapters = v, p.cover.chapters
	v.timeline.bars = [80]float64{}
	v.duration = media.ProgrammeTime(v.arrangement.Frames, playbackRate)
	if !video {
		// Share the decoded sources, not Edit's player or its unbounded
		// timeline. The export arrangement starts at the intro, not sync.
		v.mix = v.root.player.mix
		v.mix.parts, v.mix.placements = v.arrangement.Parts, v.arrangement.Clips
		v.mix.channels = s.Music.OutputChannels()
		v.origin = locale.Say(i18n.Message{
			ID:          "current-mix",
			Description: "Channels is Mono or Stereo.",
			Other:       "Current mix · {{.Channels}}",
		}, locale.With{"Channels": channelText(v.mix.channels)})
		return
	}
	f, current := render.PreviewMovie(&s, p.destination, p.embed)
	if current {
		v.movie, v.origin = f, locale.Say(i18n.Message{ID: "current-mp4", Other: "Current MP4 · {{.File}}"}, locale.With{"File": filepath.Base(f.Path)})
		v.openMovie(0, false)
		return
	}
	v.duration, v.timeline.chapters = 0, nil
	switch {
	case f.Path == "":
		v.origin = ""
	case f.Protected != "" || f.Key == "":
		v.origin = locale.Say(i18n.Message{ID: "unverified-mp4", Other: "Unverified MP4"})
	default:
		v.origin = locale.Say(i18n.Message{ID: "earlier-mp4", Other: "Earlier MP4"})
	}
	v.reel.preview = v
	v.reel.bind(&s)
}

func (v *exportPreview) configure(c *guigui.Context, a *guigui.ChildAdder, s review.Session, canPlay, video bool) {
	pub := *s.Publication
	if !v.bound || v.video != video || video && v.revision != v.root.exportPanel.browser.revision {
		v.stop()
		v.bind(s, video)
	}
	if v.joined() {
		v.press = nil
		if canPlay || v.playing || v.loading != nil {
			v.press = func() { v.toggle(s) }
		}
		img, err := v.thumbnailImage(pub)
		if err != nil {
			v.issue = err.Error()
		}
		if v.clip != nil {
			img = v.frame
		}
		if v.issue != "" {
			img = nil
		}
		v.image.SetImage(img)
		a.AddWidget(&v.reel)
		return
	}
	a.AddWidget(&v.heading)
	a.AddWidget(&v.source)
	a.AddWidget(&v.message)
	v.source.SetHorizontalAlign(bw.HorizontalAlignEnd)
	v.message.SetHorizontalAlign(bw.HorizontalAlignCenter)
	heading := locale.Say(i18n.Message{ID: "audio-preview", Other: "Audio preview"})
	if video {
		heading = locale.Say(i18n.Message{ID: "video-preview", Other: "Video preview"})
		v.image.SetImage(v.frame)
	} else {
		cover, _ := v.root.exportPanel.cover.coverImage(pub)
		v.image.SetImage(cover)
		show := pub.Show
		if pub.Number != "" {
			show = strings.TrimPrefix(listed(show, locale.Say(i18n.Message{ID: "episode-number-is", Other: "Episode {{.Number}}"}, locale.With{"Number": pub.Number})), " · ")
		}
		a.AddWidget(&v.show)
		a.AddWidget(&v.title)
		label(&v.show, show, theme.subtle, 1, false)
		label(&v.title, pub.Title, theme.ink, 1.25, true)
		inProjectForms(&v.title)
		canPlay = v.duration > 0 && len(v.mix.music) == len(v.mix.placements) && len(v.root.exportPanel.programmeIssues) == 0
	}
	a.AddWidget(&v.timeline)
	a.AddWidget(&v.chapter)
	i := v.timeline.chapter()
	chapter := ""
	if i >= 0 && v.issue == "" {
		chapter = v.timeline.chapters[i].Title
	}
	label(&v.chapter, chapter, theme.sync.text, 1, false)
	inProjectForms(&v.chapter)
	glyph, action := "play", locale.Say(playText)
	if v.playing {
		glyph, action = "pause", locale.Say(pauseText)
	}
	v.press = nil
	if canPlay || v.playing {
		v.press = func() { v.toggle(s) }
	}
	v.play.add(c, a, glyph, action, withKeys(action, locale.Say(keySpaceText)), v.press != nil, func() { v.press() })
	v.play.tint(c, theme.accent.fill)
	v.restart.add(c, a, "beginning", "", locale.Say(i18n.Message{ID: "restart", Other: "Restart"}), v.duration > 0, func() { v.seek(0) })
	v.next.add(c, a, "next", locale.Say(nextChapterText), locale.Say(nextChapterText), i+1 < len(v.timeline.chapters), func() {
		v.seek(time.Duration(v.timeline.chapters[i+1].Start * float64(time.Second)))
	})
	label(&v.heading, heading, theme.ink, 1.3, true)
	label(&v.source, v.origin, theme.subtle, 1, false)
	if v.issue != "" {
		v.image.SetImage(nil)
	}
	label(&v.message, v.issue, theme.warning.text, 1, false)
	if v.image.HasImage() {
		a.AddWidget(&v.image)
	}
}

// joined reports whether the preview plays the joins, because there is no
// current video.
func (v *exportPreview) joined() bool { return v.video && v.movie.Path == "" }

func (v *exportPreview) layout(c *guigui.Context, l *guigui.ChildLayouter, r image.Rectangle) {
	if v.joined() {
		l.LayoutWidget(&v.reel, r)
		return
	}
	u := bw.UnitSize(c)
	r = r.Inset(min(10*u/9, r.Dx()/26))
	if extra := (r.Dx() - 35*u) / 2; extra > 0 {
		r.Min.X += extra
		r.Max.X -= extra
	}
	x, y, w := r.Min.X, r.Min.Y, r.Dx()
	box := func(x, y, w, h int) image.Rectangle { return image.Rect(x, y, x+w, y+h) }
	heading := wide(c, 7*u, &v.heading)
	l.LayoutWidget(&v.heading, box(x, y, heading, u))
	l.LayoutWidget(&v.source, box(x+heading, y, w-heading, u))
	y += 3 * u / 2
	size := bw.LineHeight(c) + 2*bw.RoundedCornerRadius(c)
	available := r.Max.Y - y - size - 2*u
	if v.video {
		height := min(available-u, w*9/16)
		if v.image.HasImage() {
			l.LayoutWidget(&v.image, box(x, y, w, height))
		}
		y += height
		l.LayoutWidget(&v.message, box(x, y, w, u))
		l.LayoutWidget(&v.chapter, box(x, y, w, u))
		y += u
	} else {
		h := min(7*u, w/5, available/2)
		y += min(u, max(0, available/6-2*u))
		left := x
		if v.image.HasImage() {
			l.LayoutWidget(&v.image, box(x, y, h, h))
			left += h + 3*u/4
		}
		mid := y + h/2
		l.LayoutWidget(&v.show, box(left, mid-7*u/4, r.Max.X-left, u))
		l.LayoutWidget(&v.title, box(left, mid-3*u/4, r.Max.X-left, 3*u/2))
		l.LayoutWidget(&v.chapter, box(left, mid+3*u/4, r.Max.X-left, u))
		y += h + u/2
		l.LayoutWidget(&v.message, box(x, y, w, u))
	}
	h := 2 * u
	if !v.video {
		h += min(7*u, available/2, r.Max.Y-y-size-2*u)
	}
	l.LayoutWidget(&v.timeline, box(x, y, w, h))
	y += h
	play, next := wide(c, 7*u/2, &v.play.button), wide(c, 5*u, &v.next.button)
	x += (w - 5*u/2 - play - next) / 2
	v.restart.place(l, box(x, y, 3*u/2, size))
	v.play.place(l, box(x+2*u, y, play, size))
	v.next.place(l, box(x+5*u/2+play, y, next, size))
}
