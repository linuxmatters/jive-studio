package desktop

import (
	"image"
	"path/filepath"
	"strings"
	"time"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
)

const (
	coverTab = iota
	thumbnailTab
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
	cover, thumbnail                               *ebiten.Image
	thumbnailTitle, thumbnailShow, thumbnailNumber string
	profile                                        profile.Ref
	heading, source, show, title, chapter, message bw.Text
	restart, play, next                            tool
	timeline                                       previewTimeline
	origin                                         string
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
		preview := playback{mix: v.root.player.mix}
		preview.parts, preview.placements = v.arrangement.Parts, v.arrangement.Clips
		preview.programme = span{0, v.arrangement.Frames}
		preview.channels = s.Music.OutputChannels()
		// Trimming a join removes its ramp. A different channel choice can
		// also change the peak, so measure the mix that will actually play.
		if v.arrangement.Frames > 0 && len(preview.music) == len(preview.placements) {
			preview.cachePeaks(v.arrangement.Frames)
			preview.setGain(v.arrangement.Frames)
		}
		v.mix = preview.mix
		v.origin = "Current mix · " + []string{"", "Mono", "Stereo"}[v.mix.channels]
		return
	}
	f, current := render.PreviewMovie(&s, p.destination, p.embed)
	if current {
		v.movie, v.origin = f, "Current MP4 · "+filepath.Base(f.Path)
		v.openMovie(0, false)
		return
	}
	v.duration, v.timeline.chapters = 0, nil
	switch {
	case f.Path == "":
		v.origin = "Current edit · Up to 8 seconds"
	case f.Protected != "" || f.Key == "":
		v.origin = "Unverified MP4 · Sample of current edit"
	default:
		v.origin = "Earlier MP4 · Sample of current edit"
	}
}

func (v *exportPreview) configure(c *guigui.Context, a *guigui.ChildAdder, s review.Session, canPlay, video bool, profileErr error) {
	pub := *s.Publication
	if pub.Profile != v.profile {
		v.profile, v.cover, v.thumbnail = pub.Profile, nil, nil
	}
	a.AddWidget(&v.heading)
	a.AddWidget(&v.source)
	a.AddWidget(&v.message)
	v.source.SetHorizontalAlign(bw.HorizontalAlignEnd)
	v.message.SetHorizontalAlign(bw.HorizontalAlignCenter)
	if v.tab == videoTab && (!v.bound || v.video != video || video && v.revision != v.root.exportPanel.browser.revision) {
		v.stop()
		v.bind(s, video)
	}
	heading := "Thumbnail"
	sample := video && v.tab == videoTab && v.movie.Path == "" && v.clip == nil
	if v.tab == thumbnailTab || sample {
		if profileErr != nil {
			v.issue = profileErr.Error()
		} else if v.thumbnail == nil || v.thumbnailShow != pub.Show || v.thumbnailTitle != pub.Title || v.thumbnailNumber != pub.Number {
			img, err := render.Thumbnail(pub)
			if err != nil {
				v.issue = err.Error()
			} else {
				v.thumbnail = ebiten.NewImageFromImage(img)
				v.thumbnailTitle, v.thumbnailShow, v.thumbnailNumber = pub.Title, pub.Show, pub.Number
			}
		}
		v.image.SetImage(v.thumbnail)
	}
	if v.tab == thumbnailTab {
		v.origin = ""
	} else {
		heading = "Audio preview"
		if video {
			heading = "Short sample"
			if v.movie.Path != "" {
				heading = "Video preview"
			}
			if !sample {
				v.image.SetImage(v.frame)
			}
		} else {
			v.cover, _ = v.root.exportPanel.cover.coverImage(pub)
			v.image.SetImage(v.cover)
			show := pub.Show
			if pub.Number != "" {
				show = strings.TrimSpace(show + " · Episode " + pub.Number)
				show = strings.TrimPrefix(show, "· ")
			}
			a.AddWidget(&v.show)
			a.AddWidget(&v.title)
			label(&v.show, show, subtle, 1, false)
			label(&v.title, pub.Title, ink, 1.25, true)
			canPlay = v.duration > 0 && len(v.mix.music) == len(v.mix.placements) && len(v.root.exportPanel.programmeIssues) == 0
		}
		a.AddWidget(&v.timeline)
		a.AddWidget(&v.chapter)
		i := v.timeline.chapter()
		chapter := ""
		if i >= 0 && v.issue == "" {
			chapter = v.timeline.chapters[i].Title
		}
		label(&v.chapter, chapter, syncColour, 1, false)
		glyph, action := "play", "Play"
		if v.loading != nil {
			glyph, action = "cancel", "Cancel"
		} else if v.playing {
			glyph, action = "pause", "Pause"
		}
		v.play.add(c, a, glyph, action, action, canPlay || v.playing || v.loading != nil, func() { v.toggle(s) })
		v.play.button.SetTintColor(voices[0])
		v.restart.add(c, a, "beginning", "", "Restart", v.duration > 0, func() { v.seek(0) })
		v.next.add(c, a, "next", "Next chapter", "Next chapter", i+1 < len(v.timeline.chapters), func() {
			v.seek(time.Duration(v.timeline.chapters[i+1].Start * float64(time.Second)))
		})
	}
	label(&v.heading, heading, ink, 1.3, true)
	label(&v.source, v.origin, subtle, 1, false)
	message, colour := v.issue, amber
	if v.loading != nil {
		message, colour = "Preparing a short sample of the current edit…", subtle
	} else if sample && message == "" {
		message, colour = "Play up to 8 seconds of the current edit.", subtle
	}
	if v.issue != "" {
		v.image.SetImage(nil)
	}
	label(&v.message, message, colour, 1, false)
	if v.image.HasImage() {
		a.AddWidget(&v.image)
	}
}

func (v *exportPreview) layout(c *guigui.Context, l *guigui.ChildLayouter, r image.Rectangle) {
	u := bw.UnitSize(c)
	r = r.Inset(min(10*u/9, r.Dx()/26))
	if extra := (r.Dx() - 35*u) / 2; extra > 0 {
		r.Min.X += extra
		r.Max.X -= extra
	}
	x, y, w := r.Min.X, r.Min.Y, r.Dx()
	box := func(x, y, w, h int) image.Rectangle { return image.Rect(x, y, x+w, y+h) }
	l.LayoutWidget(&v.heading, box(x, y, 7*u, u))
	l.LayoutWidget(&v.source, box(x+7*u, y, w-7*u, u))
	y += 3 * u / 2
	if v.tab == thumbnailTab {
		h := min(r.Max.Y-y, w*9/16)
		l.LayoutWidget(&v.message, box(x, y, w, h))
		if v.image.HasImage() {
			l.LayoutWidget(&v.image, box(x, y, w, h))
		}
		return
	}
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
	x += (w - 11*u) / 2
	v.restart.place(l, box(x, y, 3*u/2, size))
	v.play.place(l, box(x+2*u, y, 7*u/2, size))
	v.next.place(l, box(x+6*u, y, 5*u, size))
}
