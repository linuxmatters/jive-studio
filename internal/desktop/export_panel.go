package desktop

import (
	"context"
	"errors"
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
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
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
	progress      bool
	copyTimes     tool
	copying       <-chan timestampResult
	cancelCopy    context.CancelFunc
	captions      bw.Checkbox
	captionLabel  bw.Text
	embed         bool

	heading, status        bw.Text
	reasons                bw.Text
	reasonScroll           bw.Panel
	programmeIssues        []exportReason
	chapterIssues          []exportReason
	export, browse, choose tool
	channels               bw.SegmentedControl[int]
	channelLabel           bw.Text
	folderLabel            bw.Text
	folder                 bw.TextInput
	pathTip                exportTip
	columns                [3]bw.Text
	outputs                guigui.WidgetSlice[*outputRow]
	list                   exportList
	listScroll             bw.Panel
	divider                bw.Divider
	preview                exportPreview
	cover                  coverPanel
}

type outputRow struct {
	guigui.DefaultWidget
	running, writing   bool
	written            float64
	check              bw.Checkbox
	name, file, status bw.Text
	tip                exportTip
}

// outputName names a kind of file. The names of formats need no translation.
func outputName(suffix string) string {
	switch suffix {
	case ".flac", ".wav", ".mp3":
		return strings.ToUpper(suffix[1:])
	case ".m4a":
		return locale.Say(i18n.Message{ID: "aac-in-m4a", Other: "AAC in M4A"})
	case ".opus":
		return "Ogg Opus"
	case ".vtt":
		return "WebVTT"
	case ".mp4":
		return locale.Say(i18n.Message{ID: "mp4-video", Other: "MP4 video"})
	case ".png":
		return locale.Say(i18n.Message{ID: "video-thumbnail", Other: "Video thumbnail"})
	case ".md":
		return locale.Say(i18n.Message{
			ID:          "transcript",
			Description: "The text of the episode as a file.",
			Other:       "Transcript",
		})
	case ".chapters.json":
		return locale.Say(i18n.Message{
			ID:          "feed-chapters",
			Description: "A chapter file for podcast feeds.",
			Other:       "Feed chapters",
		})
	}
	return ""
}

func channelText(n int) string {
	if n == 2 {
		return locale.Say(stereoText)
	}
	return locale.Say(monoText)
}

func legacyNotice(saved *review.Publication) string {
	if saved == nil {
		return ""
	}
	var notes []string
	if slices.Contains(saved.Outputs, ".png") && !slices.Contains(saved.Outputs, ".mp4") {
		notes = append(notes, locale.Say(i18n.Message{ID: "png-now-requires-mp4", Other: "PNG now requires MP4."}))
	}
	if slices.Contains(saved.Outputs, ".txt") {
		notes = append(notes, locale.Say(i18n.Message{
			ID:    "for-markdown-choose-transcript",
			Other: "For Markdown, choose Transcript.",
		}))
	}
	if slices.Contains(saved.Outputs, ".chapters.txt") {
		notes = append(notes, locale.Say(i18n.Message{
			ID:    "use-copy-timestamps-instead-of-a-file",
			Other: "Use Copy timestamps instead of a file.",
		}))
	}
	return strings.Join(notes, " ")
}

func (r *studio) initPublication() {
	p := &r.exportPanel
	p.root, p.details = r, render.Details(r.session)
	p.preview.root = r // Cover & tags uses its thumbnail, so Preview may never have been open.
	p.legacy = legacyNotice(r.session.Publication)
	p.destination = render.Destination(r.session)
	p.preview.tab = episodeTab
}

func (p *exportPanel) open() {
	p.embed = false
	p.progress = p.root.exporting != nil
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
		r.notice = locale.Say(i18n.Message{ID: "episode-not-saved", Other: "Could not save episode: {{.Error}}"}, locale.With{"Error": err})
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
	mu              sync.Mutex
	revision        int
	files           map[string]render.Result
	failure, folder string
	stereo          bool
	pub             review.Publication
	mp3Key          string
	live            map[string]media.Progress
	active          string
}

// The large display follows the slowest file that is still being written.
var slowestFirst = []string{".mp4", ".opus", ".m4a", ".mp3", ".flac"}

func (j *exportJob) report(result render.Result) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if result.Live.Stage != media.NoStage {
		// Repainting and sampling the latest measurement belong to the UI
		// clock. Do not rebuild the widget tree for each audio block.
		j.live[result.Suffix] = result.Live
		return
	}
	if result.Suffix != "" && result.Progress == 0 && result.Err == nil && !result.Skipped {
		j.live[result.Suffix] = media.Progress{Stage: media.PreparingFile, Started: time.Now()}
	}
	j.files[result.Suffix] = result
	for _, ext := range slowestFirst {
		if f, started := j.files[ext]; started && f.Progress == 0 && f.Err == nil && !f.Skipped {
			j.active = ext
			break
		}
	}
	j.revision++
}

func (p *exportPanel) advance() {
	p.job.mu.Lock()
	live := maps.Clone(p.job.live)
	active := p.job.active
	p.job.mu.Unlock()
	p.live.name = outputName(active)
	p.live.update(live[active])
	extensions := render.Files(p.job.pub.Outputs)
	for i, row := range p.outputs.All() {
		if !row.running || i >= len(extensions) {
			break
		}
		written := 0.0
		if now := live[extensions[i]]; now.Stage != media.Analysing {
			written = min(now.Fraction(), 0.999)
		}
		if row.written != written {
			row.written = written
			guigui.RequestRedraw(row)
		}
	}
}

type exportReason struct {
	message, action string
	fix             func(*guigui.Context)
}

func (p *exportPanel) orderIssue(message string, row int) exportReason {
	return exportReason{message, locale.Say(orderText), func(*guigui.Context) {
		p.root.musicPanel.row = row
		p.root.showMusic()
	}}
}

func (p *exportPanel) exportWarnings(s *review.Session) []exportReason {
	var warnings []exportReason
	add := func(clip *review.Clip, row int, label string) {
		if clip != nil && clip.Cue == -1 {
			warnings = append(warnings, p.orderIssue(locale.Say(i18n.Message{
				ID:          "speech-starts-automatically",
				Description: "Name is a place for music, such as Intro or Segment 2.",
				Other:       "{{.Name}}: speech starts automatically at clip end.",
			}, locale.With{"Name": label}), row))
		}
	}
	m := s.Music
	add(m.Intro, introRow, locale.Say(introText))
	for _, i := range m.BreakOrder() {
		b := m.Breaks[i]
		if !b.Advert {
			add(b.EffectiveClip(m), firstBreakRow+i, m.BreakLabel(i))
		}
	}
	return warnings
}

func (p *exportPanel) breakIssues(err error) []exportReason {
	problems := []error{err}
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		problems = joined.Unwrap()
	}
	var issues []exportReason
	for _, problem := range problems {
		row := introRow
		if b, ok := errors.AsType[*review.BreakError](problem); ok {
			row = firstBreakRow + b.Break
		}
		issues = append(issues, p.orderIssue(problem.Error(), row))
	}
	return issues
}

// Check file contents and the retained programme on entering Export, not
// on every rebuild while the producer types a destination.
func (p *exportPanel) checkProgramme() {
	r := p.root
	s := r.session
	p.programmeIssues, p.chapterIssues = nil, nil
	p.cover.chapters = nil
	p.preview.arrangement = render.Arrangement{}
	if !s.Synced() {
		for i, cue := range s.CueFrames {
			if cue == nil {
				p.programmeIssues = append(p.programmeIssues, exportReason{
					locale.Say(i18n.Message{
						ID:          "set-a-sync-point",
						Description: "Name is a presenter.",
						Other:       "Set a sync point on {{.Name}}",
					}, locale.With{"Name": r.presenters[i]}), locale.Say(editText), func(*guigui.Context) {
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
		p.programmeIssues = append(p.programmeIssues, exportReason{locale.Say(i18n.Message{ID: "restore-some-programme-audio", Other: "Restore some programme audio"}), locale.Say(editText), func(*guigui.Context) { r.switchWorkspace(editing) }})
		return
	}
	mix, err := render.Arrange(s, parts, playbackRate)
	if err != nil {
		p.programmeIssues = append(p.programmeIssues, p.breakIssues(err)...)
		return
	}
	if r.musicIssue != "" {
		p.programmeIssues = append(p.programmeIssues, p.orderIssue(r.musicIssue, introRow))
	}
	p.preview.arrangement = mix
	p.cover.chapters, err = render.Chapters(s, mix, playbackRate)
	if err != nil {
		p.chapterIssues = p.breakIssues(err)
	} else if len(p.cover.chapters) == 0 {
		p.chapterIssues = []exportReason{p.orderIssue(locale.Say(i18n.Message{ID: "name-a-chapter-in-order-first", Other: "Name a chapter in Order first"}), introRow)}
	}
}

func (p *exportPanel) blockers(pub *review.Publication) ([]exportReason, bool) {
	r := p.root
	show := &r.showPanel
	var issues []exportReason
	if pub.ValidateNumber() != nil {
		issues = append(issues, exportReason{"", locale.Say(i18n.Message{
			ID:    "enter-a-positive-episode-number",
			Other: "Enter a positive episode number",
		}), func(*guigui.Context) {
			r.openEpisode()
			r.workspaceInput[exportingMix] = &show.episode.number.input
			r.resumeInput = true
		}})
	}
	if pub.ValidateDate() != nil {
		issues = append(issues, exportReason{"", locale.Say(i18n.Message{
			ID:    "set-recording-date-yyyy-mm-dd",
			Other: "Set recording date (YYYY-MM-DD)",
		}), func(*guigui.Context) {
			r.openEpisode()
			r.resumeInput = false
			show.picker.open(p, true)
		}})
	}
	issues = append(issues, p.programmeIssues...)
	for _, file := range p.browser.missing {
		issues = append(issues, exportReason{locale.Say(i18n.Message{
			ID:    "restore-the-recording",
			Other: "Restore the original recording at {{.File}}",
		}, locale.With{"File": file}), locale.Say(i18n.Message{ID: "check-again", Other: "Check again"}), func(*guigui.Context) { p.refreshFiles() }})
	}
	canPlay := len(issues) == 0 && p.copying == nil
	if slices.Contains(pub.Outputs, ".chapters.json") {
		issues = append(issues, p.chapterIssues...)
	}
	folder := p.browser.issue
	if !filepath.IsAbs(p.destination) {
		folder = locale.Say(i18n.Message{
			ID:    "enter-an-absolute-folder-path-or-drop-a",
			Other: "Enter an absolute folder path or drop a folder here.",
		})
	}
	if folder != "" {
		issues = append(issues, exportReason{folder, locale.Say(destinationText), func(c *guigui.Context) { c.SetFocused(&p.folder, true) }})
	}
	if len(pub.Outputs) == 0 {
		issues = append(issues, exportReason{"", locale.Say(i18n.Message{
			ID:          "choose-flac",
			Description: "A link. Keep the three spaces after the format.",
			Other:       "Choose FLAC   or select another format.",
		}), func(*guigui.Context) {
			p.outputs.At(slices.Index(render.Formats, ".flac")).check.SetValue(true)
		}})
	}
	for i, ext := range pub.Outputs {
		if !slices.Contains(render.Formats, ext) || slices.Contains(pub.Outputs[:i], ext) {
			issues = append(issues, exportReason{locale.Say(i18n.Message{ID: "invalid-output", Other: "Invalid output selection \"{{.Format}}\""}, locale.With{"Format": ext}), locale.Say(i18n.Message{ID: "remove", Other: "Remove"}), func(*guigui.Context) {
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
		lineStart := text.Len()
		if i < len(blockers) {
			text.WriteString(locale.Say(i18n.Message{
				ID:          "export-required",
				Description: "The export cannot start before this is done.",
				Other:       "Required",
			}) + "   ")
			styles.SetColorInRange(lineStart, text.Len(), theme.end.text)
		} else {
			text.WriteString(locale.Say(i18n.Message{
				ID:    "export-warning",
				Other: "Warning",
			}) + "   ")
		}
		start := text.Len()
		text.WriteString(reason.action)
		styles.SetUnderlineInRange(start, text.Len(), true)
		styles.SetColorInRange(start, text.Len(), theme.sync.text)
		if reason.message != "" {
			text.WriteString("   ")
			text.WriteString(reason.message)
		}
		links = append(links, bw.TextRange{StartInBytes: start, EndInBytes: text.Len()})
	}
	notice := p.root.notice
	switch {
	case p.copying != nil:
		notice = locale.Say(i18n.Message{
			ID:          "busy-copying-timestamps",
			Description: "Keep the three spaces after the first word.",
			Other:       "Busy   Wait for Studio to finish copying timestamps.",
		})
	case p.legacy != "":
		notice = p.legacy
	case notice == "" && p.job != nil && p.job.folder == p.destination && p.job.pub.Base() == p.details.Base():
		notice = p.job.failure
	}
	if notice != "" {
		if text.Len() != 0 {
			text.WriteByte('\n')
		}
		start := text.Len()
		text.WriteString(notice)
		styles.SetColorInRange(start, text.Len(), theme.ink)
	}
	if p.reasons.Value() != text.String() {
		p.reasonScroll.ForceSetScrollOffset(0, 0)
	}
	label(&p.reasons, text.String(), theme.warning.text, 1, false)
	if text.Len() == 0 {
		return
	}
	a.AddWidget(&p.reasonScroll)
	p.reasonScroll.SetContent(&p.reasons)
	p.reasonScroll.SetContentConstraints(bw.PanelContentConstraintsFixedWidth)
	p.reasonScroll.SetAutoBorder(true)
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
	if blockers, _ := p.blockers(s.Publication); len(blockers) != 0 {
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
		folder: p.destination, pub: *s.Publication, stereo: s.Music.OutputChannels() == 2,
		live: map[string]media.Progress{"": {Stage: media.PreparingMaster, Started: time.Now(), Channels: s.Music.OutputChannels()}},
	}
	done := make(chan string, 1)
	p.job, r.exporting, p.progress = job, done, true
	p.browser.nextCheck = time.Time{}
	p.advance()
	captions := p.embed
	r.notice = locale.Say(i18n.Message{
		ID:          "preparing-the-finished-mix",
		Description: "The mix is the joined voices and music.",
		Other:       "Preparing the finished mix…",
	})
	go func() {
		err := plan.Export(context.Background(), &s, captions, action, job.report)
		job.mu.Lock()
		defer job.mu.Unlock()
		job.revision++
		done <- fmt.Sprintf("%s: %s", job.pub.Base(), job.summary(err))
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
	k.WriteBool(p.progress)
	k.WriteBool(p.browser.open)
	k.WriteBool(p.browser.deleting != nil)
	k.WriteBool(p.browser.plan != nil)
	k.WriteInt(p.browser.revision)
}

func (p *exportPanel) togglePreview() {
	if p.preview.joined() && p.preview.reel.ring.shown {
		return // Space belongs to the control with the focus.
	}
	if p.preview.tab == videoTab && !p.browser.open && p.root.exporting == nil && p.preview.press != nil {
		p.preview.press()
		guigui.RequestRebuild()
	}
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
	if r.exporting != nil && p.progress {
		a.AddWidget(&p.live)
		p.running(c, a)
		return nil
	}
	switch p.preview.tab {
	case notesTab:
		a.AddWidget(&r.showPanel.website)
		r.showPanel.website.root = r
		return nil
	case descriptionTab:
		a.AddWidget(&r.showPanel.video)
		r.showPanel.video.root = r
		return nil
	case episodeTab:
		a.AddWidget(&r.showPanel.episode)
		r.showPanel.episode.root = r
	}
	if r.exporting != nil {
		// The producer can edit the next draft while the job keeps its own files.
		p.running(c, a)
		return nil
	}
	s := p.snapshot()
	base := s.Publication.Base()
	if base != p.browser.base {
		p.refreshFiles()
	}
	blockers, canPlay := p.blockers(s.Publication)
	video := slices.Contains(s.Publication.Outputs, ".mp4")
	switch p.preview.tab {
	case coverTab:
		a.AddWidget(&p.cover)
		p.cover.root, p.cover.canPlay = r, canPlay
	case videoTab:
		p.preview.configure(c, a, s, canPlay, video)
	}

	a.AddWidget(&p.heading)
	label(&p.heading, locale.Say(i18n.Message{ID: "files-to-export", Other: "Files to export"}), theme.ink, 1.2, true)
	p.browse.add(c, a, "folder", locale.Say(exportedFilesText), locale.Say(i18n.Message{
		ID:    "inspect-files-in-this-destination",
		Other: "Inspect files in this destination",
	}), len(p.browser.files) > 0, func() {
		p.preview.stop()
		p.refreshFiles()
		p.browser.open = len(p.browser.files) > 0
	})
	a.AddWidget(&p.channelLabel)
	label(&p.channelLabel, locale.Say(i18n.Message{ID: "audio-channels", Other: "Audio channels"}), theme.subtle, 1, false)
	a.AddWidget(&p.channels)
	p.channels.SetItems([]bw.SegmentedControlItem[int]{{Text: locale.Say(monoText), Value: 1}, {Text: locale.Say(stereoText), Value: 2}})
	p.channels.SelectItemByValue(s.Music.OutputChannels())
	p.channels.OnItemSelected(func(_ *guigui.Context, i int) {
		p.channelChoice = i + 1
		p.preview.stop()
		p.change()
	})
	a.AddWidget(&p.listScroll)
	p.list.panel, p.list.video = p, video
	p.listScroll.SetContent(&p.list)
	p.listScroll.SetContentConstraints(bw.PanelContentConstraintsFixedWidth)
	p.listScroll.SetAutoBorder(true)
	p.files(c, base, blockers)
	a.AddWidget(&p.divider)
	a.AddWidget(&p.folderLabel)
	a.AddWidget(&p.folder)
	a.AddWidget(&p.pathTip.area)
	p.pathTip.set(c, p.destination)
	label(&p.folderLabel, locale.Say(destinationText), theme.ink, 1, true)
	p.folder.SetPlaceholder(locale.Say(i18n.Message{ID: "type-a-path-or-drop-a-folder", Other: "Type a path or drop a folder"}))
	if p.folder.Value() != p.destination {
		p.folder.SetValue(p.destination)
		p.folder.SetSelection(len(p.destination), len(p.destination))
	}
	p.folder.SetVerticalAlign(bw.VerticalAlignMiddle)
	p.folder.OnValueChanged(func(_ *guigui.Context, value string, _ bool) {
		p.setDestination(value)
	})
	p.choose.add(c, a, "folder", locale.Say(i18n.Message{
		ID:          "choose-ask",
		Description: "A button that opens a file or folder chooser.",
		Other:       "Choose…",
	}), locale.Say(chooseExportDestinationText), true, func() {
		r.chooser.choosePath(locale.Say(chooseExportDestinationText), "", true, &r.notice, p.pickDestination)
	})
	p.explain(a, blockers, p.exportWarnings(&s))
	n := len(p.details.Outputs)
	text := locale.Say(i18n.Message{
		ID:          "export-formats",
		Description: "A button.",
		One:         "Export {{.Count}} format",
		Other:       "Export {{.Count}} formats",
	}, locale.With{"Count": n})
	p.export.add(c, a, "", text, locale.Say(i18n.Message{
		ID:    "save-these-details-and-write-the-selected-files",
		Other: "Save these details and write the selected files",
	}), p.copying == nil && len(blockers) == 0, p.start)
	p.export.tint(c, theme.accent.fill)
	p.export.button.SetTextBold(true)
	return nil
}

func (p *exportPanel) setDestination(path string) {
	if p.destination == path {
		return
	}
	p.preview.stop()
	p.destination = path
	p.change()
	p.refreshFiles()
}

func (p *exportPanel) pickDestination(path string) {
	p.setDestination(path)
	p.folder.ForceSetValue(path)
	p.folder.SetSelection(len(path), len(path))
}

func (p *exportPanel) running(c *guigui.Context, a *guigui.ChildAdder) {
	j := p.job
	a.AddWidget(&p.heading)
	label(&p.heading, locale.Say(i18n.Message{ID: "exporting", Other: "Exporting"}), theme.ink, 1.2, true)
	j.mu.Lock()
	active := j.active
	files := maps.Clone(j.files)
	j.mu.Unlock()
	base := j.pub.Base()
	title := locale.Say(i18n.Message{
		ID:          "finished-mix",
		Description: "The joined voices and music.",
		Other:       "Finished mix",
	})
	if active != "" {
		title = base + active
	}
	channels := monoText
	if j.stereo {
		channels = stereoText
	}
	a.AddWidget(&p.status)
	label(&p.status, facts(locale.Say(channels), title), theme.subtle, 1, false)
	p.status.SetEllipsisString("…")
	a.AddWidget(&p.pathTip.area)
	p.pathTip.set(c, j.folder)
	for i, text := range []string{locale.Say(i18n.Message{ID: "files", Other: "Files"}), locale.Say(statusText), j.folder} {
		a.AddWidget(&p.columns[i])
		label(&p.columns[i], text, theme.subtle, 1, i < 2)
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
		row.writing = started && result.Progress == 0 && result.Err == nil && !result.Skipped
		if ext == ".png" {
			file = "↳  " + file
		}
		label(&row.file, file, theme.ink, 1, ext == active)
		row.file.SetEllipsisString("…")
		row.tip.set(c, filepath.Join(j.folder, base+ext))
		label(&row.status, state, tint, 1, false)
		row.status.SetHorizontalAlign(bw.HorizontalAlignEnd)
	}
}

func (p *exportPanel) files(c *guigui.Context, base string, blockers []exportReason) {
	last := p.lastResults(base)
	options := render.Formats
	p.outputs.SetLen(len(options))
	for i, row := range p.outputs.All() {
		ext := options[i]
		row.running = false
		chosen := slices.Contains(p.details.Outputs, ext)
		name := outputName(ext)
		file := ""
		if chosen {
			file = base + ext
		}
		row.check.SetValue(chosen)
		row.check.OnValueChanged(func(_ *guigui.Context, on bool) {
			p.change()
			if ext == ".mp4" {
				p.preview.stop()
			}
			if on {
				p.details.Outputs = append(p.details.Outputs, ext)
			} else {
				p.details.Outputs = slices.DeleteFunc(p.details.Outputs, func(s string) bool { return s == ext })
				if ext == ".mp4" {
					p.embed = false
				}
			}
		})
		row.name.SetHotspotRanges([]bw.TextRange{{EndInBytes: len(name)}})
		row.name.OnHotspotDown(func(*guigui.Context, bw.TextRange) { row.check.SetValue(!chosen) })
		text, clr := "", theme.subtle
		if chosen {
			label(&row.name, name, theme.ink, 1, true)
			text, clr = locale.Say(i18n.Message{
				ID:          "status-ready",
				Description: "The status of a file that Studio can export.",
				Other:       "Ready",
			}), theme.accent.text
			if ext == ".mp4" {
				text = "+ PNG"
			}
		} else {
			label(&row.name, name, theme.subtle, 1, false)
		}
		label(&row.file, file, theme.subtle, 1, false)
		row.file.SetEllipsisString("…")
		tip := ""
		if chosen {
			tip = filepath.Join(p.destination, file)
			if ext == ".mp4" {
				tip += "\n" + locale.Say(i18n.Message{ID: "includes-file", Other: "Includes {{.File}}"}, locale.With{"File": base + ".png"})
			}
			if len(blockers) != 0 {
				text, clr = locale.Say(i18n.Message{
					ID:          "status-blocked",
					Description: "The status of a file that Studio cannot export yet.",
					Other:       "Blocked",
				}), theme.warning.text
				for _, reason := range blockers {
					tip += "\n" + strings.TrimSpace(reason.action+"  "+reason.message)
				}
			} else if p.copying != nil {
				text, clr = locale.Say(i18n.Message{
					ID:          "status-waiting",
					Description: "The status of a file in an export.",
					Other:       "Waiting",
				}), theme.subtle
			}
		}
		if chosen && len(blockers) == 0 && p.copying == nil {
			present := p.browser.contains(ext)
			if present {
				text, clr = locale.Say(onDiskText), theme.accent.text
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
					text, clr = locale.Say(i18n.Message{ID: "png-failed", Other: "PNG failed"}), theme.warning.text
					tip += "\n" + thumb.Err.Error()
				case thumb.Skipped && thumb.Warning != "":
					text, clr = locale.Say(i18n.Message{
						ID:          "png-kept",
						Description: "The status of a picture that Studio did not replace.",
						Other:       "PNG kept",
					}), theme.warning.text
					tip += "\n" + thumb.Warning
				case present && !p.browser.contains(".png"):
					text, clr = locale.Say(i18n.Message{ID: "video-only", Other: "Video only"}), theme.warning.text
				case !present && p.browser.contains(".png") && result.Err == nil:
					text, clr = locale.Say(i18n.Message{ID: "png-only", Other: "PNG only"}), theme.warning.text
				}
			}
		}
		row.tip.set(c, tip)
		label(&row.status, text, clr, 1, false)
		row.status.SetHorizontalAlign(bw.HorizontalAlignEnd)
	}
}

func fileStatus(result render.Result, started, busy bool) (string, color.RGBA) {
	switch {
	case result.Err != nil:
		return locale.Say(i18n.Message{
			ID:          "status-failed",
			Description: "The status of a file after an export.",
			Other:       "Failed",
		}), theme.warning.text
	case result.Skipped:
		return locale.Say(i18n.Message{
			ID:          "status-skipped",
			Description: "The status of a file after an export.",
			Other:       "Skipped",
		}), theme.subtle
	case result.Progress == 1 && result.Warning != "":
		return locale.Say(i18n.Message{
			ID:          "status-review",
			Description: "The status of a file that the producer must check.",
			Other:       "Review",
		}), theme.warning.text
	case result.Replaced:
		return locale.Say(i18n.Message{
			ID:          "status-replaced",
			Description: "The status of a file after an export.",
			Other:       "Replaced",
		}), theme.accent.text
	case result.Progress == 1:
		return locale.Say(i18n.Message{
			ID:          "status-saved",
			Description: "The status of a file after an export.",
			Other:       "Saved",
		}), theme.accent.text
	case !busy:
		return locale.Say(i18n.Message{
			ID:          "status-not-saved",
			Description: "The status of a file after an export.",
			Other:       "Not saved",
		}), theme.warning.text
	case !started:
		return locale.Say(i18n.Message{
			ID:          "status-queued",
			Description: "The status of a file in an export.",
			Other:       "Queued",
		}), theme.subtle
	default:
		return locale.Say(i18n.Message{
			ID:          "status-writing",
			Description: "The status of a file in an export.",
			Other:       "Writing",
		}), theme.ink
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

// A finished, skipped or failed file shows only its status.
func (o *outputRow) Draw(c *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	if !o.running || !o.writing {
		return
	}
	u := bw.UnitSize(c)
	r, h := b.Bounds(), max(2, u/10)
	// Sit close under the filename, clear of the next row.
	x, y, w := float32(r.Min.X), float32(r.Max.Y-h-u/6), r.Dx()
	vector.FillRect(dst, x, y, float32(w), float32(h), theme.line, false)
	fillGradient(dst, x, y, float32(h), w, 0, int(float64(w)*o.written))
}

func (o *outputRow) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	r := b.Bounds()
	y := r.Min.Y + (r.Dy()-bw.LineHeight(c))/2
	file := image.Rect(r.Min.X, r.Min.Y, r.Max.X-wide(c, 3*u, &o.status), r.Max.Y)
	if !o.running {
		l.LayoutWidget(&o.check, image.Rect(r.Min.X, y, r.Min.X+u, y+bw.LineHeight(c)))
		file.Min.X += max(21*u/4, r.Dx()*2/5, u+o.name.Measure(c, guigui.Constraints{}).X+u/4)
		file.Max.X = r.Max.X - o.status.Measure(c, guigui.Constraints{}).X - u/4
		l.LayoutWidget(&o.name, image.Rect(r.Min.X+u, r.Min.Y, file.Min.X, r.Max.Y))
	}
	l.LayoutWidget(&o.file, file)
	l.LayoutWidget(&o.tip.area, image.Rect(file.Min.X, r.Min.Y, r.Max.X, r.Max.Y))
	l.LayoutWidget(&o.status, image.Rect(file.Max.X, r.Min.Y, r.Max.X, r.Max.Y))
}

func (p *exportPanel) sidebar(c *guigui.Context, area image.Rectangle) image.Rectangle {
	u := bw.UnitSize(c)
	width := max(55*u/4, min(area.Dx()*36/100, 67*u/4))
	if p.root.exporting != nil && p.progress {
		// Leave room for the gauges when the sidebar only shows job status.
		width = max(11*u, area.Dx()*3/10)
	}
	area.Min.X = area.Max.X - width
	return area
}

func (p *exportPanel) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	area := b.Bounds()
	if p.browser.open {
		p.layoutBrowser(c, area, l)
		return
	}
	r := p.root
	side := p.sidebar(c, area)
	left := area
	left.Max.X = side.Min.X
	if r.exporting != nil && p.progress {
		l.LayoutWidget(&p.live, left.Inset(bw.UnitSize(c)/2))
	} else {
		switch p.preview.tab {
		case notesTab:
			l.LayoutWidget(&r.showPanel.website, area)
			return
		case descriptionTab:
			l.LayoutWidget(&r.showPanel.video, area)
			return
		case episodeTab:
			l.LayoutWidget(&r.showPanel.episode, left)
		case coverTab:
			l.LayoutWidget(&p.cover, left)
		case videoTab:
			p.preview.layout(c, l, left)
		}
	}
	if r.exporting != nil {
		u := bw.UnitSize(c)
		side = side.Inset(2 * u / 3)
		x, end, y := side.Min.X, side.Max.X, side.Min.Y
		l.LayoutWidget(&p.heading, image.Rect(x, y, end, y+u))
		l.LayoutWidget(&p.status, image.Rect(x, y+u, end, y+2*u))
		y += 5 * u / 2
		status := wide(c, 3*u, &p.columns[1])
		l.LayoutWidget(&p.columns[0], image.Rect(x, y, end-status, y+u))
		l.LayoutWidget(&p.columns[1], image.Rect(end-status, y, end, y+u))
		y += u
		step := min(5*u/4, (side.Max.Y-u-y)/p.outputs.Len())
		for i, row := range p.outputs.All() {
			l.LayoutWidget(row, image.Rect(x, y+i*step, end, y+(i+1)*step))
		}
		path := image.Rect(x, side.Max.Y-u, end, side.Max.Y)
		l.LayoutWidget(&p.columns[2], path)
		l.LayoutWidget(&p.pathTip.area, path)
		return
	}
	p.layoutSidebar(c, l, side)
}

func (p *exportPanel) Draw(c *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	if p.browser.open || !p.progress && (p.preview.tab == notesTab || p.preview.tab == descriptionTab) {
		return
	}
	side := p.sidebar(c, b.Bounds())
	x, y := float32(side.Min.X), float32(side.Min.Y)
	vector.FillRect(dst, x, y, float32(side.Dx()), float32(side.Dy()), theme.chrome, false)
	vector.StrokeLine(dst, x, y, x, float32(side.Max.Y), 1, theme.line, false)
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
	p.root.notice = locale.Say(calculatingChapterTimesText)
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

func (p *exportPanel) Tick(c *guigui.Context, _ *guigui.WidgetBounds) error {
	r := p.root
	if r.mode != exportingMix {
		return nil
	}
	if r.exporting == nil && p.progress {
		p.progress = false
		if p.preview.tab == notesTab || p.preview.tab == descriptionTab {
			p.preview.tab = episodeTab
		}
	}
	if r.exporting == nil && p.browser.plan == nil && p.browser.deleting == nil && time.Now().After(p.browser.nextCheck) {
		p.refreshFiles()
	}
	if dropped := ebiten.DroppedFiles(); dropped != nil && !c.Passthrough(p) && r.exporting == nil && !p.browser.open {
		entries, err := fs.ReadDir(dropped, ".")
		if err == nil && len(entries) == 1 && entries[0].IsDir() {
			if file, ok := entries[0].(ebiten.AbsPather); ok {
				p.pickDestination(file.AbsPath())
			}
		} else {
			r.notice = locale.Say(i18n.Message{ID: "drop-one-destination-folder", Other: "Drop one destination folder"})
		}
	}
	select {
	case result := <-p.copying:
		p.stopCopy()
		if result.err != nil {
			r.notice = locale.Say(i18n.Message{ID: "cannot-copy", Other: "Cannot copy: {{.Error}}"}, locale.With{"Error": result.err})
			break
		}
		if copyText(string(result.text)) {
			r.notice = strings.TrimSpace(locale.Say(i18n.Message{
				ID:    "timestamps-copied",
				Other: "Timestamps copied.",
			}) + " " + result.warning)
		} else {
			r.notice = locale.Say(i18n.Message{
				ID:    "cannot-copy-timestamps-to-the-clipboard",
				Other: "Cannot copy timestamps to the clipboard",
			})
		}
	default:
	}
	p.preview.tick()
	return nil
}
