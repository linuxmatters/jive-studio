package desktop

import (
	"context"
	"fmt"
	"image"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
)

type websitePanel struct {
	guigui.DefaultWidget
	root                       *studio
	editor                     bw.TextInput
	heading, status, warning   bw.Text
	copy, save, locate, export tool
	source                     render.NotesMP3
	nextCheck                  time.Time
}

func copyText(value string) bool {
	var lines bw.Text
	lines.SetMultiline(true)
	lines.SetValue(value)
	lines.SetSelection(0, len(value))
	return lines.Copy()
}

// Save only the measurement. The producer can have an unfinished edit in
// Export, and the current mix need not be the one that just finished.
func (p *exportPanel) setMP3(measurement review.MP3Measurement) {
	r := p.root
	p.details.MP3 = measurement
	next := *r.session
	pub := render.Details(&next)
	pub.MP3 = measurement
	next.Publication = &pub
	if err := next.Save(); err != nil {
		p.dirty = true
		r.notice = "MP3 details not saved: " + err.Error()
	} else {
		r.session = &next
	}
	guigui.RequestRebuild()
}

func (p *exportPanel) rememberMP3() {
	job := p.job
	if job.mp3Key == "" {
		return
	}
	job.mu.Lock()
	result := job.files[".mp3"]
	job.mu.Unlock()
	if result.Progress != 1 || result.Err != nil || result.Skipped || result.Bytes <= 0 || result.Duration <= 0 {
		return
	}
	key := job.mp3Key
	job.mp3Key = ""
	path := filepath.Join(job.folder, job.pub.Base()+".mp3")
	s := *p.root.session
	s.Publication = &job.pub
	if f, ok := render.VerifiedMP3(&s, path); ok && f.Bytes == result.Bytes && f.Duration == result.Duration {
		p.setMP3(review.MP3Measurement{Key: key, Bytes: result.Bytes, Duration: result.Duration, Modified: f.Modified.UnixNano()})
	}
}

func (p *exportPanel) forgetMP3(f render.ExportedFile) {
	m := p.details.MP3
	if m.Selected == "" && m.Bytes == f.Bytes && m.Modified == f.Modified.UnixNano() {
		p.setMP3(review.MP3Measurement{})
	}
}

func (p *websitePanel) Tick(_ *guigui.Context, _ *guigui.WidgetBounds) error {
	if time.Now().After(p.nextCheck) {
		p.nextCheck = time.Now().Add(time.Second)
		draft := &p.root.exportPanel
		s := draft.snapshot()
		if render.ResolveMP3(&s, draft.destination) != p.source {
			guigui.RequestRebuild()
		}
	}
	return nil
}

func (p *websitePanel) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	a.AddWidget(&p.heading)
	a.AddWidget(&p.editor)
	a.AddWidget(&p.status)
	label(&p.heading, "Show Notes", ink, 1.3, true)
	draft := &p.root.exportPanel
	s := draft.snapshot()
	pub := s.Publication
	p.source = render.ResolveMP3(&s, draft.destination)
	pub.MP3 = p.source.Measurement
	if p.source.Verified && draft.details.MP3 != pub.MP3 {
		draft.details.MP3, draft.dirty = pub.MP3, true
	}
	message, colour := p.source.Name, amber
	if pub.MP3.Bytes > 0 {
		size := strconv.FormatInt(pub.MP3.Bytes, 10)
		for i := len(size) - 3; i > 0; i -= 3 {
			size = size[:i] + "," + size[i:]
		}
		message += fmt.Sprintf("   %s   ·   %s bytes", pub.MP3.Clock(), size)
		colour = ink
	}
	label(&p.status, message+"   ·   "+p.source.Status, colour, 1, false)
	p.status.SetMultiline(true)
	p.status.SetWrapMode(bw.WrapModeNormal)
	if !p.source.Verified {
		p.locate.add(c, a, "folder", "Locate MP3…", "Measure an existing MP3 without allowing replacement or deletion", p.root.exporting == nil, func() {
			path, err := chooseMP3()
			if err == nil && path == "" {
				return
			}
			if err == nil {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				var m review.MP3Measurement
				m, err = render.MeasureMP3(ctx, &s, path)
				if err == nil {
					draft.details.MP3 = m
					draft.change()
				}
			}
			if err != nil {
				p.root.notice = "Cannot measure MP3: " + err.Error()
			}
		})
	}
	if pub.MP3.Bytes == 0 {
		p.export.add(c, a, "audio", "Export MP3…", "Select MP3 and review export settings", p.root.exporting == nil, func() {
			if !slices.Contains(draft.details.Outputs, ".mp3") {
				draft.details.Outputs = append(draft.details.Outputs, ".mp3")
				draft.change()
			}
			p.root.openEpisode()
		})
	}
	settings, err := profile.Resolve(pub.Profile)
	doc := pub.Website
	var warnings []string
	if err != nil {
		warnings = append(warnings, err.Error())
	} else {
		doc, warnings = s.RefreshWebsite(settings.Website)
		draft.details.Website = doc
		if pub.MP3.Bytes == 0 && len(warnings) > 0 {
			warnings = warnings[1:] // The MP3 row gives the specific reason.
		}
	}
	if p.root.notice != "" {
		warnings = append(warnings, p.root.notice)
	}
	if len(warnings) > 0 {
		a.AddWidget(&p.warning)
	}
	label(&p.warning, strings.Join(warnings, "   ·   "), amber, 1, false)
	p.warning.SetMultiline(true)
	p.warning.SetWrapMode(bw.WrapModeNormal)
	monospace(&p.editor)
	p.editor.SetMultiline(true)
	p.editor.SetWrapMode(bw.WrapModeNormal)
	p.editor.SetSelectionVisibleWhenUnfocused(true)
	if current := p.editor.Value(); current != doc.Text {
		start, end := p.editor.Selection()
		p.editor.ForceSetValue(doc.Text)
		// Map each end independently. A selection can cross a generated field.
		offset := func(i int) int {
			if strings.HasPrefix(doc.Text, current[:i]) {
				return i
			}
			if strings.HasSuffix(doc.Text, current[i:]) {
				return len(doc.Text) - len(current[i:])
			}
			line := strings.Count(current[:i], "\n")
			column := i - strings.LastIndexByte(current[:i], '\n') - 1
			return p.editor.LineStartInBytes(line) + column
		}
		p.editor.SetSelection(offset(start), offset(end))
	}
	p.editor.OnValueChanged(func(_ *guigui.Context, value string, _ bool) {
		if value != doc.Text {
			doc.Text = value
			draft.details.Website = doc
			draft.change()
		}
	})
	p.copy.add(c, a, "copy", "Copy", "Copy the complete Markdown draft", doc.Text != "", func() {
		if copyText(p.editor.Value()) {
			p.root.notice = "Show Notes copied"
		} else {
			p.root.notice = "Cannot copy Show Notes"
		}
	})
	p.save.add(c, a, "save", "Save as…", "Save a new Markdown file", doc.Text != "", func() {
		name := pub.Number
		if n, err := strconv.Atoi(name); err != nil || n <= 0 {
			name = "episode"
		}
		path, err := chooseFile("Save Show Notes", name+".md")
		if err == nil && path == "" {
			return
		}
		if err == nil {
			err = writeNewFile(path, []byte(p.editor.Value()))
		}
		if err != nil {
			p.root.notice = "Cannot save draft: " + err.Error()
		} else {
			p.root.notice = "Saved " + filepath.Base(path)
		}
	})
	return nil
}

func (p *websitePanel) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	r := publicationBounds(c, b.Bounds())
	size := bw.LineHeight(c) + 2*bw.RoundedCornerRadius(c)
	x, y := r.Max.X, r.Min.Y
	p.save.place(l, image.Rect(x-4*u, y, x, y+size))
	p.copy.place(l, image.Rect(x-15*u/2, y, x-13*u/3, y+size))
	l.LayoutWidget(&p.heading, image.Rect(r.Min.X, y, r.Min.X+5*u, y+size))
	height := size
	if p.warning.Value() != "" {
		warning := image.Rect(r.Min.X+5*u, y, x-8*u, y+size)
		height = max(size, min(3*u, p.warning.Measure(c, guigui.FixedWidthConstraints(warning.Dx())).Y))
		warning.Max.Y = y + height
		l.LayoutWidget(&p.warning, warning)
	}
	y += height + u/3
	if !p.source.Verified {
		p.locate.place(l, image.Rect(x-5*u, y, x, y+size))
		x -= 5*u + u/3
	}
	if p.source.Measurement.Bytes == 0 {
		p.export.place(l, image.Rect(x-5*u, y, x, y+size))
		x -= 5*u + u/3
	}
	height = max(size, min(3*u, p.status.Measure(c, guigui.FixedWidthConstraints(x-r.Min.X)).Y))
	l.LayoutWidget(&p.status, image.Rect(r.Min.X, y, x, y+height))
	y += height
	r.Min.Y = y + u/2
	l.LayoutWidget(&p.editor, r)
}

func publicationBounds(c *guigui.Context, r image.Rectangle) image.Rectangle {
	u := bw.UnitSize(c)
	margin := max(5*u/4, (r.Dx()-38*u)/2)
	return image.Rect(r.Min.X+margin, r.Min.Y+3*u/4, r.Max.X-margin, r.Max.Y-3*u/4)
}
