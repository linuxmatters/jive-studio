package desktop

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/linuxmatters/jive-studio/internal/language"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// The transcript stays intact. Rebuild its visible suggestions and the
// playback clock from the same saved cuts and mutes after opening or realigning.
func (e *editor) attachSession(s *review.Session) {
	e.session = s
	e.suggestions = e.markers
	if len(s.Corrections) > 0 {
		e.document = newDocument(s.Language(), e.turns, s.Corrections...)
	}
	if len(s.Cuts) > 0 || len(s.Ignored) > 0 || !s.Music.IsZero() || s.StartFrame != nil || s.EndFrame != nil {
		e.applyPassages(0)
	}
}

func (e *editor) applyPassages(pos int) {
	e.player.Pause()
	e.endPreview()
	e.reviewIndex = -1
	e.remix(pos)
	e.selectTime(e.player.Position(), e.player.Position(), e.selectedTrack)
}

// The transcript, waveform and marker arrows share this list. Expanding a
// fold reveals the text, not suggestions for speech outside the programme.
func (e *editor) reviewMarkers(edits []edit) (markers, ignored []marker) {
	lo, hi := e.programme()
	for _, a := range edits {
		// Keep Restore for an edit that still affects the programme. A larger
		// shared cut hides smaller edits until the producer restores it.
		if a.End <= lo || a.Start >= hi || slices.ContainsFunc(edits, func(c edit) bool {
			return c.Speaker < 0 && c.Start <= a.Start && c.End >= a.End &&
				(c.Start < a.Start || c.End > a.End)
		}) {
			continue
		}
		kind := cutMarker
		if a.Speaker >= 0 {
			kind = muteMarker
		}
		markers = append(markers, marker{a, e.cutRow(a), kind, true})
	}
	retained := func(a edit) bool {
		return a.Start >= lo && a.End <= hi && e.duration(a) == a.End-a.Start &&
			(a.Speaker < 0 || e.canMute(a))
	}
	for _, m := range e.suggestions {
		if m.kind != review.SyncMarker && !retained(m.edit) {
			continue
		}
		if m.kind == review.RestartMarker || m.kind == review.RepetitionMarker {
			if repeat, ok := e.secondOccurrence(m); !ok || !retained(repeat.edit) {
				continue // Cutting the first as well would lose the words.
			}
		}
		if s := e.session; s != nil && slices.ContainsFunc(s.Ignored, func(v review.Ignored) bool { return m.matches(v, s.OriginFrame) }) {
			ignored = append(ignored, m)
			continue
		}
		markers = append(markers, m)
	}
	slices.SortStableFunc(markers, func(a, b marker) int { return cmp.Compare(a.Start, b.Start) })
	return markers, ignored
}

// Compare the middle, because a small sync adjustment can move the marker.
func (m marker) matches(v review.Ignored, origin int) bool {
	middle := origin + (v.StartFrame+v.EndFrame)/2
	return v.Kind == m.kind && v.Track == m.Speaker+1 && middle >= m.Start && middle < m.End
}

func (e *editor) ignoreMarker(m marker, ignore bool) {
	origin := e.session.OriginFrame
	prior := e.decisions()
	next := prior
	if ignore {
		next.ignored = append(slices.Clone(prior.ignored),
			review.Ignored{Kind: m.kind, StartFrame: m.Start - origin, EndFrame: m.End - origin, Track: m.Speaker + 1})
	} else {
		next.ignored = slices.DeleteFunc(slices.Clone(prior.ignored), func(v review.Ignored) bool { return m.matches(v, origin) })
	}
	if e.saveInPlace(next) {
		e.editUndo, e.editRedo = append(e.editUndo, prior), nil
	}
}

// Ignoring a marker changes no audio, so keep playback and the selection.
func (e *editor) refreshMarkers() {
	previous, index := e.markers, e.reviewIndex
	e.markers, e.ignored = e.reviewMarkers(e.savedEdits())
	if p := e.previewing; p != nil {
		e.previewing = nil
		if i := slices.Index(e.markers, *p); i >= 0 {
			e.previewing = &e.markers[i]
		}
	}
	if index < 0 {
		return
	}
	m := previous[index]
	e.reviewIndex = slices.Index(e.markers, m)
	if e.reviewIndex >= 0 {
		return
	}
	e.secondAttempt = span{}
	if !e.player.Playing() {
		// A preview stops after the marker. Return, so that the next marker
		// is not skipped.
		e.seek(m.Start, m.row, e.caretAt(m.Start, m.Speaker))
	}
}

// Keep Restore next to the original action, even if another turn starts
// at the same time. A manual edit may not match any suggestion.
func (e *editor) cutRow(a edit) int {
	if a.Speaker >= 0 {
		if i := markerRow(e.turns, muteMarker, a); i >= 0 {
			return i
		}
		return e.rowAt(a.Start)
	}
	for _, m := range e.suggestions {
		switch m.kind {
		case review.PauseMarker:
			if a.Start >= m.Start && a.End <= m.End {
				return m.row
			}
		case review.RestartMarker, review.HesitationMarker, review.RepetitionMarker:
			if e.cutsMarker(a, m) {
				return m.row
			}
			if repeat, ok := e.repeatMarker(m); ok && e.cutsMarker(a, repeat) {
				return repeat.row
			}
		}
	}
	// Another turn or a pause can start just before the words removed.
	for i, t := range e.turns {
		if t.Speaker >= 0 && slices.ContainsFunc(t.Words, a.covers) {
			return i
		}
	}
	return e.rowAt(a.Start)
}

// A cut from a marker can also hold a pause beside it, so compare the words.
func (e *editor) cutsMarker(a edit, m marker) bool {
	return a.Speaker < 0 && m.Speaker >= 0 && a.covers(word{Start: m.Start, End: m.End}) &&
		!slices.ContainsFunc(e.turns, func(t turn) bool {
			return t.Speaker == m.Speaker && slices.ContainsFunc(t.Words, func(w word) bool {
				return a.covers(w) && !m.covers(w)
			})
		})
}

// What the button of a marker does.
type markerAction int

const (
	noAction markerAction = iota
	restoreAction
	shortenAction
	muteAction
	cutAction
)

// The action belongs to the displayed words, not the latest preview.
func (e *editor) markerAction(m marker) (action markerAction, risk string, target edit) {
	if e.session == nil || !e.session.Synced() {
		return
	}
	if m.applied {
		return restoreAction, "", m.edit
	}
	if m.kind == review.PauseMarker {
		if a, _, ok := e.pauseCut(m); ok {
			return shortenAction, e.cutRisk(a, true), a
		}
		return
	}
	if m.Speaker < 0 {
		return
	}
	switch m.kind {
	case review.OverlapMarker:
		return muteAction, "", m.edit
	case review.RestartMarker, review.HesitationMarker, review.RepetitionMarker:
		return cutAction, e.cutRisk(m.edit, true), wordCut(e.session, m.edit)
	}
	return
}

func wordCut(s *review.Session, a edit) edit {
	start, end := s.OnePause(a.Start, a.End)
	return edit{start, end, -1}
}

// An edit covers a word when it covers the middle of the word.
func (a edit) covers(w word) bool {
	middle := (w.Start + w.End) / 2
	return middle >= a.Start && middle < a.End
}

// The largest shared cut comes first, because restoring a smaller edit
// inside it changes nothing that the producer can hear.
func (e *editor) editAt(row, j int) (marker, bool) {
	s, t := e.session, e.turns[row]
	var found marker
	if s == nil || !s.Synced() {
		return found, false
	}
	for _, c := range s.Cuts {
		a := edit{c.StartFrame + s.OriginFrame, c.EndFrame + s.OriginFrame, c.MuteTrack - 1}
		if !a.covers(t.Words[j]) || a.Speaker >= 0 && a.Speaker != t.Speaker {
			continue
		}
		if !found.applied || a.Speaker < 0 && (found.Speaker >= 0 || a.End-a.Start > found.End-found.Start) {
			found = marker{edit: a, row: row, applied: true}
		}
	}
	return found, found.applied
}

// Several edits can share a row, so name the one that Restore reverses.
func (e *editor) restoreTip(m marker) string {
	a := m.edit
	if t := e.turns[m.row]; a.Speaker < 0 && t.Speaker == pauseRow && a.Start >= t.start() && a.End <= t.end() {
		length := e.duration(edit{t.start(), t.end(), -1}) + a.End - a.Start
		return locale.Say(i18n.Message{ID: "restore-the-pause", Other: "Restore the pause to {{.Seconds}} s"}, locale.With{"Seconds": locale.Decimal(float64(length)/playbackRate, 2)})
	}
	text := e.wordsIn(a)
	seconds := float64(a.End-a.Start) / playbackRate
	switch {
	case a.Speaker >= 0 && text != "":
		return locale.Say(i18n.Message{
			ID:          "restore-muted-words",
			Description: "Name is a presenter.",
			Other:       "Restore {{.Name}}'s muted \"{{.Words}}\"",
		}, locale.With{"Name": e.presenters[a.Speaker], "Words": text})
	case a.Speaker >= 0:
		return locale.Say(i18n.Message{
			ID:          "restore-muted-audio",
			Description: "Name is a presenter.",
			Other:       "Restore {{.Seconds}} s of {{.Name}}'s muted audio",
		}, locale.With{"Seconds": locale.Decimal(seconds, 2), "Name": e.presenters[a.Speaker]})
	case text != "":
		return locale.Say(i18n.Message{
			ID:          "restore-cut-words",
			Description: "Cut is a participle: words that were cut.",
			Other:       "Restore the cut \"{{.Words}}\"",
		}, locale.With{"Words": text})
	}
	return locale.Say(i18n.Message{ID: "restore-cut-audio", Other: "Restore {{.Seconds}} s of cut audio"}, locale.With{"Seconds": locale.Decimal(seconds, 2)})
}

// Shorten the displayed words that an edit covers to fit a menu or tooltip.
func (e *editor) wordsIn(a edit) string {
	var text string
	var last span
	for i, t := range e.turns {
		if t.Speaker < 0 || a.Speaker >= 0 && t.Speaker != a.Speaker {
			continue
		}
		for j, w := range t.Words {
			// A corrected phrase shares one span across its original words.
			s := e.spans[i][j]
			if !a.covers(w) || s == last {
				continue
			}
			if text != "" {
				text += language.Gap(e.session.Language(), text, e.text[s.start:s.end])
			}
			text += e.text[s.start:s.end]
			last = s
		}
	}
	if r := []rune(text); len(r) > 40 {
		text = strings.TrimRight(string(r[:40]), " ") + "…"
	}
	return text
}

func (e *editor) actOnMarker(m marker, confirmed bool) {
	action, risk, target := e.markerAction(m)
	if action == noAction {
		return
	}
	if risk != "" && !confirmed {
		e.notice = locale.Say(otherSpeechOverlapsUseCutAllVoicesToText)
		return
	}
	e.applyMarker(m, target)
}

func (e *editor) applyMarker(m marker, target edit) {
	playing := e.player.Playing()
	if !e.changePassage(target, m.applied) {
		return
	}
	if playing {
		start, _ := e.reviewRange(m)
		lo, hi := e.programme()
		if start >= lo && e.player.OutputTime(start) < e.player.SpeechEnd(hi) {
			e.player.Seek(start)
			e.toggle() // Normal playback, including any remaining music.
		}
	}
}

// History stores source-relative decisions, not the row order or clock
// that happened to be in use before a sync adjustment.
type decisions struct {
	cuts        []review.Cut
	corrections []review.Correction
	music       review.Music
	kept        []review.Cut
	ignored     []review.Ignored
	cues        []*int
	start, end  *int // Relative to the shared sync point, as cuts are.
}

func sameFrame(a, b *int) bool { return a == b || a != nil && b != nil && *a == *b }

func shifted(at *int, by int) *int {
	if at == nil {
		return nil
	}
	return new(*at + by)
}

func (e *editor) decisions() decisions {
	s := e.session
	return decisions{
		s.Cuts, s.Corrections, s.Music, s.Kept, s.Ignored,
		s.CueFrames, shifted(s.StartFrame, -s.OriginFrame), shifted(s.EndFrame, -s.OriginFrame),
	}
}

// Write first. A failed save must not change playback or consume an undo.
func (e *editor) saveDecisions(d decisions, pos int) bool {
	next := *e.session
	cuesChanged := !slices.EqualFunc(next.CueFrames, d.cues, sameFrame)
	if cuesChanged {
		aligned, err := next.WithCues(d.cues)
		if err != nil {
			e.notice = err.Error()
			return false
		}
		next = *aligned
	}
	next.Cuts, next.Corrections = d.cuts, d.corrections
	next.Music, next.Kept, next.Ignored = d.music, d.kept, d.ignored
	next.StartFrame, next.EndFrame = shifted(d.start, next.OriginFrame), shifted(d.end, next.OriginFrame)
	if cuesChanged {
		return e.realign(&next)
	}
	if err := next.CheckBounds(e.length); err != nil {
		e.notice = err.Error()
		return false
	}
	if err := next.Save(); err != nil {
		e.notice = err.Error()
		return false
	}
	old := e.session.Music
	cutsChanged := !slices.Equal(e.session.Cuts, d.cuts)
	correctionsChanged := !slices.Equal(e.session.Corrections, d.corrections)
	musicChanged := old.Channels != d.music.Channels ||
		old.Intro != d.music.Intro || old.Sting != d.music.Sting || old.Outro != d.music.Outro ||
		!slices.EqualFunc(old.Breaks, d.music.Breaks, func(a, b review.Break) bool {
			a.Title, b.Title = "", ""
			return a == b
		})
	boundsChanged := !sameFrame(e.session.StartFrame, next.StartFrame) || !sameFrame(e.session.EndFrame, next.EndFrame)
	ignoredChanged := !slices.Equal(e.session.Ignored, d.ignored)
	e.session, e.saveCountdown, e.typing = &next, 0, false
	if cutsChanged || musicChanged || boundsChanged {
		e.syncUnlocked = false
	}
	switch {
	case cutsChanged:
		e.applyPassages(pos)
	case musicChanged, boundsChanged:
		e.remixInPlace(pos)
	case correctionsChanged:
		p, selected := e.selectedPhrase()
		e.document = newDocument(e.session.Language(), e.turns, d.corrections...)
		if selected {
			e.from, e.to = e.spans[p.row][p.first].start, e.spans[p.row][p.last].end
			e.resetText = true
		} else {
			e.selectTime(pos, pos, e.selectedTrack)
		}
	case ignoredChanged:
		e.refreshMarkers()
	}
	return true
}

// A new clock moves every word on its microphone, so rebuild the editor from
// the decoded samples. Select the sync point that changed.
func (e *editor) realign(s *review.Session) bool {
	track := 0
	for i := range s.CueFrames {
		if !sameFrame(s.CueFrames[i], e.session.CueFrames[i]) {
			track = i
		}
	}
	pos := e.player.Position()
	e.player.Pause()
	next, err := projectReview(context.Background(), s.Episode, e)
	if err == nil {
		err = s.CheckBounds(next.length)
	}
	if err == nil {
		err = s.Save()
	}
	if err != nil {
		e.notice = err.Error()
		return false
	}
	next.generation = e.generation + 1
	next.attachSession(s)
	next.editUndo, next.editRedo, next.syncUnlocked = e.editUndo, e.editRedo, e.syncUnlocked
	if at := next.cueSample(track); at >= 0 {
		pos = at
	}
	pos = min(pos, next.length)
	next.selectTime(pos, pos, track)
	*e = next
	if s.Synced() {
		e.jumpToCue(track)
	}
	return true
}

// Every edit keeps its distance from the sync point. Moving that point would
// put them all on other words, so lock it after the first one.
func (e *editor) syncLocked() bool { return e.syncLockable() && !e.syncUnlocked }

func (e *editor) syncLockable() bool {
	s := e.session
	return s.Synced() && (len(s.Cuts) > 0 || len(s.Music.Breaks) > 0 || s.StartFrame != nil || s.EndFrame != nil)
}

func (e *editor) lockSync(lock bool) {
	e.syncUnlocked = !lock
	e.generation++
}

// Programme and clip changes affect playback, not the selected words or microphone.
func (e *editor) remixInPlace(pos int) {
	out := e.player.OutputPosition()
	inClip := e.player.MusicOnly(out)
	row, track, word := e.currentRow, e.selectedTrack, e.wordEnd
	from, to, attempt := e.from, e.to, e.secondAttempt
	previous := e.markers
	e.remix(pos)
	if inClip && e.player.MusicOnly(out) && e.player.SourceTime(out) == pos {
		// A source time alone cannot identify a position inside an advert.
		e.player.SeekOutput(out)
	}
	e.currentRow, e.selectedTrack, e.wordEnd = row, track, word
	e.from, e.to, e.resetText = from, to, true
	if e.reviewIndex >= 0 {
		e.reviewIndex = slices.Index(e.markers, previous[e.reviewIndex])
		if e.reviewIndex >= 0 {
			e.secondAttempt = attempt
		}
	}
}

func (e *editor) changePassage(a edit, restore bool) bool {
	s := e.session
	if !s.Synced() {
		e.notice = locale.Say(i18n.Message{
			ID:    "set-sync-on-each-microphone-before-editing-audio",
			Other: "Set sync on each microphone before editing audio",
		})
		return false
	}
	origin := s.OriginFrame
	c := review.Cut{StartFrame: a.Start - origin, EndFrame: a.End - origin, MuteTrack: a.Speaker + 1}
	same := func(v review.Cut) bool { return v == c }
	cuts, kept := slices.Clone(s.Cuts), slices.DeleteFunc(slices.Clone(s.Kept), same)
	if restore {
		cuts = slices.DeleteFunc(cuts, same)
		if c.MuteTrack == 0 {
			kept = append(kept, c)
		}
	} else {
		cuts = append(cuts, c)
	}
	prior := e.decisions()
	next := prior
	next.cuts, next.kept = cuts, kept
	if !e.saveDecisions(next, a.Start) {
		return false
	}
	e.editUndo = append(e.editUndo, prior)
	e.editRedo = nil
	if restore {
		// A second speaker may be the most recent turn at this sample.
		// Return to the original suggestion, including the chosen attempt.
		for _, m := range e.inlineMarkers(nil) {
			if m.applied || m.Start >= a.End || m.End <= a.Start {
				continue
			}
			if action, _, target := e.markerAction(m.marker); action != noAction && target == a || action == cutAction && e.cutsMarker(a, m.marker) {
				e.seekInline(m)
				break
			}
		}
	} else {
		for i, m := range e.markers {
			if m.applied && m.edit == a {
				e.seekMarker(i)
				break
			}
		}
	}
	// Focus the edit for Review and Restore without navigating to it.
	e.reveal = false
	return true
}

func (e *editor) canRestore(stack []decisions) bool {
	return len(stack) > 0 && (e.session.Synced() || slices.Equal(e.session.Cuts, stack[len(stack)-1].cuts))
}

func (e *editor) history(redo bool) {
	src, dst := &e.editUndo, &e.editRedo
	if redo {
		src, dst = dst, src
	}
	if !e.canRestore(*src) {
		return
	}
	prior := e.decisions()
	n := len(*src) - 1
	if e.saveInPlace((*src)[n]) {
		*dst = append(*dst, prior)
		*src = (*src)[:n]
	}
}

func (e *editor) saveInPlace(d decisions) bool {
	caret, row, track := e.from, e.currentRow, e.selectedTrack
	keepCaret := e.from == e.to && !slices.Equal(e.session.Cuts, d.cuts)
	if !e.saveDecisions(d, e.player.Position()) {
		return false
	}
	// A cut collapses source time and a mute hides words from caretAt.
	// The transcript itself has not changed, so keep its original anchor.
	if keepCaret {
		e.from, e.to = caret, caret
		e.currentRow, e.selectedTrack = row, track
	}
	e.reveal = false
	return true
}
