package desktop

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"image"
	"image/png"
	"slices"
	"strings"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/guigui-gui/guigui/basicwidget/basicwidgetdraw"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/transcription"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

//go:embed flags/*.png
var flagFiles embed.FS

var flagImages = map[string]*ebiten.Image{}

func flagImage(code string) *ebiten.Image {
	if img := flagImages[code]; img != nil {
		return img
	}
	data, err := flagFiles.ReadFile("flags/" + code + ".png")
	if err != nil {
		panic(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	flagImages[code] = ebiten.NewImageFromImage(img)
	return flagImages[code]
}

// flag draws the flag of a language with its left edge at x.
func (c liveCanvas) flag(code string, x, y int) {
	h := 3 * c.u / 4
	r := image.Rect(x, y-h/2, x+4*h/3, y-h/2+h)
	c.fill(r.Inset(-1), theme.line)
	c.picture(flagImage(code), r)
}

// offered lists the languages in the order of their names. Arabic waits until
// Studio can show it.
func offered() []string {
	codes := slices.DeleteFunc(slices.Clone(transcription.DesktopModels[0].Languages), func(code string) bool { return code == "ar" })
	slices.SortFunc(codes, func(a, b string) int { return strings.Compare(languageName(a), languageName(b)) })
	return codes
}

// newLanguage is the first choice for a new project.
func newLanguage() string {
	if root, err := transcription.StudioRoot(); err == nil {
		if last := transcription.LastLanguage(root); slices.Contains(offered(), last) {
			return last
		}
	}
	return "en"
}

// newProject is the screen where the producer confirms the recordings, the
// profile and the language. Nothing starts before Create project.
type newProject struct {
	guigui.DefaultWidget
	root                           *importer
	open                           bool
	ring                           focusRing
	recordings                     []*recording
	removes, tiles                 guigui.WidgetSlice[*control]
	choose, speaks, model          control
	earlier, later, cancel, create control
	installed                      []profile.Settings
	profile, language, message     string
	usual                          string // The language that the profile chose, or empty.
	first, inView                  int    // The first tile in view, and how many there are.
	returning                      bool   // From the profile editor, perhaps with a new one.
	menu                           bw.PopupMenu[int]
	menuRows                       menuRows
	menuOpen                       bool
	slots                          chan struct{}
	cached                         review.Cached
	found                          chan review.Cached // While Studio looks for it.
	sought                         string             // What it belongs to.
	stopLooking                    context.CancelFunc
	again                          *bool // Transcribe again, or nil until the producer chooses.
}

type recording struct {
	path, name string
	measured   review.Recording // Safe to read once ready.
	ready      bool
	err        error
	done       chan struct{}
	cancel     context.CancelFunc
	row        preparingRow
}

func (p *newProject) show(paths []string) {
	if !p.open {
		p.open, p.message, p.root.message = true, "", ""
		p.ring = focusRing{}
		p.language = newLanguage()
		p.profile, p.usual = profile.Last().ID, ""
		p.loadProfiles()
		if err := p.root.findModels(); err != nil {
			p.message = err.Error()
		}
	}
	p.add(paths)
}

func (p *newProject) leave() {
	p.open, p.message = false, ""
	for _, r := range p.recordings {
		r.cancel()
	}
	p.recordings = nil
	p.look()
}

// wanted identifies the recordings and the language that the producer chose.
func (p *newProject) wanted() string {
	if len(p.recordings) == 0 {
		return ""
	}
	return p.language + "\x00" + strings.Join(p.paths(), "\x00")
}

func (p *newProject) paths() []string {
	paths := make([]string, len(p.recordings))
	for i, r := range p.recordings {
		paths[i] = r.path
	}
	return paths
}

// look finds the work that this computer already holds on these recordings.
func (p *newProject) look() {
	if want := p.wanted(); want != p.sought {
		if p.stopLooking != nil {
			p.stopLooking()
		}
		p.sought, p.cached, p.again, p.found, p.stopLooking = want, review.Cached{}, nil, nil, nil
		root, err := transcription.StudioRoot()
		if want == "" || err != nil {
			return
		}
		ctx, cancel := context.WithCancel(p.root.ctx)
		found, paths, language := make(chan review.Cached, 1), p.paths(), p.language
		p.found, p.stopLooking = found, cancel
		go func() { found <- review.FindCached(ctx, root, paths, language) }()
	}
	select {
	case p.cached = <-p.found:
		p.found = nil
		p.stopLooking()
	default:
	}
}

func (p *newProject) held() bool { return p.cached.Transcripts || p.cached.Review }

// reuses reports that the project starts from work on this computer. A
// transcript from another model or from earlier rules gives way to a new one, but
// earlier edits stay until the producer says otherwise.
func (p *newProject) reuses() bool {
	active := p.root.catalogue.active
	switch {
	case !p.held():
		return false
	case active == "":
		return true
	case p.again != nil:
		return !*p.again
	}
	return p.cached.Review || p.cached.Model == active && !p.cached.Outdated
}

// transcript says where the words come from, and offers the other source.
func (p *newProject) transcript() modelState {
	s := p.root.catalogue.state()
	if !p.held() {
		return s
	}
	choose := func(again bool) func() { return func() { p.again = &again } }
	if p.reuses() {
		s = modelState{glyph: "check", colour: theme.accent.fill, text: locale.Say(i18n.Message{ID: "transcript-is-ready", Other: "Transcript is ready"})}
		if p.cached.Review {
			s.text = locale.Say(i18n.Message{ID: "your-earlier-edits", Other: "Your earlier edits"})
		}
		if p.root.catalogue.active != "" {
			s.action, s.act = locale.Say(i18n.Message{ID: "transcribe-again", Other: "Transcribe again"}), choose(true)
		}
		return s
	}
	keep := locale.Say(i18n.Message{ID: "use-the-last-one", Other: "Use the last one"})
	if p.cached.Review {
		keep, s.note = locale.Say(i18n.Message{ID: "keep-them", Other: "Keep them"}), locale.Say(i18n.Message{
			ID:    "this-replaces-your-earlier-edits",
			Other: "This replaces your earlier edits.",
		})
	}
	if s.act == nil {
		s.text, s.action, s.act = locale.Say(i18n.Message{ID: "new-transcript", Other: "New transcript"}), keep, choose(false)
	}
	return s
}

func (p *newProject) add(paths []string) {
	if p.slots == nil {
		p.slots = make(chan struct{}, 3) // Each decoded recording needs much memory.
	}
	for _, path := range paths {
		if isProject([]string{path}) {
			p.message = locale.Say(i18n.Message{
				ID:    "open-a-jive-project-on-its-own",
				Other: "Open a .jive project on its own.",
			})
			continue
		}
		if slices.ContainsFunc(p.recordings, func(r *recording) bool { return r.path == path }) {
			continue
		}
		ctx, cancel := context.WithCancel(p.root.ctx)
		r := &recording{path: path, done: make(chan struct{}), cancel: cancel}
		p.recordings = append(p.recordings, r)
		go func() {
			defer close(r.done)
			p.slots <- struct{}{}
			defer func() { <-p.slots }()
			if r.err = ctx.Err(); r.err == nil {
				r.measured, r.err = review.Measure(ctx, path)
			}
		}()
	}
	p.arrive()
}

// The import sorts the recordings in the same way, so each presenter keeps the
// colour that this screen shows.
func (p *newProject) arrive() {
	slices.SortFunc(p.recordings, func(a, b *recording) int { return strings.Compare(a.path, b.path) })
	if len(p.recordings) == 0 {
		return
	}
	names, _ := review.RecordingNames(p.paths())
	for i, r := range p.recordings {
		r.name = names[i]
	}
}

func (p *newProject) loadProfiles() {
	known := p.installed
	var err error
	if p.installed, err = profile.List(); err != nil {
		p.message = err.Error()
	}
	p.root.looks.find(p.root.ctx, p.installed)
	chosen := p.profile
	for _, s := range p.installed {
		if p.fresh(known, s.ID) {
			chosen = s.ID // The producer made it for this project.
		}
	}
	p.pick(chosen)
	p.first = max(0, p.position(p.profile))
	p.returning = false
}

func (p *newProject) position(id string) int {
	return slices.IndexFunc(p.installed, func(s profile.Settings) bool { return s.ID == id })
}

// pick chooses a profile and the usual language of its show. The producer can
// change the language afterwards.
func (p *newProject) pick(id string) {
	usual := ""
	if i := p.position(id); i < 0 {
		id = ""
	} else if slices.Contains(offered(), p.installed[i].Language) {
		usual = p.installed[i].Language
	}
	switch {
	case id == p.profile && usual == p.usual:
		return
	case usual != "":
		p.language = usual
	case p.usual != "" && p.language == p.usual:
		p.language = newLanguage()
	}
	p.profile, p.usual = id, usual
}

// fresh reports a profile that arrived while this screen was open.
func (p *newProject) fresh(known []profile.Settings, id string) bool {
	return p.returning && !slices.ContainsFunc(known, func(s profile.Settings) bool { return s.ID == id })
}

func (p *newProject) Tick(c *guigui.Context, _ *guigui.WidgetBounds) error {
	for _, r := range p.recordings {
		if !r.ready {
			select {
			case <-r.done:
				r.ready = true
				guigui.RequestRebuild()
				guigui.RequestRedraw(p)
			default:
			}
		} else if r.row.grown < 0.995 {
			r.row.grown += (1 - r.row.grown) / 8
			guigui.RequestRedraw(p)
		}
	}
	p.look()
	menu := p.menuOpen
	p.menuOpen = p.menu.IsOpen()
	if !p.root.front() || menu || p.menuOpen {
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		p.leave()
		guigui.RequestRebuild()
		return nil
	}
	p.ring.keys(c)
	return nil
}

func (p *newProject) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	k.WriteInt(len(p.recordings))
	for _, r := range p.recordings {
		k.WriteString(r.name)
		k.WriteBool(r.ready)
	}
	k.WriteInt(len(p.installed))
	k.WriteInt(p.first)
	k.WriteString(p.profile)
	k.WriteString(p.language)
	k.WriteString(p.message)
	k.WriteString(p.sought)
	k.WriteBool(p.found != nil)
	k.WriteBool(p.cached.Transcripts)
	k.WriteBool(p.cached.Review)
	k.WriteBool(p.reuses())
	p.root.catalogue.writeProgress(k)
	p.ring.writeStateKey(k)
}

// missing says why Create project must wait.
func (p *newProject) missing() string {
	reading := false
	for _, r := range p.recordings {
		if r.ready && r.err != nil {
			return locale.Say(i18n.Message{ID: "remove-unreadable", Other: "Remove {{.File}}, which Studio cannot read"}, locale.With{"File": r.name})
		}
		reading = reading || !r.ready
	}
	m := &p.root.catalogue
	switch {
	case len(p.recordings) == 0:
		return locale.Say(i18n.Message{ID: "add-a-recording-to-begin", Other: "Add a recording to begin"})
	case m.pending != nil && !p.reuses():
		return locale.Say(i18n.Message{
			ID:    "waiting-for-the-transcription-model",
			Other: "Waiting for the transcription model",
		})
	case m.active == "" && !p.reuses():
		return locale.Say(i18n.Message{ID: "choose-a-transcription-model", Other: "Choose a transcription model"})
	case reading || p.found != nil || p.sought != p.wanted():
		return locale.Say(i18n.Message{ID: "reading-the-recordings", Other: "Reading the recordings"})
	}
	return ""
}

func (p *newProject) start() {
	in := review.Import{Language: p.language, Fresh: p.held() && !p.reuses()}
	for _, r := range p.recordings {
		in.Recordings = append(in.Recordings, r.measured)
	}
	p.message = ""
	p.root.create(in, p.profile)
}

func (p *newProject) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	v := p.root
	p.ring.reset()
	p.removes.SetLen(len(p.recordings))
	for i, r := range p.recordings {
		remove := p.removes.At(i)
		remove.look, remove.glyph = quiet, "cancel"
		remove.act = func() {
			r.cancel()
			p.recordings = slices.DeleteFunc(p.recordings, func(other *recording) bool { return other == r })
			p.arrive()
		}
		p.ring.add(a, remove)
	}
	p.choose.glyph, p.choose.text = "folder", locale.Say(i18n.Message{ID: "choose-files", Other: "Choose files…"})
	p.choose.act = func() {
		v.child.chooser.files(locale.Say(i18n.Message{ID: "choose-recordings", Other: "Choose recordings"}), &p.message, p.add)
	}
	p.ring.add(a, &p.choose)
	p.buildTiles(a)

	p.speaks.state = p.language
	p.speaks.paint = func(c liveCanvas, r image.Rectangle, over bool) {
		u, middle := c.u, (r.Min.Y+r.Max.Y)/2
		if over {
			basicwidgetdraw.DrawRoundedRect(c.ctx, c.dst, r, theme.raised, u/4)
		}
		c.flag(p.language, r.Min.X+u/2, middle)
		c.put(languageName(p.language), r.Min.X+2*u, middle, 1.05, theme.ink, true, text.AlignStart)
		c.glyph("down", image.Pt(r.Max.X-3*u/4, middle), 2*u/3, theme.subtle)
	}
	p.speaks.act = func() { p.menu.SetOpen(true) }
	p.ring.add(a, &p.speaks)
	if state := p.transcript(); state.act != nil {
		p.model.text, p.model.act = state.action, state.act
		p.ring.add(a, &p.model)
	}
	p.cancel.text, p.cancel.act = locale.Say(cancelText), p.leave
	p.ring.add(a, &p.cancel)
	p.create.text, p.create.look, p.create.act = locale.Say(i18n.Message{ID: "create-project", Other: "Create project"}), primary, nil
	if p.missing() == "" {
		p.create.act = p.start
	}
	p.ring.add(a, &p.create)

	a.AddWidget(&p.menu)
	p.menuRows.languages(&p.menu, "", p.language, func(code string) { p.language = code })
	return nil
}

// buildTiles adds a tile for each profile in view, then No profile and New….
func (p *newProject) buildTiles(a *guigui.ChildAdder) {
	total := len(p.installed) + 2
	p.tiles.SetLen(total)
	p.inView = max(3, min(total, 4))
	p.first = max(0, min(p.first, total-p.inView))
	for i := p.first; i < min(total, p.first+p.inView); i++ {
		tile := p.tiles.At(i)
		name, glyph := "", ""
		var cover *ebiten.Image
		chosen, creates := false, false
		switch i - len(p.installed) {
		case 0:
			name, glyph, chosen = locale.Say(noProfileText), "microphone", p.profile == ""
			tile.act = func() { p.pick("") }
		case 1:
			name, creates = locale.Say(i18n.Message{
				ID:          "new-profile-ask",
				Description: "A button that creates a podcast profile.",
				Other:       "New…",
			}), true
			tile.act = func() { p.root.profiles.open(nil); p.root.profiles.begin(""); p.returning = true }
		default:
			s := p.installed[i]
			name, glyph, chosen, cover = s.Name, "cover", p.profile == s.ID, p.root.looks.cover(s.Revision)
			tile.act = func() { p.pick(s.ID) }
		}
		tile.state = fmt.Sprint(name, chosen, cover != nil)
		tile.paint = func(c liveCanvas, r image.Rectangle, over bool) {
			u := c.u
			square := image.Rect(r.Min.X+u/3, r.Min.Y+u/3, r.Max.X-u/3, r.Min.Y+u/3+r.Dx()-2*u/3)
			middle := square.Min.Add(square.Size().Div(2))
			edge, ink, width := theme.line, theme.subtle, 1
			if over {
				edge, ink = theme.subtle, theme.ink
			}
			if chosen {
				edge, ink, width = theme.accent.fill, theme.ink, 3
			}
			switch {
			case creates:
				c.dashes(square, edge)
				c.put("+", middle.X, middle.Y, 2.6, ink, false, text.AlignCenter)
			case cover != nil:
				c.box(square, theme.chrome, edge, width)
				c.picture(cover, square)
			default:
				c.box(square, theme.chrome, edge, width)
				c.glyph(glyph, middle, 3*u/2, theme.subtle)
			}
			if chosen {
				badge := image.Rect(-u, -u/3, u/3, u).Add(image.Pt(square.Max.X, square.Min.Y))
				basicwidgetdraw.DrawRoundedRect(c.ctx, c.dst, badge, theme.accent.fill, 2*u/3)
				c.glyph("check", badge.Min.Add(badge.Size().Div(2)), 3*u/4, theme.chrome)
			}
			scale := 1.0
			if square.Dx() < 4*u {
				scale = 0.9 // Four tiles in the smallest window.
			}
			c.put(c.fit(name, scale, chosen, r.Dx()-u/4), middle.X, square.Max.Y+3*u/4, scale, ink, chosen, text.AlignCenter)
		}
		p.ring.add(a, tile)
	}
	if total <= p.inView {
		return
	}
	p.earlier.act, p.later.act = nil, nil
	p.earlier.paint, p.later.paint = pageArrow(&p.earlier, "‹"), pageArrow(&p.later, "›")
	if p.first > 0 {
		p.earlier.act = func() { p.first-- }
	}
	if p.first+p.inView < total {
		p.later.act = func() { p.first++ }
	}
	p.ring.add(a, &p.earlier)
	p.ring.add(a, &p.later)
}

func pageArrow(v *control, arrow string) func(liveCanvas, image.Rectangle, bool) {
	return func(c liveCanvas, r image.Rectangle, over bool) {
		clr := theme.subtle
		switch {
		case v.act == nil:
			clr = blend(theme.paper, theme.subtle, 0.4)
		case over:
			clr = theme.ink
		}
		middle := r.Min.Add(r.Size().Div(2))
		c.put(arrow, middle.X, middle.Y, 2, clr, true, text.AlignCenter)
	}
}

// The places of a screen that both Layout and Draw need.
type newProjectPlan struct {
	page, drop, card image.Rectangle
	top, split, foot int // Below the title, the end of the left side, and the buttons.
	right, row, size int
	tiles, gap, note int
}

func (p *newProject) plan(b image.Rectangle, u int) newProjectPlan {
	r := page(b, u, 42)
	v := newProjectPlan{page: r, top: r.Min.Y + 2*u, foot: r.Max.Y - 3*u/2}
	v.split = r.Min.X + r.Dx()*56/100 - u
	y := v.top + 3*u/2
	if n := len(p.recordings); n == 0 {
		v.drop = image.Rect(r.Min.X, y, v.split, v.foot-u)
	} else {
		room := v.foot - y
		v.row = min(3*u, (room-5*u)/n)
		if v.row < 3*u/2 {
			v.row = min(3*u/2, (room-3*u)/n) // Many presenters. Keep only the button below.
		}
		y += n * v.row
		v.drop = image.Rect(r.Min.X, y+u/6, v.split, min(v.foot-u, y+9*u/2))
	}
	v.right, v.tiles = v.split+3*u/2, v.top+7*u/4
	height := 13 * u / 4
	if state := p.transcript(); state.note != "" {
		height += 3 * u / 2
	}
	width, k := r.Max.X-v.right, p.inView
	v.size = min((width-(k-1)*u/2)/k, 5*u, v.foot-u/4-height-v.tiles-19*u/4)
	v.gap = (width - k*v.size) / (k - 1)
	v.note = v.tiles + v.size + 2*u
	v.card = image.Rect(v.right, v.note+11*u/4, r.Max.X, v.note+11*u/4+height)
	return v
}

func (p *newProject) modelButton(ctx *guigui.Context) int {
	c := liveCanvas{ctx: ctx, u: bw.UnitSize(ctx)}
	return max(3*c.u, c.measure(p.model.text, 1, false)+c.u)
}

func (p *newProject) recordingRow(v newProjectPlan, i, u int) image.Rectangle {
	y := v.top + 3*u/2 + i*v.row
	return image.Rect(v.page.Min.X, y, v.split, y+v.row-max(u/6, v.row/9))
}

func (p *newProject) Layout(ctx *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(ctx)
	v := p.plan(b.Bounds(), u)
	for i := range p.recordings {
		row := p.recordingRow(v, i, u)
		middle := (row.Min.Y + row.Max.Y) / 2
		half := min(u/2, row.Dy()/2-2)
		p.ring.place(l, p.removes.At(i), image.Rect(row.Max.X-u-half, middle-half, row.Max.X-u+half, middle+half))
	}
	x, y := (v.drop.Min.X+v.drop.Max.X)/2, (v.drop.Min.Y+v.drop.Max.Y)/2
	if v.drop.Dy() < 3*u {
		y -= 5 * u / 8 // No room for the text.
	}
	half := wide(ctx, 6*u, &p.choose) / 2
	p.ring.place(l, &p.choose, image.Rect(x-half, y, x+half, y+5*u/4))
	for i := range p.inView {
		if p.first+i >= p.tiles.Len() {
			break
		}
		at := v.right + i*(v.size+v.gap)
		tile := image.Rect(at, v.tiles, at+v.size, v.tiles+v.size)
		l.LayoutWidget(p.tiles.At(p.first+i), image.Rect(tile.Min.X-u/3, tile.Min.Y-u/3, tile.Max.X+u/3, tile.Max.Y+5*u/4).Inset(-1))
		p.ring.mark(p.tiles.At(p.first+i), tile)
	}
	if p.tiles.Len() > p.inView {
		p.ring.place(l, &p.earlier, image.Rect(v.page.Max.X-5*u/2, v.top, v.page.Max.X-3*u/2, v.top+u))
		p.ring.place(l, &p.later, image.Rect(v.page.Max.X-u, v.top, v.page.Max.X, v.top+u))
	}
	speaks := image.Rect(v.card.Min.X+u/4, v.card.Min.Y+3*u/8, v.card.Max.X-u/4, v.card.Min.Y+13*u/8)
	p.ring.place(l, &p.speaks, speaks)
	l.LayoutWidget(&p.menu, image.Rectangle{Min: image.Pt(speaks.Min.X, speaks.Max.Y), Max: speaks.Max})
	p.ring.place(l, &p.model, image.Rect(v.card.Max.X-u/2-p.modelButton(ctx), v.card.Min.Y+13*u/8, v.card.Max.X-u/2, v.card.Min.Y+23*u/8))
	create := v.page.Max.X - wide(ctx, 7*u, &p.create)
	p.ring.place(l, &p.cancel, image.Rect(create-u/2-wide(ctx, 7*u/2, &p.cancel), v.foot, create-u/2, v.page.Max.Y))
	p.ring.place(l, &p.create, image.Rect(create, v.foot, v.page.Max.X, v.page.Max.Y))
}

func (p *newProject) Draw(ctx *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	u := bw.UnitSize(ctx)
	c, v := liveCanvas{ctx: ctx, dst: dst, u: u}, p.plan(b.Bounds(), u)
	c.fill(b.Bounds(), theme.paper)
	c.header(v.page, locale.Say(newProjectText), "")
	p.drawRecordings(c, v)

	heading := func(value string, x, y int) { c.put(value, x, y, 1.2, theme.ink, true, text.AlignStart) }
	heading(locale.Say(podcastProfileText), v.right, v.top+u/2)
	about := locale.Say(i18n.Message{
		ID:    "artwork-music-tags-and-templates",
		Other: "Artwork, music, tags and templates.",
	})
	if p.profile == "" {
		about = locale.Say(i18n.Message{
			ID:    "you-can-choose-a-profile-later-in-show",
			Other: "You can choose a profile later in Show.",
		})
	}
	c.put(about, v.right, v.note, 0.98, theme.subtle, false, text.AlignStart)
	heading(locale.Say(i18n.Message{
		ID:          "transcription",
		Description: "The heading of the choice of language and model.",
		Other:       "Transcription",
	}), v.right, v.note+7*u/4)
	c.box(v.card, theme.chrome, theme.line, 1)
	state, y := p.transcript(), v.card.Min.Y+9*u/4
	c.glyph(state.glyph, image.Pt(v.card.Min.X+5*u/4, y), 3*u/4, state.colour)
	x, end := v.card.Min.X+9*u/4, v.card.Max.X-u/2
	if state.act != nil {
		end -= p.modelButton(ctx) + u/4
	}
	if c.measure(state.text, 1.05, false) > end-x {
		c.note(state.text, x, y, end-x, theme.subtle, text.AlignStart)
	} else {
		c.put(state.text, x, y, 1.05, theme.subtle, false, text.AlignStart)
	}
	if state.done > 0 {
		c.progress(image.Rect(v.card.Min.X, v.card.Max.Y-u/6, v.card.Max.X, v.card.Max.Y), state.done, true, 0)
	}
	if state.note != "" {
		c.note(state.note, v.card.Min.X+3*u/4, v.card.Max.Y-u, v.card.Dx()-3*u/2, theme.warning.text, text.AlignStart)
	}

	message, colour := p.missing(), theme.subtle
	if p.message != "" {
		message, colour = p.message, theme.warning.text
	}
	if message != "" {
		end := v.page.Max.X - 23*u/2
		c.note(message, end, v.foot+3*u/4, end-v.page.Min.X, colour, text.AlignEnd)
	}
	p.ring.draw(c)
}

func (p *newProject) drawRecordings(c liveCanvas, v newProjectPlan) {
	u := c.u
	c.put(locale.Say(recordingsText), v.page.Min.X, v.top+u/2, 1.2, theme.ink, true, text.AlignStart)
	if n := len(p.recordings); n > 0 {
		people, length := locale.Say(i18n.Message{
			ID:    "presenters",
			One:   "{{.Count}} presenter",
			Other: "{{.Count}} presenters",
		}, locale.With{"Count": n}), int64(0)
		for _, r := range p.recordings {
			if r.ready {
				length = max(length, r.measured.Sound.DurationMS)
			}
		}
		if length > 0 {
			people = facts(people, hours(length))
		}
		c.put(people, v.split, v.top+u/2, 1, theme.subtle, false, text.AlignEnd)
	}
	names := 0
	for _, r := range p.recordings {
		names = max(names, min(8*u, c.measure(r.name, 1.2, true)))
	}
	for i, r := range p.recordings {
		row, tone := p.recordingRow(v, i, u), theme.presenter(i)
		c.box(row, theme.chrome, theme.line, 1)
		basicwidgetdraw.DrawRoundedRect(c.ctx, c.dst, image.Rect(row.Min.X, row.Min.Y, row.Min.X+u/5, row.Max.Y), tone.fill, u/12)
		middle := (row.Min.Y + row.Max.Y) / 2
		c.put(c.fit(r.name, 1.2, true, names), row.Min.X+3*u/4, middle, 1.2, tone.text, true, text.AlignStart)
		left := row.Min.X + max(4*u, 5*u/4+names)
		if r.ready && r.err != nil {
			c.put(c.fit(locale.Say(i18n.Message{ID: "studio-cannot-read-this-file", Other: "Studio cannot read this file"}), 1, false, row.Max.X-2*u-left), left, middle, 1, theme.warning.text, false, text.AlignStart)
			continue
		}
		r.row.done = 1
		tone.fill = blend(theme.chrome, tone.fill, 0.8)
		var levels []float64
		if r.ready {
			levels = r.measured.Sound.Levels
		}
		r.row.draw(c, image.Rect(left, row.Min.Y+row.Dy()/8, row.Max.X-2*u, row.Max.Y-row.Dy()/8), levels, tone)
	}
	c.dashes(v.drop, theme.line)
	if v.drop.Dy() < 3*u {
		return
	}
	x, y := (v.drop.Min.X+v.drop.Max.X)/2, (v.drop.Min.Y+v.drop.Max.Y)/2-3*u/4
	if len(p.recordings) > 0 {
		c.put(locale.Say(i18n.Message{ID: "drop-more-recordings-here", Other: "Drop more recordings here"}), x, y, 1.05, theme.subtle, false, text.AlignCenter)
		return
	}
	c.put(locale.Say(i18n.Message{ID: "drop-your-recordings-here", Other: "Drop your recordings here"}), x, y-u, 1.2, theme.ink, true, text.AlignCenter)
	c.put(locale.Say(i18n.Message{
		ID:    "one-flac-or-wav-for-each-presenter",
		Other: "One FLAC or WAV for each presenter",
	}), x, y, 1.05, theme.subtle, false, text.AlignCenter)
}

func hours(ms int64) string {
	s := ms / 1000
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
