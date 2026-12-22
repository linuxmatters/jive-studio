package desktop

import (
	"fmt"
	"image"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
)

type websitePanel struct {
	guigui.DefaultWidget
	root       *studio
	editor     bw.TextInput
	status     bw.Text
	copy, save tool
	mp3Path    string
}

func copyText(value string) bool {
	var lines bw.Text
	lines.SetMultiline(true)
	lines.SetValue(value)
	lines.SetSelection(0, len(value))
	return lines.Copy()
}

// Save only the measurement. The producer can have an unfinished edit in
// Show, and the current mix need not be the one that just finished.
func (p *exportPanel) setMP3(path string, measurement review.MP3Measurement) {
	r := p.root
	r.showPanel.website.mp3Path = path
	p.details.MP3 = measurement
	next := *r.session
	pub := *next.Publication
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
		p.setMP3(path, review.MP3Measurement{Key: key, Bytes: result.Bytes, Duration: result.Duration, Modified: f.Modified.UnixNano()})
	}
}

func (p *exportPanel) forgetMP3(path string) {
	if p.details.MP3.Bytes != 0 && path == p.root.showPanel.website.mp3Path {
		p.setMP3("", review.MP3Measurement{})
	}
}

func (p *websitePanel) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	a.AddWidget(&p.editor)
	a.AddWidget(&p.status)
	draft := &p.root.exportPanel
	s := draft.snapshot()
	pub := s.Publication
	settings, err := profile.Resolve(pub.Profile)
	doc := pub.Website
	var warnings []string
	if err != nil {
		warnings = append(warnings, err.Error())
	} else {
		if m := pub.MP3; m.Bytes > 0 && p.mp3Path != "" {
			f, ok := render.VerifiedMP3(&s, p.mp3Path)
			if !ok || f.Bytes != m.Bytes || f.Modified.UnixNano() != m.Modified {
				pub.MP3.Key = ""
			}
		}
		doc, warnings = s.RefreshWebsite(settings.Website)
		if pub.MP3.Bytes > 0 && p.mp3Path == "" {
			warnings = append(warnings, "No local MP3 record")
		}
	}
	p.editor.SetMultiline(true)
	p.editor.SetWrapMode(bw.WrapModeNormal)
	if current := p.editor.Value(); current != doc.Text {
		start, end := p.editor.Selection()
		p.editor.ForceSetValue(doc.Text)
		// Keep a caret in the notes in place when the header grows.
		if current != "" && strings.HasSuffix(doc.Text, current[start:]) {
			delta := len(doc.Text) - len(current)
			p.editor.SetSelection(start+delta, end+delta)
		} else {
			p.editor.SetSelection(start, end)
		}
	}
	p.editor.OnValueChanged(func(_ *guigui.Context, value string, _ bool) {
		if value != doc.Text {
			doc.Text = value
			draft.details.Website = doc
			draft.change()
		}
	})
	message, colour := fmt.Sprintf("MP3: %d bytes", pub.MP3.Bytes), subtle
	if len(warnings) > 0 {
		message, colour = strings.Join(warnings, "   ·   "), amber
	}
	label(&p.status, message, colour, 1, false)
	p.status.SetMultiline(true)
	p.status.SetWrapMode(bw.WrapModeNormal)
	p.copy.add(c, a, "copy", "Copy", "Copy the complete Markdown draft", doc.Text != "", func() {
		if copyText(p.editor.Value()) {
			p.root.notice = "Website draft copied"
		} else {
			p.root.notice = "Cannot copy website draft"
		}
	})
	p.save.add(c, a, "save", "Save as…", "Save a new Markdown file", doc.Text != "", func() {
		name := pub.Number
		if n, err := strconv.Atoi(name); err != nil || n <= 0 {
			name = "episode"
		}
		path, err := chooseFile("Save website draft", name+".md")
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
	u, r := bw.UnitSize(c), b.Bounds()
	y := r.Min.Y + 3*u/2
	l.LayoutWidget(&p.status, image.Rect(r.Min.X, r.Min.Y, r.Max.X-9*u, y))
	p.copy.place(l, image.Rect(r.Max.X-17*u/2, r.Min.Y, r.Max.X-5*u, y))
	p.save.place(l, image.Rect(r.Max.X-9*u/2, r.Min.Y, r.Max.X, y))
	l.LayoutWidget(&p.editor, image.Rect(r.Min.X, y+u/2, r.Max.X, r.Max.Y))
}
