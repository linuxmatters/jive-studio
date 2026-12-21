package desktop

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/linuxmatters/jive-studio/internal/media"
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
	legacy                string
	live                  liveExport
	copyTimes             tool
	copying               <-chan timestampResult
	cancelCopy            context.CancelFunc
	captions              bw.Checkbox
	captionLabel          bw.Text
	embed                 bool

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
	automatic, running bool
	check              bw.Checkbox
	name, file, status bw.Text
	tip                bw.TooltipArea
}

var outputNames = map[string]string{
	".flac": "FLAC", ".wav": "WAV", ".mp3": "MP3", ".m4a": "AAC in M4A", ".opus": "Ogg Opus",
	".mp4": "MP4 video", ".png": "PNG thumbnail",
	".md": "Markdown", ".vtt": "WebVTT upload", ".chapters.json": "Feed chapters",
}

func legacyNotice(saved *review.Publication) string {
	if saved == nil {
		return ""
	}
	var notes []string
	if slices.Contains(saved.Outputs, ".png") && !slices.Contains(saved.Outputs, ".mp4") {
		notes = append(notes, "PNG now requires MP4.")
	}
	if slices.Contains(saved.Outputs, ".txt") {
		notes = append(notes, "For text, choose Markdown.")
	}
	if slices.Contains(saved.Outputs, ".chapters.txt") {
		notes = append(notes, "Use Copy timestamps instead of a file.")
	}
	return strings.Join(notes, " ")
}

func (r *studio) showExport() {
	r.player.Pause()
	r.playing = false
	r.mode = exportingMix
	p := &r.exportPanel
	p.root, p.mix, p.details = r, r.session.Music, render.Details(r.session)
	p.legacy, p.embed = legacyNotice(r.session.Publication), false
	p.destination = p.savedDir
	if p.destination == "" {
		p.destination = render.Destination(r.session)
	}
	p.previous = p.job != nil && r.exporting == nil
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
	p.stopCopy()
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
	p.legacy = ""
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
	live                    media.Progress
	active                  string
}

func (j *exportJob) report(result render.Result) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if result.Live.Stage != "" {
		// Repainting and sampling the latest measurement belong to the UI
		// clock. Do not rebuild the widget tree for each audio block.
		j.live = result.Live
		return
	}
	j.active = result.Suffix
	if result.Suffix != "" && result.Progress == 0 && result.Err == nil {
		j.live = media.Progress{Stage: "Preparing " + outputNames[result.Suffix], Started: time.Now()}
	}
	j.files[result.Suffix] = result
	j.revision++
}

func (p *exportPanel) advance() {
	p.job.mu.Lock()
	live := p.job.live
	p.job.mu.Unlock()
	p.live.update(live)
}

func (p *exportPanel) start() {
	r := p.root
	if r.exporting != nil || !p.save() {
		return
	}
	p.preview.stop()
	p.stopCopy()
	p.preview.tab = resultsTab
	p.preview.scroll.ForceSetScrollOffset(0, 0)
	s := *r.session
	dir := p.destination
	job := &exportJob{
		files:  make(map[string]render.Result),
		folder: dir, pub: *s.Publication, layout: "Mono",
		live: media.Progress{Stage: "Preparing master", Started: time.Now(), Channels: s.Music.OutputChannels()},
	}
	if s.Music.OutputChannels() == 2 {
		job.layout = "Stereo"
	}
	done := make(chan string, 1)
	p.job, p.previous, r.exporting = job, false, done
	p.advance()
	captions := p.embed
	r.notice = "Preparing the finished mix…"
	go func() {
		err := render.ExportEpisode(context.Background(), &s, dir, captions, job.report)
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
		total := len(render.Files(s.Publication.Outputs))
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
	k.WriteBool(p.copying != nil)
	k.WriteBool(p.root.exporting != nil)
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
	a.AddWidget(&p.heading)
	label(&p.heading, "Export episode", ink, 1.12, true)
	if r.exporting != nil {
		p.running(c, a)
		return nil
	}
	for i, name := range []string{"Mono", "Stereo"} {
		t := &p.channels[i]
		t.add(c, a, "", name, "Use "+name+" for playback and export", true, func() {
			p.mix.Channels = i + 1
			p.preview.stop()
			p.change()
		})
		t.button.SetToggleable(true)
		t.button.SetPressed(p.mix.OutputChannels() == i+1)
	}
	p.done.add(c, a, "", "Done", "Save episode details and return to the transcript. Esc discards unsaved changes.", true, func() {
		if p.save() {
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
	canPlay := issue == "" && p.copying == nil
	if !filepath.IsAbs(p.destination) && issue == "" {
		issue = "Enter an absolute destination path"
	}
	n := len(render.Files(p.details.Outputs))
	if n == 0 && issue == "" {
		issue = "Select the files to export"
	}
	text := fmt.Sprintf("Export %d files", n)
	if n == 1 {
		text = "Export 1 file"
	}
	p.export.add(c, a, "", text, "Save these details and write the selected files", p.copying == nil && issue == "", p.start)
	p.export.button.SetTintColor(voices[0])

	for i, name := range []string{"Format", "File name", "Status"} {
		a.AddWidget(&p.columns[i])
		label(&p.columns[i], name, subtle, 1, true)
		p.columns[i].SetHorizontalAlign(bw.HorizontalAlignStart)
	}
	p.columns[2].SetHorizontalAlign(bw.HorizontalAlignEnd)
	message, clr := r.notice, subtle
	if message == "" {
		switch {
		case p.legacy != "":
			message, clr = p.legacy, amber
		case issue != "":
			message, clr = issue, amber
		default:
			message = "Done saves details. Esc cancels."
		}
	}
	results := p.files(a, *s.Publication)
	p.copyTimes.add(c, a, "", "Copy timestamps", "Copy named chapters for a video description, with YouTube timing checks", canPlay, func() { p.copyTimestamps(s) })
	a.AddWidget(&p.captions)
	a.AddWidget(&p.captionLabel)
	video := slices.Contains(p.details.Outputs, ".mp4")
	c.SetEnabled(&p.captions, video)
	p.captions.SetValue(p.embed)
	p.captions.OnValueChanged(func(_ *guigui.Context, on bool) {
		p.embed = on
		p.change()
	})
	const caption = "Embed reviewed captions in MP4"
	label(&p.captionLabel, caption, ink, 1, false)
	p.captionLabel.SetHotspotRanges([]bw.TextRange{{EndInBytes: len(caption)}})
	p.captionLabel.OnHotspotDown(func(*guigui.Context, bw.TextRange) { p.captions.SetValue(!p.embed) })
	c.SetEnabled(&p.captionLabel, video)
	a.AddWidget(&p.status)
	a.AddWidget(&p.statusTip)
	label(&p.status, message, clr, 1, false)
	p.status.SetMultiline(true)
	p.status.SetWrapMode(bw.WrapModeNormal)
	p.status.SetEllipsisString("…")
	p.statusTip.SetText(message)
	p.preview.configure(c, a, s, canPlay, results)
	return nil
}

func (p *exportPanel) running(c *guigui.Context, a *guigui.ChildAdder) {
	j := p.job
	a.AddWidget(&p.live)
	p.done.add(c, a, "", "Close", "Return to editing while export continues", true, p.close)
	j.mu.Lock()
	active := j.active
	files := maps.Clone(j.files)
	j.mu.Unlock()
	base := j.pub.Base()
	title := "Finished mix"
	if active != "" {
		title = base + active
	}
	a.AddWidget(&p.status)
	label(&p.status, j.layout+"   ·   "+title, subtle, 1, false)
	p.status.SetMultiline(false)
	for i, text := range []string{"Files", "Status", j.folder} {
		a.AddWidget(&p.columns[i])
		label(&p.columns[i], text, subtle, 1, i < 2)
		p.columns[i].SetEllipsisString("…")
		p.columns[i].SetHorizontalAlign(bw.HorizontalAlignStart)
	}
	p.columns[1].SetHorizontalAlign(bw.HorizontalAlignEnd)
	extensions := render.Files(j.pub.Outputs)
	p.outputs.SetLen(len(extensions))
	for i, row := range p.outputs.All() {
		a.AddWidget(row)
		row.running = true
		ext := extensions[i]
		file := base + ext
		result, started := files[ext]
		state, tint := fileStatus(result, started, true)
		label(&row.file, file, ink, 1, ext == active)
		row.file.SetEllipsisString("…")
		row.tip.SetText(filepath.Join(j.folder, file))
		label(&row.status, state, tint, 1, false)
		row.status.SetHorizontalAlign(bw.HorizontalAlignEnd)
	}
}

func (p *exportPanel) files(a *guigui.ChildAdder, pub review.Publication) string {
	var report strings.Builder
	var exportedBase string
	var exported []string
	var warnings []string
	affected := make(map[string][]string)
	if p.job != nil {
		// The worker has sent its completion message. Results are immutable.
		exportedBase = p.job.pub.Base()
		exported = render.Files(p.job.pub.Outputs)
		if p.previous {
			fmt.Fprintf(&report, "Previous export   ·   %s\n%s\n\n", p.job.layout, p.job.folder)
		}
		if p.job.failure != "" {
			fmt.Fprintf(&report, "%s\n\n", p.job.failure)
		}
		if mp3 := p.job.files[".mp3"]; mp3.Progress == 1 && mp3.Err == nil {
			fmt.Fprintf(&report, "MP3   ·   %d bytes   ·   %s\n\n", mp3.Bytes, exactClock(mp3.Duration.Milliseconds()))
		}
		// Previous results follow the job, even if MP4 and its thumbnail
		// are no longer on the form.
		for _, ext := range exported {
			result, ok := p.job.files[ext]
			if p.previous {
				state, _ := fileStatus(result, ok, false)
				fmt.Fprintf(&report, "%s   ·   %s\n", exportedBase+ext, state)
			}
			switch {
			case result.Err != nil:
				fmt.Fprintf(&report, "%s failed: %s\n\n", outputNames[ext], result.Err)
			case result.Warning != "":
				if affected[result.Warning] == nil {
					warnings = append(warnings, result.Warning)
				}
				affected[result.Warning] = append(affected[result.Warning], outputNames[ext])
			}
		}
	}
	base := pub.Base()
	options := render.Formats
	if slices.Contains(pub.Outputs, ".mp4") {
		options = render.Files(options)
	}
	p.outputs.SetLen(len(options))
	for i, row := range p.outputs.All() {
		a.AddWidget(row)
		ext := options[i]
		row.running, row.automatic = false, ext == ".png"
		chosen := row.automatic || slices.Contains(pub.Outputs, ext)
		name := outputNames[ext]
		file := ""
		if chosen {
			file = base + ext
		}
		row.check.SetValue(chosen)
		row.check.OnValueChanged(func(_ *guigui.Context, on bool) {
			p.change()
			if on {
				p.details.Outputs = append(p.details.Outputs, ext)
			} else {
				p.details.Outputs = slices.DeleteFunc(p.details.Outputs, func(s string) bool { return s == ext })
				if ext == ".mp4" {
					p.embed = false
				}
			}
		})
		if !row.automatic {
			row.name.SetHotspotRanges([]bw.TextRange{{EndInBytes: len(name)}})
			row.name.OnHotspotDown(func(*guigui.Context, bw.TextRange) { row.check.SetValue(!chosen) })
		} else {
			row.name.SetHotspotRanges(nil)
		}
		text, clr := "", subtle
		if chosen {
			label(&row.name, name, ink, 1, true)
			text = "Ready"
			if row.automatic {
				text = "Included"
			}
		} else {
			label(&row.name, name, subtle, 1, false)
		}
		label(&row.file, file, subtle, 1, false)
		row.file.SetEllipsisString("…")
		row.tip.SetText("")
		if chosen {
			row.tip.SetText(filepath.Join(p.destination, file))
		}
		if !p.previous && slices.Contains(exported, ext) {
			result, ok := p.job.files[ext]
			text, clr = fileStatus(result, ok, false)
		}
		label(&row.status, text, clr, 1, false)
		row.status.SetHorizontalAlign(bw.HorizontalAlignEnd)
	}
	// Markdown and captions share the same gaps in speech.
	for _, warning := range warnings {
		fmt.Fprintf(&report, "%s\n%s\n\n", strings.Join(affected[warning], ", "), warning)
	}
	if p.job != nil && report.Len() == 0 {
		report.WriteString("Files saved in " + p.job.folder)
	}
	return report.String()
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
	default:
		return "Writing", ink
	}
}

func (o *outputRow) Build(_ *guigui.Context, a *guigui.ChildAdder) error {
	if !o.running {
		if !o.automatic {
			a.AddWidget(&o.check)
		}
		a.AddWidget(&o.name)
	}
	a.AddWidget(&o.file)
	a.AddWidget(&o.status)
	a.AddWidget(&o.tip)
	return nil
}

func (o *outputRow) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	r := b.Bounds()
	y := r.Min.Y + (r.Dy()-bw.LineHeight(c))/2
	file := image.Rect(r.Min.X, r.Min.Y, r.Max.X-3*u, r.Max.Y)
	if !o.running {
		if !o.automatic {
			l.LayoutWidget(&o.check, image.Rect(r.Min.X, y, r.Min.X+u, y+bw.LineHeight(c)))
		}
		file.Min.X += 6 * u
		l.LayoutWidget(&o.name, image.Rect(r.Min.X+u, r.Min.Y, file.Min.X, r.Max.Y))
	}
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
	p.done.place(l, box(w-4*u, y, 13*u/4, size))
	if p.root.exporting != nil {
		mid := w - max(11*u, w*3/10)
		l.LayoutWidget(&p.status, box(8*u, 0, w-13*u, top))
		l.LayoutWidget(&p.live, box(u/2, top+u/4, mid-u, h-2*top-u/2))
		x := mid + u/2
		width := w - x - u
		l.LayoutWidget(&p.columns[0], box(x, top+u/2, width-3*u, u))
		l.LayoutWidget(&p.columns[1], box(x+width-3*u, top+u/2, 3*u, u))
		l.LayoutWidget(&p.columns[2], box(u, h-top, w-2*u, top))
		step := min(3*u/2, (h-2*top-2*u)/p.outputs.Len())
		for i, row := range p.outputs.All() {
			l.LayoutWidget(row, box(x, top+3*u/2+i*step, width, step))
		}
		return
	}
	for i := range p.channels {
		p.channels[i].place(l, box(8*u+i*3*u, y, 11*u/4, size))
	}
	status := box(29*u/2, 0, w-19*u, top)
	l.LayoutWidget(&p.status, status)
	l.LayoutWidget(&p.statusTip, status)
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
	actions := h - top - gap - size
	space := actions - y - gap/2
	for i, row := range p.outputs.All() {
		r1, r2 := space*i/p.outputs.Len(), space*(i+1)/p.outputs.Len()
		l.LayoutWidget(row, box(right, y+r1, end-right, r2-r1))
	}
	centre := actions + (size-bw.LineHeight(c))/2
	l.LayoutWidget(&p.captions, box(right, centre, u, bw.LineHeight(c)))
	l.LayoutWidget(&p.captionLabel, box(right+u, actions, end-right-7*u, size))
	p.copyTimes.place(l, box(end-6*u, actions, 6*u, size))
}

func (p *exportPanel) Draw(c *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	u := bw.UnitSize(c)
	r := b.Bounds()
	x := float32(r.Min.X + r.Dx()/2 - u)
	if p.root.exporting != nil {
		x = float32(r.Max.X - max(11*u, r.Dx()*3/10))
	}
	vector.StrokeLine(dst, x, float32(r.Min.Y+11*u/4), x, float32(r.Max.Y-11*u/4), 1, line, false)
}

type timestampResult struct {
	text    []byte
	warning string
	err     error
}

// The finished arrangement needs the decoded recording lengths. Do that
// work off the input thread, then use Guigui's clipboard on the next tick.
func (p *exportPanel) copyTimestamps(s review.Session) {
	p.preview.stop()
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan timestampResult, 1)
	p.copying, p.cancelCopy = ready, cancel
	p.root.notice = "Calculating chapter times…"
	p.preview.workers.Go(func() {
		data, warning, err := render.Timestamps(ctx, &s)
		ready <- timestampResult{data, warning, err}
	})
}

func (p *exportPanel) stopCopy() {
	if p.cancelCopy != nil {
		p.cancelCopy()
		p.cancelCopy, p.copying = nil, nil
	}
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
	select {
	case result := <-p.copying:
		p.stopCopy()
		if result.err != nil {
			r.notice = "Cannot copy: " + result.err.Error()
			break
		}
		var lines bw.Text
		lines.SetMultiline(true)
		lines.SetValue(string(result.text))
		lines.SetSelection(0, len(result.text))
		if lines.Copy() {
			r.notice = "Timestamps copied. " + result.warning
		} else {
			r.notice = "Cannot copy timestamps to the clipboard"
		}
	default:
	}
	p.preview.tick()
	return nil
}
