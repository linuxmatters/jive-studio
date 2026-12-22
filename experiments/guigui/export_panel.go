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
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
)

type exportPanel struct {
	guigui.DefaultWidget
	root          *studio
	details       review.Publication
	channelChoice int
	dirty         bool
	destination   string
	job           *exportJob
	browser       exportBrowser
	legacy        string
	live          liveExport
	copyTimes     tool
	copying       <-chan timestampResult
	cancelCopy    context.CancelFunc
	captions      bw.Checkbox
	captionLabel  bw.Text
	embed         bool

	heading, status bw.Text
	reasons         bw.Text
	reasonScroll    bw.Panel
	reasonHeight    int
	programmeIssues []exportReason
	chapterIssues   []exportReason
	statusTip       exportTip
	export, browse  tool
	channels        [2]tool
	folderLabel     bw.Text
	folder          bw.TextInput
	columns         [3]bw.Text
	outputs         guigui.WidgetSlice[*outputRow]
	preview         exportPreview
}

type outputRow struct {
	guigui.DefaultWidget
	running            bool
	check              bw.Checkbox
	name, file, status bw.Text
	tip                exportTip
}

var outputNames = map[string]string{
	".flac": "FLAC", ".wav": "WAV", ".mp3": "MP3", ".m4a": "AAC in M4A", ".opus": "Ogg Opus",
	".mp4": "MP4 video", ".png": "Video thumbnail",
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

func (r *studio) initPublication() {
	p := &r.exportPanel
	p.root, p.details = r, render.Details(r.session)
	p.legacy = legacyNotice(r.session.Publication)
	p.destination = render.Destination(r.session)
	r.showPanel.website.mp3Path = render.RecordedMP3(r.session)
	p.preview.tab = thumbnailTab
}

func (p *exportPanel) open() {
	p.embed = false
	p.browser.open, p.browser.plan, p.browser.deleting = false, nil, nil
	p.checkProgramme()
	if p.root.exporting == nil {
		p.refreshFiles()
	}
}

func (p *exportPanel) back() bool {
	if !p.browser.open {
		return false
	}
	p.browser.open = p.browser.deleting != nil
	p.browser.plan, p.browser.deleting = nil, nil
	p.refreshFiles()
	return true
}

func (p *exportPanel) snapshot() review.Session {
	s := *p.root.session
	pub := p.details
	pub.Show, pub.Number = strings.TrimSpace(pub.Show), strings.TrimSpace(pub.Number)
	pub.Title, pub.Date = strings.TrimSpace(pub.Title), strings.TrimSpace(pub.Date)
	pub.Outputs = slices.Clone(pub.Outputs)
	s.Publication = &pub
	// Order and Undo can change the arrangement while the draft is open.
	if p.channelChoice != 0 {
		s.Music.Channels = p.channelChoice
	}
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
	p.saved(&next)
	return true
}

func (p *exportPanel) saved(next *review.Session) {
	r := p.root
	channelsChanged := next.Music.Channels != r.session.Music.Channels
	if channelsChanged {
		r.editUndo = append(r.editUndo, r.decisions())
		r.editRedo = nil
	}
	r.session = next
	if channelsChanged {
		r.remixInPlace(r.player.Position())
	}
	r.saveCountdown = 0
	p.channelChoice, p.dirty = 0, false
	p.legacy = ""
}

// A render updates its own results even if the producer has returned to
// the transcript. It must not wait for a UI tick while Studio is minimised.
type exportJob struct {
	mu                      sync.Mutex
	revision                int
	files                   map[string]render.Result
	replacing               []render.ExportedFile
	failure, folder, layout string
	pub                     review.Publication
	mp3Key                  string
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
	if !result.Skipped {
		j.active = result.Suffix
		if result.Suffix != "" && result.Progress == 0 && result.Err == nil {
			j.live = media.Progress{Stage: "Preparing " + outputNames[result.Suffix], Started: time.Now()}
		}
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

type exportReason struct {
	message, action string
	fix             func(*guigui.Context)
}

func (p *exportPanel) orderIssue(message string, row int) exportReason {
	return exportReason{message, "Order", func(*guigui.Context) {
		p.root.musicPanel.row = row
		p.root.showMusic()
	}}
}

func (p *exportPanel) exportWarnings(s *review.Session) []exportReason {
	var warnings []exportReason
	add := func(clip *review.Clip, row int, label string) {
		if clip != nil && clip.Cue == -1 {
			warnings = append(warnings, p.orderIssue(label+": speech starts automatically at clip end.", row))
		}
	}
	m := s.Music
	add(m.Intro, introRow, "Intro")
	for _, i := range m.BreakOrder() {
		b := m.Breaks[i]
		if !b.Advert {
			add(b.EffectiveClip(m), firstBreakRow+i, m.BreakLabel(i))
		}
	}
	return warnings
}

func (p *exportPanel) breakIssues(err error) []exportReason {
	m := p.root.session.Music
	problems := []error{err}
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		problems = joined.Unwrap()
	}
	var issues []exportReason
	for _, problem := range problems {
		message, row := problem.Error(), introRow
		for i := range m.Breaks {
			if strings.HasPrefix(message, m.BreakLabel(i)+":") {
				row = firstBreakRow + i
				break
			}
		}
		issues = append(issues, p.orderIssue(message, row))
	}
	return issues
}

// Check file contents and the retained programme on entering Export, not
// on every rebuild while the producer types a destination.
func (p *exportPanel) checkProgramme() {
	r := p.root
	s := r.session
	p.programmeIssues, p.chapterIssues = nil, nil
	_, profileErr := profile.Resolve(p.details.Profile)
	clips := s.Music.Clips()
	for row, err := range s.Music.CheckClips(context.Background()) {
		// Unlocking one profile repairs every clip it supplies.
		if err != nil && (profileErr == nil || clips[row].Profile != p.details.Profile) {
			p.programmeIssues = append(p.programmeIssues, p.orderIssue(err.Error(), row))
		}
	}
	if !s.Synced() {
		for i, cue := range s.CueFrames {
			if cue == nil {
				p.programmeIssues = append(p.programmeIssues, exportReason{
					"Set a sync point on " + names[i], "Edit", func(*guigui.Context) {
						r.switchWorkspace(editing)
						r.jumpToCue(i)
					},
				})
			}
		}
		return
	}
	start, end := r.programme()
	edits := []render.Edit{{Start: 0, End: start, Speaker: -1}, {Start: end, End: r.length, Speaker: -1}}
	for _, cut := range s.Cuts {
		edits = append(edits, render.Edit{Start: s.OriginFrame + cut.StartFrame, End: s.OriginFrame + cut.EndFrame, Speaker: cut.MuteTrack - 1})
	}
	parts, frames := render.Plan(r.length, len(s.Tracks), playbackRate, edits)
	if frames == 0 {
		p.programmeIssues = append(p.programmeIssues, exportReason{"Restore some programme audio", "Edit", func(*guigui.Context) { r.switchWorkspace(editing) }})
		return
	}
	mix, err := render.Arrange(s, parts, playbackRate)
	if err != nil {
		p.programmeIssues = append(p.programmeIssues, p.breakIssues(err)...)
		return
	}
	if profileErr == nil && len(p.programmeIssues) == 0 && r.musicIssue != "" {
		// Retry a file restored on disk since the last playback check.
		r.remixInPlace(r.player.Position())
		if r.musicIssue != "" {
			p.programmeIssues = append(p.programmeIssues, p.orderIssue(r.musicIssue, introRow))
		}
	}
	if _, _, err := render.Document(s, mix, playbackRate, ".chapters.json"); err != nil {
		p.chapterIssues = p.breakIssues(err)
	}
}

func (p *exportPanel) blockers(pub *review.Publication, profileErr error) ([]exportReason, bool) {
	r := p.root
	show := &r.showPanel
	var issues []exportReason
	if profileErr != nil {
		issues = append(issues, exportReason{profileErr.Error(), "Podcast profiles", func(*guigui.Context) {
			r.switchWorkspace(editingShow)
			r.resumeInput = false
			show.root = r
			show.profiles.open(show)
		}})
	}
	if err := pub.ValidateNumber(); err != nil {
		issues = append(issues, exportReason{err.Error(), "Show", func(*guigui.Context) {
			show.tab = showEpisode
			r.workspaceInput[editingShow] = &show.number.input
			r.switchWorkspace(editingShow)
		}})
	}
	if err := pub.ValidateDate(); err != nil {
		issues = append(issues, exportReason{err.Error(), "Show", func(*guigui.Context) {
			show.tab = showEpisode
			r.switchWorkspace(editingShow)
			r.resumeInput = false
			show.picker.open(p, true)
		}})
	}
	issues = append(issues, p.programmeIssues...)
	for _, file := range p.browser.missing {
		issues = append(issues, exportReason{"Restore the original recording at " + file, "Check again", func(*guigui.Context) { p.refreshFiles() }})
	}
	canPlay := len(issues) == 0 && p.copying == nil
	if slices.Contains(pub.Outputs, ".chapters.json") {
		issues = append(issues, p.chapterIssues...)
	}
	folder := p.browser.issue
	if !filepath.IsAbs(p.destination) {
		folder = "Enter an absolute folder path or drop a folder here."
	}
	if folder != "" {
		issues = append(issues, exportReason{folder, "Destination", func(c *guigui.Context) { c.SetFocused(&p.folder, true) }})
	}
	if len(pub.Outputs) == 0 {
		issues = append(issues, exportReason{"Select at least one format.", "Choose FLAC", func(*guigui.Context) {
			p.outputs.At(slices.Index(render.Formats, ".flac")).check.SetValue(true)
		}})
	}
	for i, ext := range pub.Outputs {
		if !slices.Contains(render.Formats, ext) || slices.Contains(pub.Outputs[:i], ext) {
			issues = append(issues, exportReason{fmt.Sprintf("Invalid output selection %q", ext), "Remove", func(*guigui.Context) {
				p.details.Outputs = slices.Delete(p.details.Outputs, i, i+1)
				p.change()
			}})
		}
	}
	return issues, canPlay
}

func (p *exportPanel) explain(a *guigui.ChildAdder, blockers, warnings []exportReason) {
	var text strings.Builder
	var styles bw.TextStyles
	var links []bw.TextRange
	reasons := slices.Concat(blockers, warnings)
	for i, reason := range reasons {
		if i > 0 {
			text.WriteByte('\n')
		}
		if i < len(blockers) {
			text.WriteString("Required   ")
		} else {
			text.WriteString("Warning   ")
		}
		start := text.Len()
		text.WriteString(reason.action)
		styles.SetUnderlineInRange(start, text.Len(), true)
		styles.SetColorInRange(start, text.Len(), voices[0])
		text.WriteString("   ")
		text.WriteString(reason.message)
		links = append(links, bw.TextRange{StartInBytes: start, EndInBytes: text.Len()})
	}
	if p.copying != nil {
		if text.Len() != 0 {
			text.WriteByte('\n')
		}
		text.WriteString("Busy   Wait for Studio to finish copying timestamps.")
	}
	if p.reasons.Value() != text.String() {
		p.reasonScroll.ForceSetScrollOffset(0, 0)
	}
	label(&p.reasons, text.String(), amber, 1, false)
	if text.Len() == 0 {
		return
	}
	a.AddWidget(&p.reasonScroll)
	p.reasonScroll.SetContent(&p.reasons)
	p.reasonScroll.SetContentConstraints(bw.PanelContentConstraintsFixedWidth)
	p.reasons.SetVerticalAlign(bw.VerticalAlignTop)
	p.reasons.SetMultiline(true)
	p.reasons.SetWrapMode(bw.WrapModeNormal)
	p.reasons.SetOverrideStyles(&styles, false)
	p.reasons.SetHotspotRanges(links)
	p.reasons.OnHotspotDown(func(c *guigui.Context, link bw.TextRange) {
		if i := slices.Index(links, link); i >= 0 {
			reasons[i].fix(c)
		}
	})
}

func (p *exportPanel) start() {
	r := p.root
	if r.exporting != nil || p.copying != nil {
		return
	}
	p.refreshFiles()
	p.checkProgramme()
	s := p.snapshot()
	_, profileErr := profile.Resolve(s.Publication.Profile)
	if blockers, _ := p.blockers(s.Publication, profileErr); len(blockers) != 0 {
		return
	}
	plan, err := render.Preflight(&s, p.destination)
	if err != nil {
		r.notice = err.Error()
		return
	}
	p.preview.stop()
	p.stopCopy()
	if len(plan.Collisions) != 0 {
		p.browser.open, p.browser.plan = true, plan
		return
	}
	p.run(plan, render.SkipExisting)
}

func (p *exportPanel) run(plan *render.ExportPlan, action render.CollisionAction) {
	r := p.root
	p.browser.open, p.browser.plan = false, nil
	// Skipping every output must leave the project untouched too.
	if action != render.SkipExisting || len(plan.Collisions) < len(render.Files(p.details.Outputs)) {
		if !p.save() {
			return
		}
	}
	s := p.snapshot()
	job := &exportJob{
		files:  make(map[string]render.Result),
		mp3Key: s.MP3Key(),
		folder: p.destination, pub: *s.Publication, layout: "Mono",
		live: media.Progress{Stage: "Preparing master", Started: time.Now(), Channels: s.Music.OutputChannels()},
	}
	if s.Music.OutputChannels() == 2 {
		job.layout = "Stereo"
	}
	if action == render.Replace {
		job.replacing = plan.Collisions
	}
	done := make(chan string, 1)
	p.job, r.exporting = job, done
	p.browser.nextCheck = time.Time{}
	p.advance()
	captions := p.embed
	r.notice = "Preparing the finished mix…"
	go func() {
		err := plan.Export(context.Background(), &s, captions, action, job.report)
		job.mu.Lock()
		defer job.mu.Unlock()
		job.revision++
		done <- job.summary(err)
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
	k.WriteString(p.destination)
	k.WriteString(p.reasons.Value())
	k.WriteBool(p.copying != nil)
	k.WriteBool(p.root.exporting != nil)
	k.WriteBool(p.browser.open)
	k.WriteBool(p.browser.deleting != nil)
	k.WriteBool(p.browser.plan != nil)
	k.WriteInt(p.browser.revision)
}

func (p *exportPanel) change() {
	p.dirty = true
	p.root.notice = ""
}

func (p *exportPanel) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	r := p.root
	if p.browser.open {
		p.buildBrowser(c, a)
		return nil
	}
	a.AddWidget(&p.heading)
	label(&p.heading, "Export episode", ink, 1.12, true)
	if r.exporting != nil {
		p.running(c, a)
		return nil
	}
	s := p.snapshot()
	for i, name := range []string{"Mono", "Stereo"} {
		t := &p.channels[i]
		t.add(c, a, "", name, "Use "+name+" for playback and export", true, func() {
			p.channelChoice = i + 1
			p.preview.stop()
			p.change()
		})
		t.button.SetToggleable(true)
		t.button.SetPressed(s.Music.OutputChannels() == i+1)
	}
	a.AddWidget(&p.folderLabel)
	a.AddWidget(&p.folder)
	label(&p.folderLabel, "Destination", ink, 1, true)
	p.folder.SetPlaceholder("Type a folder path or drop a folder here")
	p.folder.SetValue(p.destination)
	p.folder.SetVerticalAlign(bw.VerticalAlignMiddle)
	p.folder.OnValueChanged(func(_ *guigui.Context, value string, _ bool) {
		if value != p.destination {
			p.destination = value
			p.change()
			p.refreshFiles()
		}
	})
	_, profileErr := profile.Resolve(s.Publication.Profile)
	blockers, canPlay := p.blockers(s.Publication, profileErr)
	p.explain(a, blockers, p.exportWarnings(&s))
	n := len(p.details.Outputs)
	text := fmt.Sprintf("Export %d formats", n)
	if n == 1 {
		text = "Export 1 format"
	}
	p.export.add(c, a, "", text, "Save these details and write the selected files", p.copying == nil && len(blockers) == 0, p.start)
	p.export.button.SetTintColor(voices[0])

	for i, name := range []string{"Format", "Filename", "Status"} {
		a.AddWidget(&p.columns[i])
		label(&p.columns[i], name, subtle, 1, true)
		p.columns[i].SetHorizontalAlign(bw.HorizontalAlignStart)
	}
	message, clr := r.notice, subtle
	if len(blockers) > 0 {
		message, clr = "Fix the items above Destination to export.", amber
		if p.legacy != "" && n == 0 {
			message = p.legacy
		}
	} else if message == "" {
		switch {
		case p.legacy != "":
			message, clr = p.legacy, amber
		case p.job != nil && p.job.folder == p.destination:
			message, clr = p.job.failure, amber
		}
	}
	p.files(c, a, *s.Publication, blockers)
	p.browse.add(c, a, "folder", "Exported files", "Inspect files in this destination", len(p.browser.files) > 0, func() {
		p.preview.stop()
		p.refreshFiles()
		p.browser.open = len(p.browser.files) > 0
	})
	p.copyTimes.add(c, a, "", "Copy timestamps", "Copy named chapters for a video description, with YouTube timing checks", canPlay, func() { p.copyTimestamps(s) })
	video := slices.Contains(p.details.Outputs, ".mp4")
	if video {
		a.AddWidget(&p.captions)
		a.AddWidget(&p.captionLabel)
	}
	p.captions.SetValue(p.embed)
	p.captions.OnValueChanged(func(_ *guigui.Context, on bool) {
		p.embed = on
		p.change()
	})
	const caption = "Embed reviewed captions in MP4"
	label(&p.captionLabel, caption, ink, 1, false)
	p.captionLabel.SetHotspotRanges([]bw.TextRange{{EndInBytes: len(caption)}})
	p.captionLabel.OnHotspotDown(func(*guigui.Context, bw.TextRange) { p.captions.SetValue(!p.embed) })
	a.AddWidget(&p.status)
	a.AddWidget(&p.statusTip.area)
	label(&p.status, message, clr, 1, false)
	p.status.SetMultiline(true)
	p.status.SetWrapMode(bw.WrapModeNormal)
	p.status.SetEllipsisString("…")
	p.statusTip.set(c, message)
	p.preview.configure(c, a, s, canPlay, video, profileErr)
	return nil
}

func (p *exportPanel) running(c *guigui.Context, a *guigui.ChildAdder) {
	j := p.job
	a.AddWidget(&p.live)
	j.mu.Lock()
	active := j.active
	if active == ".png" {
		active = ".mp4"
	}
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
	extensions := j.pub.Outputs
	p.outputs.SetLen(len(extensions))
	for i, row := range p.outputs.All() {
		a.AddWidget(row)
		row.running = true
		ext := extensions[i]
		file := base + ext
		result, started := files[ext]
		state, tint := fileStatus(result, started, true)
		if ext == ".mp4" && files[".png"].Err != nil {
			state, tint = "PNG failed", amber
		}
		label(&row.file, file, ink, 1, ext == active)
		row.file.SetEllipsisString("…")
		row.tip.set(c, filepath.Join(j.folder, file))
		label(&row.status, state, tint, 1, false)
		row.status.SetHorizontalAlign(bw.HorizontalAlignEnd)
	}
}

func (p *exportPanel) files(c *guigui.Context, a *guigui.ChildAdder, pub review.Publication, blockers []exportReason) {
	base := pub.Base()
	last := p.lastResults(base)
	options := render.Formats
	p.outputs.SetLen(len(options))
	for i, row := range p.outputs.All() {
		a.AddWidget(row)
		ext := options[i]
		row.running = false
		chosen := slices.Contains(pub.Outputs, ext)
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
					p.preview.stop()
					p.preview.tab = coverTab
				}
			}
		})
		row.name.SetHotspotRanges([]bw.TextRange{{EndInBytes: len(name)}})
		row.name.OnHotspotDown(func(*guigui.Context, bw.TextRange) { row.check.SetValue(!chosen) })
		text, clr := "", subtle
		if chosen {
			label(&row.name, name, ink, 1, true)
			text = "Ready"
			if ext == ".mp4" {
				text = "With thumbnail"
			}
		} else {
			label(&row.name, name, subtle, 1, false)
		}
		label(&row.file, file, subtle, 1, false)
		row.file.SetEllipsisString("…")
		tip := ""
		if chosen {
			tip = filepath.Join(p.destination, file)
			if len(blockers) != 0 {
				text, clr = "Needs attention", amber
				for _, reason := range blockers {
					tip += "\n" + reason.message
				}
			} else if p.copying != nil {
				text = "Waiting"
			}
		}
		if chosen && len(blockers) == 0 && p.copying == nil {
			present := p.browser.contains(ext)
			if present {
				text, clr = "On disk", voices[0]
			}
			result, ok := last[ext]
			if ok && (present || result.Err != nil || result.Skipped && result.Warning != "") {
				text, clr = fileStatus(result, true, false)
				if issue := resultIssue(result); issue != "" {
					tip += "\n" + issue
				}
			}
			if ext == ".mp4" {
				thumb := last[".png"]
				switch {
				case thumb.Err != nil:
					text, clr = "Thumbnail failed", amber
					tip += "\n" + thumb.Err.Error()
				case thumb.Skipped && thumb.Warning != "":
					text, clr = "Thumbnail kept", amber
					tip += "\n" + thumb.Warning
				case present && !p.browser.contains(".png"):
					text, clr = "Video only", amber
				case !present && p.browser.contains(".png") && result.Err == nil:
					text, clr = "Thumbnail only", amber
				}
			}
		}
		row.tip.set(c, tip)
		label(&row.status, text, clr, 1, false)
		row.status.SetHorizontalAlign(bw.HorizontalAlignStart)
	}
}

func fileStatus(result render.Result, started, busy bool) (string, color.RGBA) {
	switch {
	case result.Err != nil:
		return "Failed", amber
	case result.Skipped:
		return "Skipped", subtle
	case result.Progress == 1 && result.Warning != "":
		return "Review", amber
	case result.Replaced:
		return "Replaced", voices[0]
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
		a.AddWidget(&o.check)
		a.AddWidget(&o.name)
	}
	a.AddWidget(&o.file)
	a.AddWidget(&o.status)
	a.AddWidget(&o.tip.area)
	return nil
}

func (o *outputRow) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	r := b.Bounds()
	y := r.Min.Y + (r.Dy()-bw.LineHeight(c))/2
	file := image.Rect(r.Min.X, r.Min.Y, r.Max.X-3*u, r.Max.Y)
	if !o.running {
		l.LayoutWidget(&o.check, image.Rect(r.Min.X, y, r.Min.X+u, y+bw.LineHeight(c)))
		file.Min.X += 6 * u
		file.Max.X = r.Max.X - 9*u/2
		l.LayoutWidget(&o.name, image.Rect(r.Min.X+u, r.Min.Y, file.Min.X, r.Max.Y))
	}
	l.LayoutWidget(&o.file, file)
	l.LayoutWidget(&o.tip.area, image.Rect(file.Min.X, r.Min.Y, r.Max.X, r.Max.Y))
	l.LayoutWidget(&o.status, image.Rect(file.Max.X, r.Min.Y, r.Max.X, r.Max.Y))
}

func (p *exportPanel) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	if p.browser.open {
		p.layoutBrowser(c, b.Bounds(), l)
		return
	}
	u := bw.UnitSize(c)
	w, h := b.Bounds().Dx(), b.Bounds().Dy()
	box := func(x, y, width, height int) image.Rectangle {
		return image.Rect(x, y, x+width, y+height).Add(b.Bounds().Min)
	}
	top, size := 7*u/4, bw.LineHeight(c)+2*bw.RoundedCornerRadius(c)
	y := (top - size) / 2
	l.LayoutWidget(&p.heading, box(u, 0, 6*u, top))
	if p.root.exporting != nil {
		mid := w - max(11*u, w*3/10)
		l.LayoutWidget(&p.status, box(7*u, 0, w-8*u, top))
		l.LayoutWidget(&p.live, box(u/2, top+u/4, mid-u, h-top-5*u/2))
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
		p.channels[i].place(l, box(7*u+i*3*u, y, 11*u/4, size))
	}
	status := box(27*u/2, 0, w-21*u, top)
	p.browse.place(l, box(w-7*u, y, 6*u, size))
	l.LayoutWidget(&p.status, status)
	l.LayoutWidget(&p.statusTip.area, status)
	foot := h - 9*u/4 + (9*u/4-size)/2
	l.LayoutWidget(&p.folderLabel, box(u, foot, 4*u, size))
	l.LayoutWidget(&p.folder, box(5*u, foot, w-12*u, size))
	p.export.place(l, box(w-13*u/2, foot, 11*u/2, size))
	mid := w - min(22*u, w/2+u)
	right := mid + u/2
	end := w - u
	bottom := h - 5*u/2
	p.reasonHeight = 0
	if p.reasons.Value() != "" {
		p.reasonHeight = min(max(3*u, h-18*u), p.reasons.Measure(c, guigui.FixedWidthConstraints(w-2*u)).Y)
		l.LayoutWidget(&p.reasonScroll, box(u, bottom-p.reasonHeight, w-2*u, p.reasonHeight))
		bottom -= p.reasonHeight + u/4
	}
	y = top + u/3
	p.preview.layout(c, l, box(u, y, mid-2*u, bottom-y))
	l.LayoutWidget(&p.columns[0], box(right+u, y, 5*u, size))
	l.LayoutWidget(&p.columns[1], box(right+6*u, y, end-right-21*u/2, size))
	l.LayoutWidget(&p.columns[2], box(end-9*u/2, y, 9*u/2, size))
	y += size
	step := min(5*u/4, (bottom-y-size-u/3)/p.outputs.Len())
	for i, row := range p.outputs.All() {
		l.LayoutWidget(row, box(right, y+i*step, end-right, step))
	}
	actions := y + p.outputs.Len()*step + u/3
	if slices.Contains(p.details.Outputs, ".mp4") {
		centre := actions + (size-bw.LineHeight(c))/2
		l.LayoutWidget(&p.captions, box(right, centre, u, bw.LineHeight(c)))
		l.LayoutWidget(&p.captionLabel, box(right+u, actions, end-right-7*u, size))
	}
	p.copyTimes.place(l, box(end-6*u, actions, 6*u, size))
}

func (p *exportPanel) Draw(c *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	if p.browser.open {
		return
	}
	u := bw.UnitSize(c)
	r := b.Bounds()
	x := float32(r.Max.X - min(22*u, r.Dx()/2+u))
	end := r.Max.Y - 11*u/4
	if p.root.exporting != nil {
		x = float32(r.Max.X - max(11*u, r.Dx()*3/10))
	} else {
		end -= p.reasonHeight
	}
	vector.StrokeLine(dst, x, float32(r.Min.Y+11*u/4), x, float32(end), 1, line, false)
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
	if r.exporting == nil && p.browser.plan == nil && p.browser.deleting == nil && time.Now().After(p.browser.nextCheck) {
		p.refreshFiles()
	}
	if dropped := ebiten.DroppedFiles(); dropped != nil && r.exporting == nil && !p.browser.open {
		entries, err := fs.ReadDir(dropped, ".")
		if err == nil && len(entries) == 1 && entries[0].IsDir() {
			if file, ok := entries[0].(ebiten.AbsPather); ok {
				p.change()
				p.destination = file.AbsPath()
				p.folder.ForceSetValue(p.destination)
				p.refreshFiles()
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
		if copyText(string(result.text)) {
			r.notice = "Timestamps copied. " + result.warning
		} else {
			r.notice = "Cannot copy timestamps to the clipboard"
		}
	default:
	}
	p.preview.tick()
	return nil
}
