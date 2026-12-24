package desktop

import (
	"context"
	_ "embed"
	"image"
	"time"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

//go:embed icons/symbols.otf
var videoSymbols []byte

//go:embed icons/math.otf
var videoMath []byte

func init() {
	for _, data := range [][]byte{videoSymbols, videoMath} {
		src := fontFace(data)
		bw.RegisterFaceSourceEntries(func(_ *guigui.Context, entries *bw.FaceSourceEntryAdder) {
			entries.Add(bw.FaceSourceEntry{FaceSource: src})
		})
	}
}

type videoTextResult struct {
	render.VideoCopy
	err error
}

type videoPanel struct {
	guigui.DefaultWidget
	root                       *studio
	warning, schedule          bw.Text
	title, description         episodeField
	copyTitle, copyDescription tool
	cancel                     context.CancelFunc
	pending                    <-chan videoTextResult
	result                     *videoTextResult
	ref                        profile.Ref
}

func (p *videoPanel) stop() {
	if p.cancel != nil {
		p.cancel()
	}
	p.pending, p.cancel, p.result = nil, nil, nil
}

func (p *videoPanel) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	k.WriteBool(p.pending != nil)
}

func (p *videoPanel) Tick(_ *guigui.Context, _ *guigui.WidgetBounds) error {
	select {
	case result := <-p.pending:
		p.stop()
		p.result = &result
	default:
	}
	return nil
}

type copyTexts struct{ heading, action, tip, done, failed string }

func (p *videoPanel) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	draft := &p.root.exportPanel
	if p.ref != draft.details.Profile.Ref {
		p.stop()
		p.ref = draft.details.Profile.Ref
	}
	if p.pending == nil && p.result == nil {
		s := draft.snapshot()
		ctx, cancel := context.WithCancel(context.Background())
		ready := make(chan videoTextResult, 1)
		p.pending, p.cancel = ready, cancel
		draft.preview.workers.Go(func() {
			value, err := render.VideoText(ctx, &s)
			ready <- videoTextResult{value, err}
		})
	}
	var title, description, warning string
	if p.result == nil {
		warning = locale.Say(calculatingChapterTimesText)
	} else {
		title, description, warning = p.result.Title, p.result.Description, p.result.Warning
		if p.result.err != nil {
			warning = p.result.err.Error()
		}
	}
	if notice := p.root.notice; notice != "" {
		warning = facts(warning, notice)
	}
	if warning != "" {
		a.AddWidget(&p.warning)
	}
	label(&p.warning, warning, theme.warning.text, 1, false)
	p.warning.SetMultiline(true)
	p.warning.SetWrapMode(bw.WrapModeNormal)
	field := func(f *episodeField, button *tool, t copyTexts, value string, scale float64) {
		a.AddWidget(&f.name)
		a.AddWidget(&f.input)
		label(&f.name, t.heading, theme.ink, scale, true)
		f.input.SetEditable(false)
		f.input.SetValue(value)
		monospace(&f.input, p.root.page.size)
		button.add(c, a, "copy", t.action, t.tip, value != "", func() {
			if copyText(value) {
				p.root.notice = t.done
			} else {
				p.root.notice = t.failed
			}
		})
	}
	when, colour := publicationSchedule(&draft.details), theme.ink
	if when == "" {
		when, colour = locale.Say(i18n.Message{
			ID:    "publication-time-not-set-choose-it-in-episode",
			Other: "Publication time not set. Choose it in Episode.",
		}), theme.subtle
	}
	a.AddWidget(&p.schedule)
	label(&p.schedule, when, colour, 1, false)
	p.schedule.SetSelectable(true)
	field(&p.title, &p.copyTitle, copyTexts{
		locale.Say(videoTitleText), locale.Say(i18n.Message{ID: "copy-title", Description: "A button.", Other: "Copy title"}), locale.Say(i18n.Message{ID: "copy-the-video-title", Other: "Copy the video title"}), locale.Say(i18n.Message{ID: "video-title-copied", Other: "Video title copied"}), locale.Say(i18n.Message{
			ID:    "cannot-copy-title-to-the-clipboard",
			Other: "Cannot copy title to the clipboard",
		}),
	}, title, 1.3)
	p.title.input.SetVerticalAlign(bw.VerticalAlignMiddle)
	p.description.input.SetMultiline(true)
	p.description.input.SetWrapMode(bw.WrapModeNormal)
	field(&p.description, &p.copyDescription, copyTexts{
		locale.Say(videoDescriptionText), locale.Say(i18n.Message{ID: "copy-description", Other: "Copy description"}), locale.Say(i18n.Message{ID: "copy-the-video-description", Other: "Copy the video description"}), locale.Say(i18n.Message{ID: "video-description-copied", Other: "Video description copied"}), locale.Say(i18n.Message{
			ID:    "cannot-copy-description-to-the-clipboard",
			Other: "Cannot copy description to the clipboard",
		}),
	}, description, 1.1)
	return nil
}

// publicationSchedule gives the local and UTC times for video sites that
// schedule in the producer's own zone.
func publicationSchedule(pub *review.Publication) string {
	local, err := time.Parse(time.RFC3339, pub.PublishedAt())
	if err != nil {
		return ""
	}
	day := locale.Say(i18n.Message{
		ID:          "publish-date",
		Description: "The day on which the producer makes the video public.",
		Other:       "Publish {{.Date}}",
	}, locale.With{"Date": locale.FullDate(local)})
	if pub.PublishZone == "UTC" {
		return listed(day, local.Format("15:04 UTC"))
	}
	clock := local.Format("15:04 UTC-07:00")
	if zone, err := time.LoadLocation(pub.PublishZone); err == nil && pub.PublishZone != "" {
		clock = local.Format("15:04 ") + place(pub.PublishZone) + local.In(zone).Format(" (MST)")
	}
	utc := local.UTC()
	other := utc.Format("15:04 UTC")
	if utc.Day() != local.Day() {
		other = locale.Day(utc) + " " + other
	}
	return listed(day, clock, other)
}

func (p *videoPanel) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	size := bw.LineHeight(c) + 2*bw.RoundedCornerRadius(c)
	r := publicationBounds(c, b.Bounds())
	w, h := r.Dx(), r.Dy()
	box := func(left, top, right, bottom int) image.Rectangle {
		return image.Rect(left, top, right, bottom).Add(r.Min)
	}
	l.LayoutWidget(&p.schedule, box(0, 0, w, u))
	y := u + u/3
	copy := w - wide(c, 4*u, &p.copyTitle.button)
	l.LayoutWidget(&p.title.name, box(0, y, copy-u, y+size))
	p.copyTitle.place(l, box(copy, y, w, y+size))
	y += size + u/3
	l.LayoutWidget(&p.title.input, box(0, y, w, y+size))
	y += size + u/3
	copy = w - wide(c, 6*u, &p.copyDescription.button)
	l.LayoutWidget(&p.description.name, box(0, y, copy-u, y+size))
	p.copyDescription.place(l, box(copy, y, w, y+size))
	y += size + u/2
	if p.warning.Value() != "" {
		l.LayoutWidget(&p.warning, box(0, h-3*u/2, w, h))
		h -= 3 * u / 2
	}
	l.LayoutWidget(&p.description.input, box(0, y, w, h))
}
