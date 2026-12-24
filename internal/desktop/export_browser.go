package desktop

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// The receipts describe files on disk. The last job is separate: a failure
// can leave an older file intact, or no file at all.
type exportBrowser struct {
	open                    bool
	files                   []render.ExportedFile
	missing                 []string
	plan                    *render.ExportPlan
	deleting                *render.ExportedFile
	nextCheck               time.Time
	revision                int
	base, issue             string
	heading, folder, detail bw.Text
	path, tip               bw.TooltipArea
	columns                 [4]bw.Text
	rows                    guigui.WidgetSlice[*exportFileRow]
	back, skip, confirm     tool
}

type exportFileRow struct {
	guigui.DefaultWidget
	icon   bw.Image
	cells  [4]bw.Text
	tip    exportTip
	remove tool
}

// A normal tooltip measures its content without a width limit. Keep full
// paths, caption warnings and encoder errors readable in the small window.
type exportTip struct {
	area    bw.TooltipArea
	content guigui.WidgetWithPadding[*guigui.WidgetWithSize[*bw.Text]]
}

func (t *exportTip) set(c *guigui.Context, message string) {
	if len(message) < 80 {
		t.area.SetContent(nil)
		t.area.SetText(message)
		return
	}
	box := t.content.Widget()
	text := box.Widget()
	text.SetMultiline(true)
	text.SetWrapMode(bw.WrapModeNormal)
	text.SetValue(message)
	box.SetFixedWidth(20 * bw.UnitSize(c))
	t.content.SetPadding(bw.TooltipTextPadding(c))
	t.area.SetContent(&t.content)
}

func (b *exportBrowser) contains(ext string) bool {
	return slices.ContainsFunc(b.files, func(f render.ExportedFile) bool { return f.Suffix == ext })
}

func (p *exportPanel) refreshFiles() {
	b := &p.browser
	s := p.snapshot()
	b.base = s.Publication.Base()
	b.nextCheck = time.Now().Add(time.Second)
	var files []render.ExportedFile
	issue := ""
	if filepath.IsAbs(p.destination) {
		var err error
		files, err = render.ExportedFiles(&s, p.destination)
		if err != nil {
			issue = err.Error()
		}
	}
	var missing []string
	for _, track := range p.root.session.Tracks {
		if p.root.session.ProjectPath() != "" {
			break // A saved project holds its own audio.
		}
		if info, err := os.Stat(track.File); err != nil || !info.Mode().IsRegular() {
			missing = append(missing, track.File)
		}
	}
	if issue != b.issue || !slices.Equal(files, b.files) || !slices.Equal(missing, b.missing) {
		b.revision++
	}
	b.files, b.issue, b.missing = files, issue, missing
	if len(files) == 0 {
		b.open = false
	}
}

func (p *exportPanel) deleteFile() {
	b := &p.browser
	f := *b.deleting
	b.deleting = nil
	s := p.snapshot()
	if err := render.DeleteExport(&s, f); err != nil {
		b.open = false
		p.root.notice = locale.Say(i18n.Message{ID: "cannot-delete", Other: "Cannot delete {{.File}}: {{.Error}}"}, locale.With{"File": filepath.Base(f.Path), "Error": err})
	} else {
		p.root.notice = locale.Say(i18n.Message{ID: "deleted", Other: "Deleted {{.File}}"}, locale.With{"File": filepath.Base(f.Path)})
		if f.Suffix == ".mp3" {
			p.forgetMP3(f)
		}
	}
	p.refreshFiles()
}

func (p *exportPanel) lastResults(base string) map[string]render.Result {
	if p.job == nil || p.job.folder != p.destination || base != p.job.pub.Base() {
		return nil
	}
	return p.job.files
}

func resultIssue(result render.Result) string {
	if result.Err != nil {
		return result.Err.Error()
	}
	return result.Warning
}

func (j *exportJob) summary(err error) string {
	var saved, replaced, skipped, failed, warnings int
	for _, ext := range j.pub.Outputs {
		r := j.files[ext]
		switch {
		case r.Err != nil:
			failed++
		case r.Skipped:
			skipped++
		case r.Replaced:
			replaced++
		case r.Progress == 1:
			saved++
		}
		if r.Warning != "" {
			warnings++
		}
	}
	thumb, hasThumb := j.files[".png"]
	if err != nil && saved+replaced == 0 {
		j.failure = err.Error()
		if failed == 1 {
			for ext, r := range j.files {
				if r.Err != nil {
					j.failure = fmt.Sprintf("%s: %v", outputName(ext), r.Err)
				}
			}
		}
		return j.failure
	}
	var parts []string
	for _, result := range []struct {
		count int
		text  i18n.Message
	}{
		{saved, i18n.Message{
			ID:          "files-saved",
			Description: "A count of files that Studio saved.",
			One:         "{{.Count}} saved",
			Other:       "{{.Count}} saved",
		}},
		{replaced, i18n.Message{
			ID:          "files-replaced",
			Description: "A count of files that Studio replaced.",
			One:         "{{.Count}} replaced",
			Other:       "{{.Count}} replaced",
		}},
		{skipped, i18n.Message{
			ID:          "files-skipped",
			Description: "A count of files that Studio did not write.",
			One:         "{{.Count}} skipped",
			Other:       "{{.Count}} skipped",
		}},
		{failed, i18n.Message{
			ID:          "files-failed",
			Description: "A count of files that Studio could not write.",
			One:         "{{.Count}} failed",
			Other:       "{{.Count}} failed",
		}},
		{warnings, i18n.Message{
			ID:          "files-to-review",
			Description: "A count of files with a warning that the producer must read.",
			One:         "{{.Count}} to review",
			Other:       "{{.Count}} to review",
		}},
	} {
		if result.count > 0 {
			parts = append(parts, locale.Say(result.text, locale.With{"Count": result.count}))
		}
	}
	video := j.files[".mp4"]
	if hasThumb {
		switch {
		case thumb.Err != nil:
			parts = append(parts, locale.Say(i18n.Message{ID: "thumbnail-failed", Other: "Thumbnail failed"}))
		case thumb.Skipped && !video.Skipped:
			parts = append(parts, locale.Say(i18n.Message{ID: "thumbnail-skipped", Other: "Thumbnail skipped"}))
		case thumb.Replaced && !video.Replaced:
			parts = append(parts, locale.Say(i18n.Message{ID: "thumbnail-replaced", Other: "Thumbnail replaced"}))
		case thumb.Progress == 1 && video.Skipped:
			parts = append(parts, locale.Say(i18n.Message{ID: "thumbnail-saved", Other: "Thumbnail saved"}))
		}
	}
	return facts(parts...)
}

func (p *exportPanel) buildBrowser(c *guigui.Context, a *guigui.ChildAdder) {
	b := &p.browser
	plan := b.plan
	browsing := plan == nil && b.deleting == nil
	title, back := locale.Say(exportedFilesText), locale.Say(i18n.Message{
		ID:          "back",
		Description: "A button that returns to the page before.",
		Other:       "Back",
	})
	files := b.files
	detail := p.root.notice
	switch {
	case plan != nil:
		title, back, files = locale.Say(i18n.Message{ID: "existing-files", Other: "Existing files"}), locale.Say(cancelText), plan.Collisions
		detail = locale.Say(i18n.Message{
			ID:    "replace-the-listed-exports-or-keep-the-existing",
			Other: "Replace the listed exports or keep the existing files.",
		})
		canReplace := slices.ContainsFunc(files, func(f render.ExportedFile) bool { return f.Protected == "" })
		if slices.ContainsFunc(files, func(f render.ExportedFile) bool { return f.Protected != "" }) {
			detail = locale.Say(i18n.Message{
				ID:    "protected-files-will-always-be-skipped",
				Other: "Protected files will always be skipped.",
			})
		}
		b.skip.add(c, a, "", locale.Say(i18n.Message{ID: "skip-existing", Other: "Skip existing"}), locale.Say(i18n.Message{ID: "write-only-missing-files", Other: "Write only missing files"}), true, func() { p.run(plan, render.SkipExisting) })
		b.confirm.add(c, a, "", locale.Say(i18n.Message{
			ID:          "replace-files",
			Description: "A button that overwrites the exported files.",
			Other:       "Replace",
		}), locale.Say(i18n.Message{
			ID:    "replace-only-the-listed-exports",
			Other: "Replace only the listed exports",
		}), canReplace, func() { p.run(plan, render.Replace) })
	case b.deleting != nil:
		title, back, files = locale.Say(i18n.Message{
			ID:          "delete-file-ask",
			Description: "The heading of a question.",
			Other:       "Delete file?",
		}), locale.Say(cancelText), []render.ExportedFile{*b.deleting}
		detail = locale.Say(i18n.Message{ID: "permanently-delete", Other: "Permanently delete {{.File}}?"}, locale.With{"File": filepath.Base(b.deleting.Path)})
		b.confirm.add(c, a, "remove", locale.Say(i18n.Message{ID: "delete", Description: "A button that deletes a file.", Other: "Delete"}), detail, true, p.deleteFile)
	}
	b.confirm.tint(c, theme.warning.fill)
	b.back.add(c, a, "", back, withKeys(back, locale.Say(keyEscapeText)), true, func() { p.back() })
	a.AddWidget(&b.heading)
	a.AddWidget(&b.folder)
	a.AddWidget(&b.path)
	label(&b.heading, title, theme.ink, 1.12, true)
	label(&b.folder, p.destination, theme.subtle, 1, false)
	b.folder.SetEllipsisString("…")
	b.path.SetText(p.destination)
	for i, name := range []string{locale.Say(i18n.Message{ID: "filename", Other: "Filename"}), locale.Say(i18n.Message{ID: "column-size", Description: "The size of a file.", Other: "Size"}), locale.Say(i18n.Message{
		ID:          "column-modified",
		Description: "When the file last changed.",
		Other:       "Modified",
	}), locale.Say(statusText)} {
		a.AddWidget(&b.columns[i])
		label(&b.columns[i], name, theme.subtle, 1, true)
	}
	last := p.lastResults(p.details.Base())
	b.rows.SetLen(len(files))
	for i, row := range b.rows.All() {
		f := files[i]
		name, state, tint := filepath.Base(f.Path), locale.Say(onDiskText), theme.subtle
		glyph := "audio"
		switch f.Suffix {
		case ".mp4":
			glyph = "video"
		case ".png":
			glyph = "picture"
			if i > 0 && files[i-1].Suffix == ".mp4" {
				name = "↳  " + name
			}
		case ".md", ".vtt", ".chapters.json":
			glyph = "document"
		case ".mp3":
			if browsing {
				detail = facts("MP3", locale.Say(i18n.Message{ID: "file-bytes", One: "{{.Count}} byte", Other: "{{.Count}} bytes"}, locale.With{"Count": f.Bytes}))
				if f.Duration > 0 {
					detail = facts(detail, exactClock(f.Duration.Milliseconds()))
				}
			}
		}
		switch {
		case f.Protected != "":
			state, tint = locale.Say(i18n.Message{
				ID:          "protected",
				Description: "Studio does not replace this file.",
				Other:       "Protected: {{.Reason}}",
			}, locale.With{"Reason": f.Protected}), theme.warning.text
		case plan != nil:
			state = locale.Say(i18n.Message{
				ID:          "can-replace",
				Description: "Studio may overwrite this file.",
				Other:       "Can replace",
			})
		case b.deleting != nil:
			state, tint = locale.Say(i18n.Message{ID: "selected-for-deletion", Other: "Selected for deletion"}), theme.warning.text
		default:
			if r, ok := last[f.Suffix]; ok {
				state, tint = fileStatus(r, true, false)
				if issue := resultIssue(r); issue != "" {
					state = fmt.Sprintf("%s: %s", state, issue)
				}
			}
		}
		a.AddWidget(&row.icon)
		row.icon.SetImage(icon(c, glyph, nil))
		modified := f.Modified.Local().Format("2006-01-02  15:04:05")
		size := passSize(f.Bytes)
		if f.Modified.IsZero() {
			modified, size = "", ""
		}
		for col, value := range []string{name, size, modified, state} {
			a.AddWidget(&row.cells[col])
			clr := theme.ink
			if col == 3 {
				clr = tint
			}
			label(&row.cells[col], value, clr, 1, false)
			row.cells[col].SetEllipsisString("…")
		}
		a.AddWidget(&row.tip.area)
		row.tip.set(c, f.Path+"\n"+state)
		if browsing {
			row.remove.add(c, a, "remove", locale.Say(deleteAskText), locale.Say(i18n.Message{ID: "delete-file", Other: "Delete {{.File}}"}, locale.With{"File": name}), true, func() { b.deleting = &f })
		}
	}
	a.AddWidget(&b.detail)
	a.AddWidget(&b.tip)
	label(&b.detail, detail, theme.ink, 1, false)
	b.detail.SetMultiline(true)
	b.detail.SetWrapMode(bw.WrapModeNormal)
	b.detail.SetEllipsisString("…")
	b.tip.SetText(detail)
}

func (p *exportPanel) layoutBrowser(c *guigui.Context, bounds image.Rectangle, l *guigui.ChildLayouter) {
	b := &p.browser
	u := bw.UnitSize(c)
	w, h := bounds.Dx(), bounds.Dy()
	box := func(x, y, width, height int) image.Rectangle {
		return image.Rect(x, y, x+width, y+height).Add(bounds.Min)
	}
	top, size := 7*u/4, bw.LineHeight(c)+2*bw.RoundedCornerRadius(c)
	heading := wide(c, 6*u, &b.heading)
	l.LayoutWidget(&b.heading, box(u, 0, heading, top))
	path := box(u+heading, 0, w-2*u-heading, top)
	l.LayoutWidget(&b.folder, path)
	l.LayoutWidget(&b.path, path)
	right := w - u
	browsing := b.plan == nil && b.deleting == nil
	remove := 4 * u
	if browsing {
		for _, row := range b.rows.All() {
			remove = wide(c, remove, &row.remove.button)
		}
		right -= remove + u/2
	}
	x := [...]int{2 * u, 2*u + w/4, 2*u + w/4 + 4*u, 2*u + w/4 + 11*u, right}
	for i := range b.columns {
		l.LayoutWidget(&b.columns[i], box(x[i], top, x[i+1]-x[i], u))
	}
	step := size + u/8
	for i, row := range b.rows.All() {
		y := top + u + i*step
		l.LayoutWidget(&row.icon, box(u, y+(size-bw.LineHeight(c))/2, bw.LineHeight(c), bw.LineHeight(c)))
		for col := range row.cells {
			l.LayoutWidget(&row.cells[col], box(x[col], y, x[col+1]-x[col]-u/3, size))
		}
		l.LayoutWidget(&row.tip.area, box(u, y, right-u, size))
		if browsing {
			row.remove.place(l, box(w-u-remove, y, remove, size))
		}
	}
	xEnd, y := w-u, h-9*u/8-size/2
	if !browsing {
		width := wide(c, 4*u, &b.confirm.button)
		b.confirm.place(l, box(xEnd-width, y, width, size))
		xEnd -= width + u/2
		if b.plan != nil {
			width = wide(c, 5*u, &b.skip.button)
			b.skip.place(l, box(xEnd-width, y, width, size))
			xEnd -= width + u/2
		}
	}
	back := wide(c, 4*u, &b.back.button)
	b.back.place(l, box(xEnd-back, y, back, size))
	detail := box(u, h-9*u/4, xEnd-back-3*u/2, 9*u/4)
	l.LayoutWidget(&b.detail, detail)
	l.LayoutWidget(&b.tip, detail)
}
