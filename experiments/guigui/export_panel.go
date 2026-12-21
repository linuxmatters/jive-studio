package desktop

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
)

type exportPanel struct {
	guigui.DefaultWidget
	root                  *studio
	details               review.Publication
	mix                   review.Music
	destination, savedDir string
	job                   *exportJob
	previous              bool

	heading, status bw.Text
	statusTip       bw.TooltipArea
	done, export    tool
	channels        [2]tool
	fields          [5]struct {
		name  bw.Text
		input bw.TextInput
	}
	columns [3]bw.Text
	outputs guigui.WidgetSlice[*outputRow]
	preview exportPreview
}

type outputRow struct {
	guigui.DefaultWidget
	check              bw.Checkbox
	name, file, status bw.Text
	tip                bw.TooltipArea
}

var outputNames = map[string]string{
	".flac": "FLAC", ".wav": "WAV", ".mp3": "MP3", ".m4a": "AAC in M4A", ".opus": "Ogg Opus",
	".mp4": "MP4 video", ".png": "PNG thumbnail",
	".txt": "Plain text", ".md": "Markdown", ".vtt": "WebVTT captions",
	".chapters.json": "Podcast chapters", ".chapters.txt": "Video timestamps",
}

func (r *studio) showExport() {
	r.player.Pause()
	r.playing = false
	r.mode = exportingMix
	p := &r.exportPanel
	p.root, p.mix, p.details = r, r.session.Music, render.Details(r.session)
	p.destination = p.savedDir
	if p.destination == "" {
		p.destination = render.Destination(r.session)
	}
	p.previous = p.job != nil
	p.preview.scroll.ForceSetScrollOffset(0, 0)
	if p.job == nil {
		p.preview.tab = thumbnailTab
	} else {
		p.preview.tab = resultsTab
	}
	if r.exporting == nil {
		r.notice = ""
	}
}

func (p *exportPanel) close() {
	p.preview.stop()
	p.root.closePanel()
}

func (p *exportPanel) snapshot() review.Session {
	s := *p.root.session
	pub := p.details
	pub.Show, pub.Number = strings.TrimSpace(pub.Show), strings.TrimSpace(pub.Number)
	pub.Title, pub.Date = strings.TrimSpace(pub.Title), strings.TrimSpace(pub.Date)
	pub.Outputs = slices.Clone(pub.Outputs)
	s.Publication, s.Music = &pub, p.mix
	return s
}

func (p *exportPanel) save() bool {
	r := p.root
	next := p.snapshot()
	if err := next.Publication.Validate(); err != nil {
		r.notice = err.Error()
		return false
	}
	if err := next.Save(); err != nil {
		r.notice = "Could not save episode: " + err.Error()
		return false
	}
	channelsChanged := next.Music.Channels != r.session.Music.Channels
	if channelsChanged {
		r.editUndo = append(r.editUndo, r.decisions())
		r.editRedo = nil
	}
	r.session = &next
	if channelsChanged {
		r.remixInPlace(r.player.Position())
	}
	r.saveCountdown = 0
	p.savedDir = p.destination
	return true
}

// A render updates its own results even if the producer has returned to
// the transcript. It must not wait for a UI tick while Studio is minimised.
type exportJob struct {
	mu                      sync.Mutex
	revision                int
	files                   map[string]render.Result
	failure, folder, layout string
	pub                     review.Publication
}

func (j *exportJob) report(result render.Result) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.files[result.Suffix] = result
	j.revision++
}

func (p *exportPanel) start() {
	r := p.root
	if r.exporting != nil || !p.save() {
		return
	}
	p.preview.stop()
	p.preview.tab = resultsTab
	p.preview.scroll.ForceSetScrollOffset(0, 0)
	s := *r.session
	dir := p.destination
	job := &exportJob{
		files:  make(map[string]render.Result),
		folder: dir, pub: *s.Publication, layout: "Mono",
	}
	if s.Music.OutputChannels() == 2 {
		job.layout = "Stereo"
	}
	done := make(chan string, 1)
	p.job, p.previous, r.exporting = job, false, done
	r.notice = "Preparing the finished mix…"
	go func() {
		err := render.ExportEpisode(context.Background(), &s, dir, job.report)
		job.mu.Lock()
		defer job.mu.Unlock()
		var written, reviewCount int
		for ext, result := range job.files {
			if ext != "" && result.Err == nil && result.Progress == 1 {
				written++
				if result.Warning != "" {
					reviewCount++
				}
			}
		}
		total := len(s.Publication.Outputs)
		message := fmt.Sprintf("Exported %d of %d", written, total)
		if err != nil {
			if written == 0 && len(job.files) <= 1 {
				job.failure = err.Error()
			}
			message += "   ·   Check the export results"
		} else if reviewCount > 0 {
			message += fmt.Sprintf("   ·   %d to review", reviewCount)
		}
		job.revision++
		done <- message
	}()
}

func (p *exportPanel) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	if p.job != nil {
		p.job.mu.Lock()
		k.WriteInt(p.job.revision)
		p.job.mu.Unlock()
	}
	k.WriteInt(p.preview.tab)
	k.WriteBool(p.preview.loading != nil)
	k.WriteBool(p.preview.player != nil)
	k.WriteBool(p.preview.delay > 0)
	k.WriteString(p.destination)
}

func (p *exportPanel) change() {
	p.previous = p.job != nil
	p.root.notice = ""
	if p.preview.tab == resultsTab {
		p.preview.tab = thumbnailTab
	}
}

func (p *exportPanel) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	r := p.root
	busy := r.exporting != nil
	a.AddWidget(&p.heading)
	label(&p.heading, "Export episode", ink, 1.12, true)
	for i, name := range []string{"Mono", "Stereo"} {
		t := &p.channels[i]
		t.add(c, a, "", name, "Use "+name+" for playback and export", !busy, func() {
			p.mix.Channels = i + 1
			p.preview.stop()
			p.change()
		})
		t.button.SetToggleable(true)
		t.button.SetPressed(p.mix.OutputChannels() == i+1)
	}
	p.done.add(c, a, "", "Done", "Save episode details and return to the transcript. Esc discards unsaved changes.", true, func() {
		if busy || p.save() {
			p.close()
		}
	})

	values := [...]*string{&p.details.Show, &p.details.Number, &p.details.Date, &p.details.Title, &p.destination}
	for i, name := range []string{"Show", "Episode", "Date", "Title", "Destination"} {
		field := &p.fields[i]
		a.AddWidget(&field.name)
		a.AddWidget(&field.input)
		label(&field.name, name, ink, 1, true)
		field.input.SetValue(*values[i])
		field.input.SetVerticalAlign(bw.VerticalAlignMiddle)
		field.input.OnValueChanged(func(_ *guigui.Context, value string, _ bool) {
			if value == *values[i] {
				return
			}
			*values[i] = value
			p.change()
			if i != 4 {
				p.preview.stop()
				// Wait for a pause in typing before redrawing the full-size PNG.
				p.preview.delay = 10
			}
		})
		c.SetEnabled(&field.input, !busy)
	}
	p.fields[0].input.SetPlaceholder("Show name")
	p.fields[2].input.SetPlaceholder("YYYY-MM-DD")
	p.fields[3].input.SetPlaceholder("Episode title")
	p.fields[4].input.SetPlaceholder("Type a folder path or drop a folder here")
	s := p.snapshot()
	issue := r.musicIssue
	if !s.Synced() {
		issue = "Sync all microphones before export"
	} else if err := s.Publication.Validate(); issue == "" && err != nil {
		issue = err.Error()
	}
	canPlay := !busy && issue == ""
	if !filepath.IsAbs(p.destination) && issue == "" {
		issue = "Enter an absolute destination path"
	}
	n := len(p.details.Outputs)
	if n == 0 && issue == "" {
		issue = "Select the files to export"
	}
	text := fmt.Sprintf("Export %d files", n)
	if n == 1 {
		text = "Export 1 file"
	}
	if busy {
		text = "Exporting…"
	}
	p.export.add(c, a, "", text, "Save these details and write the selected files", !busy && issue == "", p.start)
	p.export.button.SetTintColor(voices[0])

	for i, name := range []string{"Format", "File name", "Status"} {
		a.AddWidget(&p.columns[i])
		label(&p.columns[i], name, subtle, 1, true)
	}
	p.columns[2].SetHorizontalAlign(bw.HorizontalAlignEnd)
	message, clr := r.notice, subtle
	if issue != "" {
		message, clr = issue, amber
	} else if message == "" {
		message = "Done saves details. Esc cancels."
	}
	results, active := p.files(c, a, *s.Publication, busy)
	if active != "" {
		message = active
	}
	a.AddWidget(&p.status)
	a.AddWidget(&p.statusTip)
	label(&p.status, message, clr, 1, false)
	p.status.SetEllipsisString("…")
	p.statusTip.SetText(message)
	p.preview.configure(c, a, s, canPlay, results)
	return nil
}

func (p *exportPanel) files(c *guigui.Context, a *guigui.ChildAdder, pub review.Publication, busy bool) (string, string) {
	var report strings.Builder
	var active, exportedBase string
	var warnings []string
	affected := make(map[string][]string)
	if p.job != nil {
		p.job.mu.Lock()
		defer p.job.mu.Unlock()
		exportedBase = p.job.pub.Base()
		if p.previous {
			fmt.Fprintf(&report, "Previous export   ·   %s\n%s\n\n", p.job.layout, p.job.folder)
		}
		if p.job.failure != "" {
			fmt.Fprintf(&report, "%s\n\n", p.job.failure)
		}
		if busy && p.job.files[""].Progress < 1 {
			active = "Preparing the finished mix…"
		}
		if mp3 := p.job.files[".mp3"]; mp3.Progress == 1 && mp3.Err == nil {
			fmt.Fprintf(&report, "MP3   ·   %d bytes   ·   %s\n\n", mp3.Bytes, exactClock(mp3.Duration.Milliseconds()))
		}
	}
	base := pub.Base()
	p.outputs.SetLen(len(render.Formats))
	for i, row := range p.outputs.All() {
		a.AddWidget(row)
		ext := render.Formats[i]
		chosen := slices.Contains(pub.Outputs, ext)
		name := outputNames[ext]
		file := base + ext
		row.check.SetValue(chosen)
		row.check.OnValueChanged(func(_ *guigui.Context, on bool) {
			p.change()
			if on {
				p.details.Outputs = append(p.details.Outputs, ext)
			} else {
				p.details.Outputs = slices.DeleteFunc(p.details.Outputs, func(s string) bool { return s == ext })
			}
		})
		c.SetEnabled(&row.check, !busy)
		if !busy {
			row.name.SetHotspotRanges([]bw.TextRange{{EndInBytes: len(name)}})
			row.name.OnHotspotDown(func(*guigui.Context, bw.TextRange) { row.check.SetValue(!chosen) })
		} else {
			row.name.SetHotspotRanges(nil)
		}
		text, clr := "", subtle
		if chosen {
			label(&row.name, name, ink, 1, true)
			text = "Ready"
		} else {
			label(&row.name, name, subtle, 1, false)
		}
		label(&row.file, file, subtle, 1, false)
		row.file.SetEllipsisString("…")
		row.tip.SetText(filepath.Join(p.destination, file))
		if p.job != nil && slices.Contains(p.job.pub.Outputs, ext) {
			result, ok := p.job.files[ext]
			state, tint := fileStatus(result, ok, busy)
			output := exportedBase + ext
			if p.previous {
				fmt.Fprintf(&report, "%s   ·   %s\n", output, state)
			} else {
				text, clr = state, tint
			}
			switch {
			case result.Err != nil:
				fmt.Fprintf(&report, "%s failed: %s\n\n", name, result.Err)
			case result.Warning != "":
				if affected[result.Warning] == nil {
					warnings = append(warnings, result.Warning)
				}
				affected[result.Warning] = append(affected[result.Warning], name)
			case busy && ok && result.Progress < 1:
				active = "Writing " + output + "…"
			}
		}
		label(&row.status, text, clr, 1, false)
		row.status.SetHorizontalAlign(bw.HorizontalAlignEnd)
	}
	// Plain text, Markdown and captions share the same gaps in speech.
	for _, warning := range warnings {
		fmt.Fprintf(&report, "%s\n%s\n\n", strings.Join(affected[warning], ", "), warning)
	}
	if p.job != nil && report.Len() == 0 {
		if busy {
			report.WriteString("Exporting to " + p.destination)
		} else {
			report.WriteString("Files saved in " + p.destination)
		}
	}
	return report.String(), active
}

func fileStatus(result render.Result, started, busy bool) (string, color.RGBA) {
	switch {
	case result.Err != nil:
		return "Failed", amber
	case result.Progress == 1 && result.Warning != "":
		return "Review", amber
	case result.Progress == 1:
		return "Saved", voices[0]
	case !busy:
		return "Not saved", amber
	case !started:
		return "Queued", subtle
	case result.Progress > 0:
		return fmt.Sprintf("%d%%", int(result.Progress*100)), ink
	default:
		return "Writing", ink
	}
}

func (o *outputRow) Build(_ *guigui.Context, a *guigui.ChildAdder) error {
	a.AddWidget(&o.check)
	a.AddWidget(&o.name)
	a.AddWidget(&o.file)
	a.AddWidget(&o.status)
	a.AddWidget(&o.tip)
	return nil
}

func (o *outputRow) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	r := b.Bounds()
	y := r.Min.Y + (r.Dy()-bw.LineHeight(c))/2
	l.LayoutWidget(&o.check, image.Rect(r.Min.X, y, r.Min.X+u, y+bw.LineHeight(c)))
	l.LayoutWidget(&o.name, image.Rect(r.Min.X+u, r.Min.Y, r.Min.X+6*u, r.Max.Y))
	file := image.Rect(r.Min.X+6*u, r.Min.Y, r.Max.X-3*u, r.Max.Y)
	l.LayoutWidget(&o.file, file)
	l.LayoutWidget(&o.tip, file)
	l.LayoutWidget(&o.status, image.Rect(file.Max.X, r.Min.Y, r.Max.X, r.Max.Y))
}

func (p *exportPanel) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	w, h := b.Bounds().Dx(), b.Bounds().Dy()
	box := func(x, y, width, height int) image.Rectangle {
		return image.Rect(x, y, x+width, y+height).Add(b.Bounds().Min)
	}
	top, size := 9*u/4, bw.LineHeight(c)+2*bw.RoundedCornerRadius(c)
	y := (top - size) / 2
	l.LayoutWidget(&p.heading, box(2*u, 0, 6*u, top))
	for i := range p.channels {
		p.channels[i].place(l, box(8*u+i*3*u, y, 11*u/4, size))
	}
	status := box(29*u/2, 0, w-19*u, top)
	l.LayoutWidget(&p.status, status)
	l.LayoutWidget(&p.statusTip, status)
	p.done.place(l, box(w-4*u, y, 13*u/4, size))
	foot := h - top + y
	l.LayoutWidget(&p.fields[4].name, box(u, foot, 4*u, size))
	l.LayoutWidget(&p.fields[4].input, box(5*u, foot, w-12*u, size))
	p.export.place(l, box(w-13*u/2, foot, 11*u/2, size))
	mid := w/2 - u
	left := mid - 2*u
	gap := min(u, max(u/3, (h-20*u)/8))
	y = top + gap
	field := func(i, x, width int) {
		l.LayoutWidget(&p.fields[i].name, box(x, y, width, u))
		l.LayoutWidget(&p.fields[i].input, box(x, y+u, width, size))
	}
	field(0, u, left-8*u)
	field(1, u+left-15*u/2, 5*u/2)
	field(2, u+left-9*u/2, 9*u/2)
	y += u + size + gap/2
	field(3, u, left)
	y += u + size + gap
	p.preview.layout(c, l, box(u, y, left, h-top-y-gap))

	right := mid + u/2
	end := w - u
	y = top + gap
	l.LayoutWidget(&p.columns[0], box(right+u, y, 5*u, u))
	l.LayoutWidget(&p.columns[1], box(right+6*u, y, end-right-9*u, u))
	l.LayoutWidget(&p.columns[2], box(end-3*u, y, 3*u, u))
	y += u + gap/2
	space := h - top - gap - y
	for i, row := range p.outputs.All() {
		r1, r2 := space*i/p.outputs.Len(), space*(i+1)/p.outputs.Len()
		l.LayoutWidget(row, box(right, y+r1, end-right, r2-r1))
	}
}

func (p *exportPanel) Draw(c *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	u := bw.UnitSize(c)
	r := b.Bounds()
	x := float32(r.Min.X + r.Dx()/2 - u)
	vector.StrokeLine(dst, x, float32(r.Min.Y+11*u/4), x, float32(r.Max.Y-11*u/4), 1, line, false)
}

func (p *exportPanel) Tick(_ *guigui.Context, _ *guigui.WidgetBounds) error {
	r := p.root
	if r.mode != exportingMix {
		return nil
	}
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		p.close()
		return nil
	case commandKey() && inpututil.IsKeyJustPressed(ebiten.KeyS):
		if r.exporting == nil && p.save() {
			r.saveProject()
		}
	}
	if dropped := ebiten.DroppedFiles(); dropped != nil && r.exporting == nil {
		entries, err := fs.ReadDir(dropped, ".")
		if err == nil && len(entries) == 1 && entries[0].IsDir() {
			if file, ok := entries[0].(ebiten.AbsPather); ok {
				p.change()
				p.destination = file.AbsPath()
				p.fields[4].input.ForceSetValue(p.destination)
			}
		} else {
			r.notice = "Drop one destination folder"
		}
	}
	p.preview.tick()
	return nil
}
