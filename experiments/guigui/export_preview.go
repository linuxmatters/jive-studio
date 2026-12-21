package desktop

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"strings"
	"sync"
	"time"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/video"
)

const (
	coverTab = iota
	thumbnailTab
	videoTab
	resultsTab
)

type exportPreview struct {
	tab                           int
	tabs                          [4]tool
	hasResults                    bool
	scroll                        bw.Panel
	text                          bw.Text
	image                         bw.Image
	cover, thumbnail, frame       *ebiten.Image
	thumbnailTitle, thumbnailShow string
	delay                         int

	loading   <-chan previewResult
	cancel    context.CancelFunc
	workers   sync.WaitGroup
	clip      *video.Preview
	player    *audio.Player
	lastFrame int
	issue     string
}

type previewResult struct {
	clip *video.Preview
	err  error
}

func (v *exportPreview) stop() {
	if v.cancel != nil {
		v.cancel()
		v.cancel, v.loading = nil, nil
	}
	if v.player != nil {
		v.player.PauseAndStopReading()
		v.player = nil
	}
	v.clip = nil
	v.issue = ""
	if v.tab == videoTab {
		v.tab = thumbnailTab
	}
}

func (v *exportPreview) play(s review.Session) {
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan previewResult, 1)
	v.loading, v.cancel = ready, cancel
	v.workers.Go(func() {
		clip, err := render.Preview(ctx, &s)
		ready <- previewResult{clip, err}
	})
}

// The audio clock, not the number of UI ticks, determines the frame.
// Update the existing image rather than rebuilding the tree at video rate.
func (v *exportPreview) tick() {
	if v.delay > 0 {
		v.delay--
	}
	select {
	case r := <-v.loading:
		v.cancel()
		v.loading, v.cancel = nil, nil
		if r.err != nil {
			v.issue = "Could not play video: " + r.err.Error()
			return
		}
		v.clip, v.lastFrame = r.clip, -1
		v.player = audio.CurrentContext().NewPlayerFromBytes(r.clip.Audio)
		v.player.Play()
	default:
	}
	if v.player == nil {
		return
	}
	if !v.player.IsPlaying() {
		v.stop()
		return
	}
	n := min(v.clip.Frames-1, int(v.player.Position()*video.FPS/time.Second))
	if n != v.lastFrame {
		v.lastFrame = n
		img := v.clip.Frame(n)
		if v.frame == nil {
			v.frame = ebiten.NewImage(img.Bounds().Dx(), img.Bounds().Dy())
		}
		v.frame.WritePixels(img.Pix)
		guigui.RequestRedraw(&v.image)
	}
}

func (v *exportPreview) configure(c *guigui.Context, a *guigui.ChildAdder, s review.Session, canPlay bool, results string) {
	v.hasResults = results != ""
	playing := v.loading != nil || v.player != nil
	for i, name := range []string{"Cover & tags", "Thumbnail", "Play video", "Results"} {
		if i == resultsTab && !v.hasResults {
			continue
		}
		t := &v.tabs[i]
		glyph := ""
		if i == videoTab {
			switch {
			case v.loading != nil:
				name = "Cancel"
			case v.player != nil:
				name = "Stop video"
			case !v.hasResults:
				glyph = "play"
			}
		}
		t.add(c, a, glyph, name, name, i != videoTab || canPlay, func() {
			v.stop()
			v.scroll.ForceSetScrollOffset(0, 0)
			if i == videoTab {
				if playing {
					return
				}
				v.play(s)
			}
			v.tab = i
		})
		t.button.SetToggleable(true)
		t.button.SetPressed(v.tab == i)
	}

	pub := *s.Publication
	var content string
	switch v.tab {
	case coverTab:
		metadata := render.Metadata(pub)
		if pic := metadata.Cover(); len(pic) != 0 {
			if v.cover == nil {
				img, err := png.Decode(bytes.NewReader(pic))
				if err != nil {
					v.issue = err.Error()
				} else {
					v.cover = ebiten.NewImageFromImage(img)
				}
			}
			v.image.SetImage(v.cover)
		} else {
			v.image.SetImage(nil)
		}
		var tags strings.Builder
		for _, tag := range metadata.Tags() {
			fmt.Fprintf(&tags, "%s   %s\n", tag.Key, tag.Value)
		}
		if v.image.HasImage() {
			tags.WriteString("\nMP3 and M4A include the cover. Opus uses text tags only.")
		} else {
			tags.WriteString("\nNo cover for this show.")
		}
		content = tags.String()
	case thumbnailTab:
		if v.thumbnail == nil || v.delay == 0 && (v.thumbnailShow != pub.Show || v.thumbnailTitle != pub.Title) {
			img, err := render.Thumbnail(pub)
			if err != nil {
				v.issue = err.Error()
			} else {
				if v.thumbnail == nil {
					v.thumbnail = ebiten.NewImage(img.Bounds().Dx(), img.Bounds().Dy())
				}
				v.thumbnail.WritePixels(img.Pix)
				guigui.RequestRedraw(&v.image)
				v.thumbnailTitle, v.thumbnailShow = pub.Title, pub.Show
			}
		}
		v.image.SetImage(v.thumbnail)
	case videoTab:
		v.image.SetImage(v.frame)
		if v.loading != nil {
			content = "Preparing the video preview…"
		}
	case resultsTab:
		content = results
	}
	if v.issue != "" {
		content = v.issue
	}
	if v.image.HasImage() && v.issue == "" && v.loading == nil && v.tab != resultsTab {
		a.AddWidget(&v.image)
	}
	if content != "" {
		a.AddWidget(&v.scroll)
		v.scroll.SetContent(&v.text)
		v.scroll.SetContentConstraints(bw.PanelContentConstraintsFixedWidth)
		label(&v.text, content, ink, 1, false)
		v.text.SetMultiline(true)
		v.text.SetWrapMode(bw.WrapModeNormal)
		v.text.SetSelectable(true)
		v.text.SetVerticalAlign(bw.VerticalAlignTop)
	}
}

func (v *exportPreview) layout(c *guigui.Context, l *guigui.ChildLayouter, r image.Rectangle) {
	u := bw.UnitSize(c)
	size := bw.LineHeight(c) + 2*bw.RoundedCornerRadius(c)
	gap := u / 5
	width := r.Dx()
	if v.hasResults {
		width -= 3 * u
		v.tabs[resultsTab].place(l, image.Rect(r.Min.X+width+gap, r.Min.Y, r.Max.X, r.Min.Y+size))
	}
	for i := range 3 {
		left, right := (width+gap)*i/3, (width+gap)*(i+1)/3-gap
		v.tabs[i].place(l, image.Rect(r.Min.X+left, r.Min.Y, r.Min.X+right, r.Min.Y+size))
	}
	r.Min.Y += size + u/2
	switch {
	case v.tab == coverTab && v.image.HasImage():
		w := min(r.Dy(), r.Dx()*3/8)
		l.LayoutWidget(&v.image, image.Rect(r.Min.X, r.Min.Y, r.Min.X+w, r.Min.Y+w))
		r.Min.X += w + u/2
		l.LayoutWidget(&v.scroll, r)
	case v.issue != "" || v.loading != nil || v.tab == resultsTab || v.tab == coverTab:
		l.LayoutWidget(&v.scroll, r)
	default:
		l.LayoutWidget(&v.image, r)
	}
}
