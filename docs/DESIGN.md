# Jive Studio design

Studio stores edit decisions without changing the recordings.
A project ties each word to its microphone, aligns the recordings and
describes what to play. Preview and export use the same decisions.

The [brief](BRIEF.md) defines the intended experience. The
[producer manual](../wiki/Home.md) describes the desktop. This document
records implementation contracts and the rationale for architectural
choices. Go is the chosen language, but the toolkit, recogniser and media
libraries are not permanent commitments.

## Application and verification tools

Keep Studio separate from the tools used to check it. Just, Nix and the
package scripts build only `cmd/jive-studio`. The editor grew from a
prototype, but now belongs to the application. A command under `cmd/`
should be one that we distribute and support.

| Responsibility | Source |
| --- | --- |
| Desktop, icons, fonts and editor tests | `internal/desktop` |
| Written rules of each language | `internal/language` |
| Fonts for letters that the other fonts lack | `internal/fonts` |
| Safe pause suggestions | Analysis in `internal/review`, actions in `internal/desktop` |
| Synthetic presenter pair | `tools/fixtures` |
| Reference recognition and offline preparation | `tools/transcribe` |
| Word timing and labelled samples | `tools/wordbench` |

The editor owns the session reader and transcript types. Keep shared
analysis in `internal/review`, and keep test support accessible without
importing demo, benchmark or fixture code into Studio. The independent
recognition command and Studio's private worker use the same recognition
library. Neither the reference command nor the generator belongs in desktop
packages.
Retain development tools only for current checks. Retire obsolete studies
and protocols to private Git history, which preserves source code but not
ignored recordings, weights or listening answers.

Use the [development build](../wiki/Development.md#build-and-check-a-change)
for routine work. Run benchmarks only on request, with explicit input
and output locations. A clean checkout must build without a private
episode, a model download or an old `renders/` tree.

## Editing a conversation

See [Edit the conversation](../wiki/Edit-the-Conversation.md) for the
controls.

### Workspace navigation

The [workspace implementation](../internal/desktop/workspaces.go) keeps
four persistent destinations and a Save action. It stops the outgoing
workspace's preview but does not stop export jobs. Segment navigation
shares Order's ordered markers, including Start but skipping adverts.
A jump pauses at the source anchor and reveals the corresponding passage.

Keep workspace selectors on the left, followed by the document icon and
Save, in fixed positions. Reserve the centre for playback and navigation
in Edit and Order, and view selection in Export. Keep actions beside the
items they change.

Put the marker and segment arrows in one rounded group with a row for each and
the same gap on both sides, so that they do not touch another button. Show an
icon and a count between the chevrons, because the words took the room of the
gap. The tooltips carry the words. (Built on 24 December 2026, not yet
reviewed.)

- Use blue for selection, green for the main action, success and corrected
  words, and yellow for review. Give blockers a stronger treatment and a direct
  repair. Label states and warnings rather than relying on colour alone.
- Take every colour that Studio chooses from one
  [palette](../internal/desktop/palette.go): Catppuccin Mocha in dark
  mode and Catppuccin Latte in light mode, selected by Guigui's colour
  mode. A published palette gives both modes the same roles without
  tuning each screen twice. Guigui keeps the colours of its own widgets.
  Presenters take Teal, Peach, Mauve, Rosewater, Lavender and Maroon in
  track order, so that a presenter's colour never marks a state. Latte's
  accents are too pale on a light background. Darken each one in its own
  hue until graphics reach 3:1 and small text reaches 4.5:1.
- Draw export progress and its spectra with one Mauve to Pink to Peach
  gradient for every pass, because the pass name already tells audio
  from video. It is the only other use of two presenter colours.
- Draw pink clips and blue speech against the same horizontal scale.
  Align labels, values and control edges, with more space between tasks
  than within a group.
- Embed Work Sans for the interface and Fira Code for publication text, so
  that every computer shows the same layout. Do not offer a font setting. A
  system font could break a layout, and one clear default is simpler.
  Profile fonts apply only to cover art, thumbnails and videos. See
  [Languages in the transcript](#languages-in-the-transcript) for the letters
  that these fonts lack.
- Give every bundled font the same ascent and descent when Studio loads it, in
  the [font setup](../internal/desktop/typography.go). Guigui centres a line on
  the largest values of all the fonts that it could use, so one symbol font
  moved the text in every button 2.5 pixels up.
- Let the producer enlarge the transcript and publication text, not the whole
  window. At 125%, a scaled toolbar no longer fits the smallest window. The
  transcript rows already have room for text 28% larger, because the review
  buttons set their height. Publication text has no spare room, so its lines
  grow with the text. One size applies to both. Keep it with the computer, not
  the project.
- Pair familiar actions with recognisable glyphs. Use words for editorial
  consequences and empty-state hints instead of permanent instructions.
  Keep keyboard focus visible and shortcut hints local.
- Explain the current workspace, or the route through Studio from the opening
  window, on one card. **Help** beside **Quit** opens it, as does
  <kbd>F1</kbd>. Give the purpose, up to four steps and up to eight shortcuts. It must fit the smallest window without scrolling. Cut words
  rather than letting it grow. Never open it automatically. Help also keeps a
  stray click on **Magic Edit** away from **Quit**. To make room, show **Save**
  as an icon in the default window as well as in narrower ones.
- Preserve labels, waveform space and reachable actions at narrow widths.
  Give the waveforms in Edit a fifth of the window height, because a fixed
  height stayed small in a large window. Give four or more presenters up to a
  third, and always allow for the Clips lane so that playback never moves the
  transcript.
- Treat a solo recording as already in sync, with its point at the start. Hide
  the Sync marker, handles and commands, because there is nothing to align.
  At wide widths, expand content without separating related controls.
  Keep selection, correction, suggestions and playback marks distinct.

Keep Quit at the far right in every workspace and on the opening screen. It is
a red power symbol, because a cross already means cancel. At narrow widths, Save
loses its label to make room. Ask before quitting only when episode details are
unsaved or an export is running. The export finishes after the window closes.

Workspace switches must preserve selection, scroll position, playhead,
keyboard focus and the episode draft. They must not trigger recognition or
export. Models are local settings, not part of a profile.

Use one episode draft for the form, generated text, previews, filenames,
repairs and export. A repair opens its specific field or transition.
A running export uses a snapshot independent of the next draft.

### Transcript and waveform interaction

The [desktop entry point](../cmd/jive-studio/main.go) runs the
[Guigui editor](../internal/desktop/). Prefer existing widgets and
compose them before drawing custom Ebitengine content. Isolate general
toolkit problems for upstream. Keep podcast behaviour in Studio.

Use one text document so a selection can cross speakers. Keep names,
timecodes and audio actions outside the editable text. Map the selection
back to source times, not positions in rendered audio. From a waveform,
keep the exact dragged interval even inside a word. Highlight simultaneous
words separately when their text is not adjacent. A gap can contain a
playhead or selection without containing a word.

**Rows:** end a row at a sentence, a marked pause or a reply from another
voice. Carry a sentence through a short hesitation, because a new name and
timecode in mid-sentence interrupt the reader. Limit a row to 50 words, or
35 at a comma, so that its marker actions stay near the words. Keep the line
height just above the button height, or wrapped lines look like new rows.

**Page navigation:** page by the height of the visible transcript,
not a count of turns or seconds. Count wrapped lines and closed folds as
displayed. Keep the caret near its previous screen position and seek to
the destination word as for a click. Leave wheel scrolling independent.

**Playback:** measure the spoken line in the wrapped document, including
folds. Reposition only when the line leaves the middle 40% to 60% band.
Manual scrolling suspends following until the line returns to that band
or playback restarts. Do not move an active selection or correction.

**Horizontal waveforms only:**
the editor uses a single layout without per-turn waveform strips. Keep
the transcript scrollable. At either edge of the horizontal waveform,
scroll the time window while the pointer
remains down. Hold the original source sample fixed as the other endpoint
moves. This preserves the long-gap selection previously available in the
vertical layout. Keep selection separate from dragging a sync handle. Check both
endpoints on release, not just the highlight.

A marker locates a passage to check. It does not identify the right edit.
Keep its range separate from the longer contextual preview. For a restart,
store both attempts so either can play without selecting the conversation
between them. For an overlap, show which other voices a shared cut would
remove. Do not infer overlap from coincident word times alone. Suggestions can
miss an event or misidentify its type, microphone or extent.

Put a marker's action first and **Play** last, as an icon at the right edge.
The icons form one column and leave more width for the transcript. The
tooltip names the marker. Without an action, the button keeps that name.
Give **Play** the colour of the words it reviews: red for a cut, yellow for a
mute or overlap and blue for other suggestions. The buttons show one edit at
a time, so do not blend colours. Orange belongs to a presenter.
Put the buttons in the first row whose words the edit covers, or on the
fold line while a closed fold hides them. When a row has several markers,
a click on a marked word while paused selects its marker. Playback moves
the caret, so it must not change the buttons.

After an edit, **Play** plays the edited mix from the start of the
marker's transcript turn to its end. Use the clicked row, not the most
recent speaker at the playhead. If the turn has gone or the marker sits
on a pause, include speech either side. During playback, a successful
marker action starts at the same point but keeps playing to the end of
the programme, including music. Do not start playback on a paused edit.

<kbd>Space</kbd> plays or pauses in Edit, Order and the Export preview, as in
other audio tools. The transcript accepts text over one word at a time, so a
space there never makes a valid correction. Text fields keep the key. For half
a second after a typed letter in the transcript, show the Correct text hint
instead, because the producer is probably typing a second word. Keep
Ctrl+Enter working, but show only Space.

### Text, cuts and mutes

A text cut uses the earliest start and latest end of the selected words,
including intervening silence. When it leaves a pause of 40 ms or more on each
side, extend it over the shorter pause, except for 20 ms beside the next word.
Then one natural pause stays instead of two. Stop at a timed word, 60 ms of voice
on any microphone or another cut. Silence between a word and the start or end of
the programme is not such a pause, so that cut stays exact. Do the same for the
cut of a marker and for Magic Edit. A waveform selection and a mute stay exact.
If an unselected audible word overlaps the selection, require confirmation that
the cut removes all voices. A waveform selection already includes every
microphone. A mute targets one microphone only when the selection identifies it.

Colour the toolbar's **Cut audio** red and **Mute** yellow while a selection
enables them, to match the edits that they make. **Cut all voices** stays red,
because yellow now means a mute. Its label and the red words show the risk.

Route editing keys to the correction field while it has focus. Find
matches in displayed wording, including earlier corrections, within each
transcript turn. A batch replacement takes one undo step. Cancel changes
nothing. Corrections are limited to a single turn (up to 50 words).

Keep corrections tied to original word references. For a phrase that
changes the word count, preserve the original range on one microphone.
Do not invent timings for replacement words. If a later cut splits the
range, flag it for review rather than printing the full phrase against
partial speech. Version 4 protects multi-word corrections from older readers.

Compare displayed UTF-8 byte ranges with the original words before
mapping them into the folded view. Tint only changed wording, leaving
matching words at either end of an insertion plain. Playback, risks
and selection take precedence. The tint is not part of the document.
Give the original wording in a tooltip on the tinted words. Cut and muted
words need none, because their own style shows the edit.
Put cut words on red with a strikethrough, because a line alone is hard to
find at a glance. Red without the line warns about words at risk. Join
neighbouring cut words into one bar.
Put muted words on yellow in italics, because grey italics alone looked like
plain text. Keep the normal text colour: grey on yellow is too faint to read.
Offer Restore on a right-click of a cut or muted word, because the word is
where a producer looks for it. Reverse one edit, never a whole row: a row is
a display unit that can mix deliberate and automatic edits.
Offer Cut and Mute there too. They change the selection under the pointer, or
the one word when nothing is selected there, so a stray filler needs no
selection. Name any other voice that Cut removes, as the toolbar does.
Use original lengths and sentence endings to group timed captions,
so a longer replacement does not shift the next cue. Keep a corrected
phrase together over its retained source range.

The shared-cut warning uses timed words, not proof that no other voice is
present. Comparing microphone levels cannot certify that a reply is absent.
Additional energy checks interrupted editing while still missing quiet
replies. Listen to the source and the join, since the result alone can
conceal lost speech. Assess missed replies separately from word-edge errors.

Save each cut separately as a half-open range of 44,100 Hz playback
frames relative to sync. Derive playback, waveforms, seeking and preview
from the same retained intervals. Keep the transcript on the source
clock and cross out the removed words.

A mute uses a similar range on one microphone but keeps the time.
Keep each decision separately, even when intervals touch or overlap.
Restoring a mute must not expose sound covered by another mute.
Undo and redo follow the sequence of changes. Restore targets one edit,
including one saved in a draft, without undoing later changes.
Selecting the resulting marker for Review and Restore must not centre
the row. Preserve the transcript position independently of the audio
clock because a cut maps both ends of the passage to the same instant.

The transcript shows what changed. The waveforms show what plays.
A faint muted waveform looks like quiet speech. Drawing a removed interval
would show a false gap or cover the sound now playing there.

## Running order and transcript folds

### Fold excluded passages

Offer a disclosure triangle for a run of two or more complete turns
before Start, after End or cut across all microphones. On every project
open, show all eligible passages collapsed from the first visible frame.
Replace each passage with one line such as
"Preamble · 1m 55s" or "Cut · 2m 34s". Measure the excluded interval on
the shared source clock. Do not add overlapping speakers' durations.
Keep partial turns, individual word edits and single-microphone mutes
visible. Never hide another speaker's retained words.

Folding changes the view, not the transcript, selections, edits or mix.
Keep original word references for corrections and selection across a fold.
Anchor the disclosure line on screen when expanding or collapsing.
Reveal the target when navigating into hidden material, including sync
in the preamble. Recheck eligibility after edits, changes to bounds,
Undo and Redo. Restored speech must become visible. Expanding a fold
alone must not change audio, consume an undo step or mark a project dirty.

The [transcript view](../internal/desktop/folds.go) replaces each closed
range with one space in the text widget. It maps selections and corrections
back to the original text. The project stores no fold state.
Apply the default once when opening a saved project or resuming a
prepared session. Do not apply it again on redraw, edit, Undo, Redo or
return to Edit. Keep newly made cuts available for immediate review.
An explicit jump to hidden speech still reveals it. Initial positioning
must not reopen the preamble.

### Mark the conversation

Opening or dismissing the turn timecode menu must not seek, change the
selection or edit the project.

| Command | Position | Divider |
| --- | --- | --- |
| Set Start | Before the first word of this turn | Segment 1 |
| Set End | After the last word of this turn | End |
| New segment | Before the incoming speech | Segment 2 onwards |
| Ad break | Before speech resumes | Ad break 1 onwards |

Use the existing [quiet allowances](#sync-points-and-programme-boundaries)
for Start and End. Reserve all four commands for timecodes. Keep sync
per microphone. Allow a producer to move or remove a marker without
cutting audio.

Use thin labelled dividers, not suggestions in the edit queue. Derive
both sets of numbers from the aligned programme order, not the order of
creation. Start is the first segment, not a second marker beside it.
Keep an assigned clip with its boundary when another marker moves,
appears or disappears. Never identify an assignment by its display number.

### Attach and hear clips

See [Order the programme](../wiki/Order-the-Programme.md) for the controls.
An unassigned segment or ad break adds no time or audio. Distinguish it from
a missing file or an invalid anchor for an assigned clip. Preserve the
assignment for repair rather than dropping it or moving it to another word.

Use the [same arrangement for playback and export](#music-and-delivery).
Keep the pre-ducked overlap for music. Play a supplied advert in full,
without speech over it or a default sting in its place. Do not copy
advert assignments when reusing another episode's music.

**Shared boundary:** allow one ad break and one new segment at the same
point. Finish any preceding music tail, play the full advert, then start
the sting. Bring in speech at the sting's voice entry. Do not reuse any
of the advert as quiet time for the sting. Reject duplicate markers of
the same kind there. Preview either clip to hear the whole transition.

The [running order](../internal/desktop/running_order.go) sorts indices
by source position, not the stored markers. Later segments inherit the
default sting unless they have their own clip or the producer chooses
**Detach clip**. **Use default** restores inheritance. An ad break never
inherits music. Show chapter starts in finished mix time and locate markers
in source time. Keep marker movement separate from clip replacement.

Distinguish the end of the outgoing programme from the incoming voice
anchor. For a new join, place the sting at the established end after edits
and any shared advert. Preserve tails, quiet replies and unidentified sound.
If the boundary is uncertain, show the retained interval for review rather
than deleting it. Reuse the same reversible arrangement for playback,
preview, chapters, captions and export. Opening a project never retimes an
existing mix.

[Set each clip's level](../internal/render/music.go) from the speech, not a
volume control. One gain puts the loudest three seconds 5 dB below the
average speech, both as plain RMS. Never turn a clip up. Leave adverts at
their supplied level. Average the whole recordings and ignore silence, so an
edit cannot move the music. For the Linux Matters clips this gives -5.9 to -7.0 dB
in episode 98. Episode 80 used -8 dB by hand, episodes 91 and 94 used -7.5 dB,
and episode 96 used -2.5 dB. The first setting, 6.5 dB below, matched episode 80
but sounded slightly too quiet. The producer accepted 5 dB by listening. Plain RMS came within 0.4 to 1.2 dB of LUFS
on nine voice recordings, so a loudness meter adds nothing here.

Resolve an unset entry to the clip's final boundary, not a guessed ducking
point. Keep automatic end distinct from a confirmed end at the same frame.
Preserve explicit alignments in native frames across overrides, reuse,
save and offline handover. No incoming cue applies to an outro.

`Clip.Cue = -1` resolves to the native frame count.
An explicit end stores that count. The MP3 measurement key uses the
resolved cue so confirmation alone cannot invalidate the measurement.
Order draws the music and retained speech against the same output range
that Preview plays, including the closing words before the outro.

New markers with music and first sting assignments set `Break.Join` and
`Break.Close`. The arrangement finds the last retained word end, including
partial mutes, and protects earlier markers and music tails. If the split
crosses speech or an unlabelled reply, move the marker. The advert and sting
move together. Changing the incoming cue changes the overlap, not the
outgoing end. The gap menu lists the treatments:

- **Closed gap** (`Close`) drops everything between the last word and the
  marker except a 150 ms tail. The tail lasts longer while the last word is
  still sounding. Report any other sound more than 30 dB
  above the quiet gate, by presenter and time, because the transcript can
  miss a reply.
- **Gap with sounds** (`Join` alone) removes only measured quiet and leaves
  150 ms beside each sound. Saved joins keep it, because opening a project
  must not retime a mix.
- **Shortened gap** appears only where an older project saved it.
- **Original gap** changes nothing.

A marker is better evidence of the end of a segment than a threshold.
In a finished episode, 24.4 s and 10.7 s separated the last word from the
marker. Clicks and breaths above -70 dBFS kept 9.35 s and 4.70 s of
that, and a -50 dBFS threshold would still have kept over a second. The producer's
own cuts left 0.12 s and 0.15 s. The usual pause for a change of speaker
was 0.63 s there, which is too long, because the clip takes the place of the
next speaker.

The [transition arrangement](../internal/render/transition.go) finds
continuous quiet across the retained voices. Missing measurements and sound
without timed words cannot establish quiet. Preview from outgoing speech
through the incoming voice, rather than only the two seconds before the clip.
The arrangement recalculates shortening from retained intervals, rather than
saving a second cut. Changes to cues or markers and reopening the project
must not subtract a gap twice. Unassigned markers do not shorten audio.

See [project versions](#projects-and-recordings) for compatibility rules.

### Check the complete edit

Change one interaction at a time. Compare the same task before and after
on the same prepared material and starting state. Match the playhead,
selection, sync and applied edits at 940 × 560, 1150 × 760 and 1640 × 940.
Record what the producer can find, predict and undo. A screenshot does not
prove an interaction behaves correctly. Engineering results and producer
acceptance are separate.

Open a disposable prepared project with a preamble containing sync,
a multi-turn cut and an excluded ending. Check that all three start
collapsed. Expand them, switch workspaces and return, then reopen the
project. Only reopening should collapse them again. Review and restore
the cut. Check that the transcript stays in place and the other
microphones stay aligned.
Place three segments out of order without audio, then attach the show
music. Add an advert between turns and test the shared boundary separately.
Cut earlier speech, move a marker, undo, redo, save and reopen. Verify
the assignments, voice entries, clip order and programme duration against
mono and stereo FLAC and WAV exports. Compare a speech-only export before
and after folding and placing unassigned markers. The samples must match.

## Sync points and programme boundaries

Cut, mute and programme markers require a cue for each
microphone. Opening or dismissing a menu must not change the project or seek.
Draw menu items at the transcript's text size and line height, because the
toolkit's menu text is smaller and its rows are hard to hit. Give actions in
Edit the icon of the matching button. Order's menus mostly list choices, so
keep that space for the tick beside the current one.

Sync acts on the microphone of the word under the pointer, not the caret
or first speaker in the selection. A track without timed words has no
word to click for its initial cue.
This remains an [open question](BRIEF.md#open-product-questions).
[Automatic count-in suggestions](../internal/review/sound.go) require one
leader count-in, in the [words of the project's language](#fillers-repeats-and-the-count-in),
and unambiguous evidence of a spoken "four" within one second of the
leader's cue on each track. Within 250 ms of the word start, find a single rise from 50 ms of quiet
below -60 dBFS into 200 ms of sustained sound at or above -60 dBFS with a
peak of at least -23 dBFS. Use the first pair of consecutive 10 ms blocks
within 12 dB of that peak to align the vowel rather than the variable
initial consonant. Leave the cue unset without this evidence. A manual
choice applies the same rule to the clicked word. The recogniser's word
starts were 40 to 100 ms early in episode 98, which left voices up to 60 ms
apart. Ignore a rise more than 50 ms before the word, because it belongs to
the previous one. Without a clear start, use the word time and say so. Never recalculate saved points on open.

Store each point as a position in the source audio, independent of the
word's spelling. Subtract that track's sync time from each source time to
place it on the shared clock. The count-in cues coincide at zero. Earlier audio has negative times and remains available for review.
Word corrections and later cuts must not move a sync point.

The desktop displays time from the earliest recording rather than showing negative
times. Add the latest source cue to the shared clock for display.
Remember that origin if a cue is cleared. When sync changes, move the
displayed programme boundaries by the change in origin. Correcting one
microphone must not move the programme on the other microphones.
Edits keep their distance from the shared cue, so moving a cue puts them on
other words. Lock sync after the first cut, mute, segment, Start or End.
Derive the lock from the edits rather than storing a setting. Show the
handles in grey and offer only **Unlock sync**. **Lock sync** or the next edit
locks it again. Text
corrections belong to words, so they do not lock it. Undo covers sync, Start
and End, in the order that the producer changed them.
Keep cues and programme boundaries in playback frames. Convert each word
time from milliseconds once, then add the exact padding for its microphone.
Use the decoded length, not a duration rounded to milliseconds. Earlier
sessions keep their original rounded delays and edit positions on load.

**Set Start** and **Set End** act on the whole conversation. From a timecode,
allow up to 100 ms before the first word or 200 ms after the last.
Stop at a timed word, a missing measurement or a 10 ms block at or above
[the limit for silence](#measure-loudness-against-the-recording) of any
microphone. Leave an unset boundary at the corresponding
edge of the recordings. Preserve exact saved points, including points in
silence. Right-click the Segment 1 or End divider label to clear that point.

Apply these bounds to the aligned presenter tracks for playback and
export. Keep the excluded audio and its sync points in the project.
An intro can start before the first retained word and an outro can
continue after the last one. Neither should be trimmed with the speech.

Check the result by listening to the count-in together, setting Start
after the chat and reopening the project. Verify that the count-in stays
out of the export and that moving Start back reveals the same alignment.

One point per track corrects different start times, not clock drift.

## Projects and recordings

[Preparation](../internal/review/cache.go) caches the transcript, the
measurements and the first edits on this computer. The first save copies
everything into one [project file](#one-project-file). From then on, Studio
reads and writes only that file. Opening it needs no recogniser, no network
and none of the original files.

**Decision (24 December 2026):** the first save removes the cached review and
keeps the raw transcripts, about 0.3 MB for three recordings. A cached review of
the same recordings takes 8 MB, mostly a copy of the podcast profile, and a WAV
import adds its audio. The project then holds the only copy of the edits, and a
new import of the same recordings does not bring back the edits from before the
first save. Never delete a cached review by age, because it can hold the only
copy of someone's edits.

The cache key has the paths, the content and the language, but not the model.
With the model in the key, unsaved edits would seem to disappear after a change
of model. New project shows what the cache holds and offers
[a new transcription](#opening-screen-and-new-project) instead. It replaces the
entry only when the new transcript is complete, so a cancelled or failed run
loses nothing. An import also removes waveform files that earlier versions left
in the cache, and the folders of imports that were killed more than a day ago.

Keep the raw transcripts as JSON. The transcription process hands over one file
for each recording, and reading three takes 2 ms.

Studio does not read projects from before the single file, or edits in an old
preparation cache. It does reuse the transcripts in an old cache. Opening a
project does not infer a recording date from the timestamps of its copies.
Keep the installed model separate from the record of how the original words
were produced.

Count edits in frames at 44,100 Hz. Clips keep frames at their own rate. Word
times round to an even frame, so that a cut at a word matches that word.

The first project save uses a hard link to avoid overwriting an existing
file. New profile bundles and Show Notes files use the same protection.
The separate [lossless export helper](../internal/render/export.go) also
uses hard links. Desktop media export stages files and commits them through
atomic rename or exchange operations instead. See
[destination checks](#export-episode) for ownership rules.

Cancelled or failed preparation does not publish a partial session.
Clearing a cue disables shared editing and export but retains existing edits.
Reopening and selective restoration must preserve the original samples and
boundaries. That check does not establish whether an edit sounds natural.

### Opening screen and New project

These screens have passed engineering checks at three window sizes in both
themes. Martin accepted them on 24 December 2026.

**[Opening screen](../internal/desktop/welcome.go).** It fills the window and
has no toolbar, because there is nothing to edit yet. It offers **New project**
and **Open project** as two large cards, then **Podcast profiles** and
**Transcription models**. It shows `main.version`, or "Development version" for
`dev`. The waveforms behind the text move only while the window has the
keyboard. Without it, Studio used 1% of one processor core in a virtual display.

**[New project](../internal/desktop/new_project.go).** Nothing starts before
**Create project**. A dropped recording once started a transcription at once,
with the last profile and no word about it. The rules are:

- Recordings from the command line, the file chooser or a drop come here. A
  `.jive` opens at once from the command line or a drop.
- The rows have the order and the colours that the project will have. The names
  come from [the filenames](../internal/review/names.go).
- Up to three goroutines read the recordings. The import uses their
  measurements again when the size and modification time are the same.
- The last profile is selected at first. **No profile** means none, and never the
  last one. A profile that the producer makes with **New…** becomes the choice.
- The language is always visible, with its flag and its name. The last language
  is selected at first. The list has every offered language, and not Arabic.
- With no installed model, the producer downloads the recommended one here. The
  progress, a failure and **Try again** stay on the same line.
- A disabled **Create project** always has the reason beside it.
- When this computer already holds work on the same recordings in the same
  language, the model line says so and offers **Transcribe again**. Unsaved
  edits stay the first choice, and a warning appears before a new transcript
  replaces them. A transcript without edits is the first choice only when the
  selected model made it. Neither needs an installed model.
- Unsaved edits open with their own profile, and a notice says so.

**Rules for every screen.** Martin approved the drawings of the opening screen,
New project, Transcription models, Podcast profiles and the preview on 24
December 2026. The drawings are in `testdata/design` on Martin's computer. Git
ignores that folder, because the drawings show episode artwork and transcript
text. Its `README.md` explains a tool that takes pictures of Studio without a
window. When you change a screen:

- Check 940 x 560, 1150 x 760 and 1640 x 940, in the dark and light themes. No
  text may overlap or lose its end.
- Make every control work with the keyboard and show its focus. A dropped file
  does what it does on the screen behind it.
- Never use movement as the only way to give information.
- Keep download, removal, import and save errors visible beside the action that
  failed, with a way to try again.
- Ship everything inside the one Studio binary. Do not call another program.

**Keyboard.** Guigui does not move focus with <kbd>Tab</kbd>, and its buttons do
not answer to <kbd>Enter</kbd>. A screen that fills the window therefore uses
the [controls and focus ring](../internal/desktop/screen.go) of Studio. The ring
appears with the first <kbd>Tab</kbd>. <kbd>Esc</kbd> goes back.

The [flags](../internal/desktop/flags/README.md) come from flag-icons under the
MIT licence. Never show a flag without the name of the language.

### One project file

**Decision:** make `.jive` a SQLite database that holds everything the
episode needs. Studio saves after every edit, so the container must change a
small part of a large file safely. SQLite does that. A ZIP must be rewritten
in full, and appending to one safely means writing our own crash recovery.
DuckDB has no pure Go driver, adds about 78 MB of C++ and is built for
analysis. A separate working file and sharing bundle would keep saves small,
but gives the producer two file types to understand.

These measurements come from episode 98, with three 36-minute recordings, on
the same computer:

| Measure | Separate files and JSON | One project file |
| --- | --- | --- |
| Open the project | 2.4 s | 1.1 s |
| Peak memory while opening | 1.6 GB | 2.4 GB |
| Save one edit, median | 33 ms | 1.8 ms |
| Save one edit, slowest | 41 ms | 3.5 ms |
| First save | not measured | 0.2 s |
| Project file | 7.4 MB, without audio | 104 MB, with everything |

Opening is faster because Studio decodes the recordings in parallel, which
also uses the extra memory. The format does not limit opening time.

**Contents:** the [project store](../internal/review/store.go) defines them.

**Contents:**

- Copy FLAC recordings byte for byte. Encode 16-bit and 24-bit WAV to FLAC
  without loss. FLAC cannot hold 32-bit float exactly, so convert it to
  24-bit and warn if a peak clips. Convert recordings during preparation, which
  runs in the background, so that the first save only copies.
- Store audio in blocks of about 1 MiB. SQLite limits one value to
  1,000,000,000 bytes by default, and a long recording can pass that.
- Store the assigned clips and one copy of the podcast profile. Store music
  that the profile already holds only once.
- Store the waveform levels once, as 16-bit hundredths of a decibel, not in
  the part that each edit rewrites.
- Record the format in SQLite's `application_id` and `user_version`, and
  reject files from a newer Studio.

**Behaviour:**

- The first save copies the audio in. Preparation and edits stay in the local
  cache until then, as now. Later edits go straight to the project.
- Read audio from the database through Statigo's custom input,
  `AVIOAllocContext`. FFmpeg never receives a path, so a file cannot make it
  open another one.
- Use a rollback journal, not a write-ahead log, so that no companion files
  remain between saves. Refuse to open a project that another Studio has open.
- Tell producers to edit a local copy, not one in a synced folder or on a
  network drive. Audacity uses SQLite projects and gives the same advice.
- If the open project is renamed, replaced or changed by something else, refuse
  to save rather than write to the wrong file.
- Decode recordings in parallel, but limit how many run at once. Each decoded
  36-minute track needs about 380 MB until it becomes 16-bit playback audio.

**Proof before the change:** all three checks passed on a copy of episode 98
on 23 December 2026. Each SQLite sync caused one flush on the test drive, so
the write timings are real.

| Check | Separate files and JSON | `ncruces/go-sqlite3` | `modernc.org/sqlite` |
| --- | --- | --- | --- |
| Decoded samples | reference | identical | identical |
| Save one edit, median | 33.4 ms | 1.6 ms | 1.8 ms |
| Save one edit, slowest | 41.2 ms | 4.6 ms | 4.3 ms |
| Studio killed during a save | not tested | 621 times, no damage | 636 times, no damage |
| Create the project | not measured | 138 ms | 126 ms |

**Driver:** use `ncruces/go-sqlite3`. Speed and file size match
`modernc.org/sqlite`. Its open file description locks survive when Studio
opens and closes the same file elsewhere in the process, and it adds fewer
modules. The kills stopped the process, not the power.

## Playback and lossless export

Render from the recordings, not the preview. The shared clock uses
half-open ranges of 44,100 Hz frames. The editor plays at the same rate, so
a producer hears the full bandwidth of a typical recording while judging a
join. The prototype used 22,050 Hz to match its synthetic speech, which
removed everything above 11 kHz. The higher rate doubles the memory for
decoded voices, to about 600 MB for three 36-minute recordings.

Use one plan for cuts, mutes and ramps in preview and export. Select the
highest rate across the recordings and assigned music. Resample whole tracks before cutting, and convert absolute
positions and source cues separately. Map an explicit end at the visible
recording boundary to the physical decoded end, including padding, rather
than a rounded duration. FLAC and WAV use the same 24-bit master.

Never change the level of the programme. Jive Vocals has already set each
voice to -16 LUFS. Voices can still pass full scale when several presenters
are loud together, so preview and export clip those samples, as Audacity
does. In episode 98 that is 4.4 ms of speech in 11 moments. The first
exporter turned down the whole programme to fit the highest peak, which
lowered that episode by 2.6 dB. A limiter would also hold those peaks, but
it adds processing for no known audible benefit.

[SoXR](../internal/media/resample.go) 0.1.3 is statically linked without
OpenMP. Use high-quality linear phase conversion on one thread. Equal-rate
conversion passes the samples through. Convert signed absolute frame
positions to the nearest sample, with halfway cases away from zero. Supply
one extra output period of input silence before draining the filter and
retain exactly the rounded output length. Linux trials found this converter
faster than libsamplerate and with less aliasing than the tested SWR path.
Compressed-format conversion uses the separate Encoder filter path.

At a jump between retained samples, apply the same 2.5 ms ramp (110 frames at
44,100 Hz, scaled to the render rate) on each microphone. It is the shortest
ramp that left no click in [the trial](#fade-each-side-of-a-cut-for-25-ms). An
earlier ramp of 22 frames left a click at 42 of 694 joins. Use only
retained audio. Do not move an edge, shorten the programme further or fade the start or end of the recording. A mute
ramps only the voice that stops or returns, so the other voices keep their
level. Without that ramp, 5 of the 15 mute edges in episode 98 started a
voice above -50 dBFS, which can click. If only a few frames remain between two
cuts, use the nearer ramp rather than multiplying both gains. Show the
resulting peaks, including partial blocks at the edges of a waveform bar.

### Music and delivery

Start and End bound speech. Anchor a break to incoming speech
and align the voice entry in the pre-ducked sting to it. An edit earlier in
the show must move both together.

The [shared arrangement](../internal/render/music.go)
maps the retained voices and music to output frames. The mix clock includes
the intro, inserted time at breaks and the full outro. The source clock
stops during inserted time. One extra waveform shows clips without
adding a microphone to sync, transcription or automatic editing.

Save breaks relative to sync and voice cues in the clip's original frames.
Keep the original word index for breaks set in the transcript. If a cut,
mute or sync change invalidates an assigned marker, keep it for repair
and stop export. The project holds each clip, so that it cannot go
missing. Reuse the previous project's roles, not a live link to its decisions.

Average stereo presenters for speech, but preserve both music channels
until the producer chooses a layout. New projects start in mono.
Preview the selected layout and render the master from the original
recordings. Compare the generated examples with the show's real music
before relying on the suggested voice entry.

### Podcast profiles

A show name is not a profile identity. Separate two kinds of state:

- Computer: the installed profiles. Each holds reusable settings and assets,
  not episode data, local paths or model weights.
- Project: its own copy of the profile, the editorial fields and the actual
  choices. New project proposes the profile last chosen on this computer, or
  none if it is deleted. Never reapply defaults on open. Raise
  `formatVersion` when introducing incompatible fields.

A profile can hold the usual spoken language of its show, which is empty in
every earlier profile. An empty language is not written, so an earlier profile
keeps its content hash and its date. The choice of a profile in New project
selects that language, and the producer can change it. A change to a profile
without a language selects the language of the last project again, but keeps a
language that the producer chose.

An earlier Studio refuses a profile with a language, because it accepts only the
fields that it knows. It cannot import that `.jive-profile`, and it reports an
invalid file. A project with such a profile has format version 9, so an earlier
Studio asks for an update. Every other project stays at version 8, and an
earlier Studio still opens it.

Studio has no built-in profile. The Linux Matters profile was once part of
the binary, behind a PIN, with its own rules for tags, filenames and
templates. Those rules were invisible to other shows, and only a release
could change the assets. An exported profile now holds all of it. Require an
episode number for any profile with a filename prefix, because every episode
would otherwise have the same filename.

Export a profile as a versioned bundle with its own assets and
voice cues. Validate names, references and content before import.
Reject paths outside the bundle and do not overwrite a profile on a
name clash.

The [profile store](../internal/profile/bundle.go) keeps one version of each
profile. Selecting or saving a profile does not change assigned music, and
import does not activate a profile for an episode. Profile defaults apply only
to new assignments. Episode overrides retain their own native-frame cue.

The [profile roles](../internal/profile/music.go), bundle validation,
project references and Order chooser use the same numbered bumper keys.
The display name is separate. Renaming a bumper or removing its neighbour
does not renumber it. Never alternate automatically.

Keep the publication date, time and zone separate from the recording
date. Offer editable local defaults. Keep the draft separate from the
confirmed instant. Preserve legacy fixed offsets rather than guessing a geographic zone.
On first import prefer embedded recording dates across the recordings.
Only when none exist, use file modification dates. Keep conflicting
dates for the producer to choose. For publication resolve the chosen
wall time against the zone rules on that date. Reject skipped times and
offer both offsets for repeated times. Save the date, time, zone and
offset together so handover does not reinterpret the instant.
Write the publication date, not the recording date, to audio tags to match
the release and Jive Encoder's Hugo mode. Omit the tag when it is unset.
MP3 freshness compares the tag as written, so moving the release to another
day requires another export.
Show the publication time in the chosen zone and UTC beside the video text.
Publication drafts are distinct from the saved project and exported
transcript. Populate the Markdown draft from episode fields and the template
once. Refresh computed fields without replacing edited prose or manual
changes to generated values. Preserve saved values and substitutions for
imported profiles. Saving the draft as a separate file must not overwrite an
existing file. See [Publication text](../wiki/Publication-Text.md).
Use named substitutions in the supplied video template. Keep the MP3
measurements with the export they describe. The [MP3 resolver](../internal/render/mp3.go)
prefers a verified current output, retains matching measurements saved
with a moved project, and can measure a producer-selected local MP3.
Measuring a file does not confer ownership. Flag missing, changed or stale
files and explain the measurement source. Adding video IDs or editing
notes does not change encoded audio. Copying either video field excludes
warnings and does not publish anything.

### Simpler profiles

A project once referred to installed revisions, so the list filled with
revision codes, earlier versions and **Episode only** entries that no producer
could tell apart. Each project now has its own copy, so those revisions have no
purpose.

- Keep one installed version of each profile.
- Show the version as the date and time of the last change, such as "Updated
  23 Dec 2026, 18:35". Set it on each save that changes something. A date
  alone fails when a producer saves twice in a day. Store it in UTC and
  show local time.
- Keep the content hash to tell whether two copies are identical. Never show it.
- Read branding and profile clips from the project's copy, never from the
  installed profile.
- Deleting a profile removes its files. It cannot affect a project.

Martin accepted these details on 24 December 2026:

- Offer **Update profile** in Show when the installed version is newer. It
  replaces branding, templates and profile clips in one save, so an episode
  never mixes versions. New clips can move transitions, so ask the producer to
  check Order. Keep a voice entry that the producer moved if the clip's audio is
  the same. Keep a clip that the new version no longer has.
- **Undo** after an update keeps the new clips. Restoring the old ones would mix
  versions again.
- **Use profile** does the same as an update when the episode already uses
  another version of that profile.
- Offer **Add to my profiles** when the project's profile is not installed.
- Ask before importing a `.jive-profile` that is not newer than the installed
  version, and show both dates.

### Podcast profiles screen

The [list](../internal/desktop/profile_panel.go) and the
[editor](../internal/desktop/profile_editor.go) fill the window. They have
passed engineering checks at three window sizes in both themes. Martin accepted
them on 24 December 2026. The [simpler profiles](#simpler-profiles) rules still
apply.

**List.** One profile is large, with its cover, the date of its last change and
its clips as small waveforms. The others are tiles below it, and arrows show the
rest. In an episode, the list also offers **No profile** and **Use profile**. A
question about deleting or replacing takes the place of the buttons, so there is
no second dialogue.

**Editor.** In Details, the spoken language is beside the comment. **Same as the
last project** means that the profile has none. The tip for Hosts was cut off at
940 x 560, so that field has a full row. **Cancel** and **Save profile** stay at the bottom right on every
page. Nothing changes on the computer before **Save profile**. A save without a
change writes the same settings and assets, with a new date.

- [Clips](../internal/desktop/profile_clips.go): every clip has its own
  waveform. Studio decodes each clip once for that, and then keeps only the
  playing one in memory. Drag the blue handle, or select the time and type
  seconds. The field shows six decimals, which name each frame exactly, and the
  profile stores the frame. The outro has no handle. Four clips fit in the
  smallest window. More clips scroll, because a smaller card cannot hold a
  waveform and three buttons.
- [Artwork](../internal/desktop/profile_artwork.go): select a picture to choose
  a PNG, or drop one on it. Select a colour to see sliders and a real frame of
  the video in place of the video background. Lettering shows a sample in the
  font of the profile. When a size does not fit beside its name, all three sizes
  move to the next line. The approved drawing overlapped them at 940 x 560.

### Export episode

See [Preview and export](../wiki/Preview-and-Export.md) for the controls.
Distinguish blockers from warnings.
An unavailable asset, invalid anchor or unresolved sync error blocks
export. An automatic voice entry does not. Recheck readiness after repair
without resetting selected files; distinguish temporary busy states.

New projects default to mono. Preserve saved explicit layout and format choices, as well as legacy automatic layout
until the producer selects a layout. Explain obsolete standalone PNG,
plain text and timestamp choices on reopen. A legacy PNG selection does not
select MP4.

The file sidebar holds formats, filenames and states separately
from the selected preview or publication editor. Destination accepts an
editable path, a folder picker or a folder drop.
Cover & tags lists the resolved metadata and programme chapter times,
including format-specific omissions. With MP4 selected it also shows the
thumbnail, so all the artwork is in one view.
Use the [preview player](../internal/desktop/export_player.go) to play
the full current audio mix when MP4 is off. With MP4 selected, decode a
verified current video export, or [play the joins](#preview-every-join) of the
current edit. Use the audio clock to advance frames and chapter
navigation. Stop the previous source when switching modes. Seek the
video and audio streams to the same frame boundary.
Keep this playback separate from running export jobs.

**Files:** distinguish the last attempt from current files on disk.
Refresh the destination on open, restart and after each file operation.
Keep failures visible even when there is no verified output to browse.
A matching filename alone does not authorise deletion.

**Replacement and deletion:** check all target paths before mixing,
including the automatic thumbnail. List collisions once. Offer Replace,
Skip existing or Cancel. Confirm deletion separately. Identify every
affected file and recheck it before acting. Protect source recordings,
projects and unrelated files. Never follow a link to
replace or delete its target. Stage each replacement before committing
it. Keep the previous file on failure and preserve the no-overwrite
behaviour for new or changed targets.

The [destination checks](../internal/render/files.go) record a local receipt
for each successful output, including filesystem identity, size and times.
Only verified regular files qualify for replacement or deletion.
An existing file without a matching receipt is a protected collision,
including exports from older versions of Studio. A moved or externally
modified output is not automatically trusted. The browser lists only verified
outputs for the current destination and episode filename.

**Automatic encoder selection:** follow Visualiser's platform order.
Test an H.264 encode through Statigo with the actual conversion
and upload steps. On Linux, try NVENC, QSV, VA-API and Vulkan in that order.
On Apple silicon, try VideoToolbox. Prefer a working hardware path over `libx264`.
If initialisation fails, try the next candidate and report the encoder
in use, including after fallback. Do not retry unrelated output errors
as hardware failures.

Report measurements from the running job, not the preview or the
computer's device list. Distinguish frames drawn from frames encoded.
Show activity until totals are known. Sample the current image without
blocking the encoder. Keep the latest measurements with the job so
reopening the panel restores the live display. On completion, show file
results and warnings instead of Visualiser's timing breakdown.

**Metadata delivery:** embed named chapters in FLAC, MP3, M4A, Opus and
MP4. Use Xiph chapter tags in FLAC and Opus. For FLAC, verify the copied
audio packets and chapter titles and times before replacing the staged
file. If the opening has no name, use Nero chapters alone in MP4 and M4A.
The QuickTime chapter track moves the first named marker to zero.
Warn if the file cannot store the names and times without loss.
See [Formats and chapters](../wiki/Formats-and-Chapters.md) for the
producer-facing format rules, including separate WebVTT and feed chapters
and opt-in embedded captions. Upload services and players may omit metadata.

The [episode renderer](../internal/render/episode.go) uses one lossless
master and one arrangement for the selected outputs. Compressed audio and
video encode from a private WAV, not from another compressed output.
Write all the files at the same time. Each audio encoder keeps about one
core busy and the video leaves cores idle, even with four cores and no
hardware encoder. Making the video wait took longer in every trial. There
are only four audio encoders, so do not count cores. Commit finished files one
at a time, because they share one record of verified exports.
Preserve stereo in the soundtrack, even if the spectrum uses mono.
Suggest the episode number from the start that every recording filename
shares, but not from a date. A confirmed show, number, title, date and file
selection travel with the project. The destination is local to the
exporting computer. Leave a project without a profile unbranded.

Map retained speech through each microphone's alignment, cuts, mutes
and inserted clips. Apply corrections without moving source boundaries.
Do not print excluded speech because its fold was open. Flag uncertain
word ranges and missing advert captions instead of manufacturing text.

Keep a chapter name with its segment when the order changes. When named,
the opening segment starts at zero. For later chapters use the bumper start after
any shared advert, or the retained boundary without a bumper. Captions
follow the voice, not the bumper. Recalculate both on export.

### Preview every join

This screen has passed engineering checks at three window sizes in both themes.
Martin accepted it on 24 December 2026.

Without a current MP4, the [preview](../internal/desktop/export_reel.go) plays
every join of the current edit: the intro, the start of each later segment and
the outro. The producer needs to check these places before a long export. A
card for each join shows its name, chapter title and waveforms, pink for the
clip and blue for the voice. Select a card to play from there. When more joins
exist than fit, the cards scroll sideways.

- [Each join](../internal/render/joins.go) lasts about 8 seconds. It starts 2.5
  seconds before the clip or the voice, and continues for at least 2 seconds
  after the voice enters. It is longer when the voice enters late.
- An advert belongs to the segment after it and has no card of its own.
- A join without a clip still has a card. An episode without an intro or outro
  clip has **Start** and **End** instead.
- A long chapter title is shortened on its card.

Studio mixes, decodes and analyses the whole master, then keeps only the
[pictures and audio of the joins](../internal/video/video.go). The colours, text
and spectrum are therefore the same as in the exported video. A 10 ms fade on
each side of a change between two joins prevents a click. Preparing four joins
of a 33-minute episode took 2.9 to 3.1 seconds, against 3.0 and 3.2 seconds for
one place of 8 seconds.

### Statigo media integration

Studio uses the `github.com/linuxmatters/ffmpeg-statigo` Go bindings
for all FFmpeg work. The shell, tests, Nix package and native builds use
the same default 8.1.3.0 profile as Visualiser, without the `embedded`
tag. The smaller profile covered lossless audio but not Studio's x264 fallback.
Check the actual linked library version, not just the Go module version.
Studio has its own adaptations of the Jive Encoder and Jive Visualiser media
paths, because their Go packages are internal to their modules. Whether to
import shared packages instead is open. For adapted code, reuse the necessary
source and tests with attribution and licence notices, retaining Studio's
mixer, artwork, text code and native SoXR. Do not require adjacent checkouts
or run their commands.

Do not invoke, build, download or bundle `ffmpeg`, `ffprobe`, `lame` or other
command-line media tools, including in tests, probes, conversion, verification,
fallback paths or helper processes. A linked encoder such as `libmp3lame` is
not a separate executable. Statigo's command-line downloads are not its Go
bindings. A missing binding or codec is a gap to demonstrate and resolve,
not a reason to introduce another executable. This choice does not replace
the isolated recogniser, model downloader or native file chooser.

- **Inspection.** Restrict recording inputs to local FLAC and WAV files.
  Inspect the finished MP3 separately, after the muxer closes. Check the
  stream, duration and file identity. A selected MP3 supplies measurements,
  not ownership. Keep the saved values for offline handover.
- **Audio.** Encoder's packet loop reads Studio's private 24-bit WAV.
  Its filter graph supplies the codec's rate, format and channel layout.
  Write the profile cover as a packet. Drain the decoder, graph and
  encoder, including a partial last frame, before closing the container. Consume
  borrowed native samples before the next decode call or copy them.
- **Timing.** Derive chapters and captions from the finished arrangement.
  Copy FLAC packets without decoding them again. Write ordered Xiph tags,
  native chapters or late Nero chapters as the format requires. For MP4,
  split overlapping reviewed cues into intervals with all active voices.
  Statigo muxes `tx3g` but has no `mov_text` encoder, so write timed,
  length-prefixed UTF-8 samples directly rather than painting text on the
  video. Revalidate the native `AVChapter` allocation layout and pointer
  table in [timeline.go](../internal/media/timeline.go) on binding updates.
- **Video.** Convert Studio's drawings with FFmpeg's scaler on several
  threads, then encode them with Visualiser's H.264 settings. On one thread
  the conversion takes longer than the encoding. Visualiser's own converter
  is faster still, but takes colour from one pixel in four. Copy each channel of the master into its own AAC
  plane. Only the spectrum uses mono. Count samples and pictures separately,
  rescale packet times to each stream and drain both codecs. If hardware
  encoding fails, start the next candidate from the beginning. A write
  or close error fails the file instead.
- **Playback.** Give each decoder a separately verified open file, not
  the destination path. Limit the demuxer to the MOV family and the
  `fd` protocol. On a seek, cancel the old workers and decode from an
  earlier point. Reset the decoder on seek, distinct from draining it at
  end of input. Discard preroll and AAC padding. Use the audio position
  at 44,100 Hz to choose a picture from three reusable buffers. Keep the
  current mix and the preview of the joins independent of any earlier export.

At every stage, use the existing private staging area and the destination
checks above. Never let a codec open or remove the producer's target.
Keep cancellation responsive, stop workers before freeing native objects,
and propagate flush and close failures. Prove that a cancelled or failed
job preserves an existing export and creates no success receipt. Keep
the desktop usable during export. Measure progress from processed samples
and encoded packets rather than parsing a process log.

Use generated signals and a disposable copy of a prepared episode.
Compare with existing reference files read-only. Check decoded content
and timing, not identical compressed bytes. Keep Linux results, Apple
silicon results and producer acceptance separate. Successful builds and
worker checks do not establish desktop parity or independent handover.

## Desktop runtime

Studio installs one executable and starts a second instance for recognition.
For 0.1.0, allow only Ebitengine's Linux `glxinfo` probe as an external
utility at runtime. Do not bundle it. This limit excludes build tools, development
experiments or native calls to the operating system. System libraries,
desktop services, drivers and the app's own recognition process are not
utilities that the producer has to install.

### Desktop integration

- **File selection.** The [local adaptation](../third_party/dialog)
  of `github.com/hajimehoshi/dialog` runs GTK 3 on one locked thread and
  schedules an AppKit sheet on the main queue. New project can choose several
  recordings at once. The importer applies one result at a time in `Tick`. Cancel
  leaves the selection intact. An accepted empty path or failed GTK
  initialisation is an error. Save As still refuses to replace a file.
- **Preferences.** Select conventional Control shortcuts on Linux and
  Command on macOS. Follow the system's light or dark preference while
  Studio is open, without a switch of its own. On Linux
  [read it](../internal/appearance/appearance.go) from the desktop portal
  over D-Bus in pure Go, because Studio should not call other programs.
  Stay dark when there is no portal or preference. On macOS Ebitengine
  asks AppKit in the same process. Check the first use
  of text fields and lists, not just startup. There is no need to read
  the desktop's Emacs key theme or replace one settings command with another.
- **Graphics.** Keep Ebitengine unmodified. Debian and Nix supply the
  `glxinfo` graphics probe. The Nix build puts its provider first on the
  desktop search path. A future upstream GLFW query can remove this probe.

### Recognition without a second installed programme

[Command](../internal/transcription/runtime.go) uses `os.Executable` and
`exec.CommandContext`, never a project path or an environment override.
Studio dispatches `--studio-worker` before parsing desktop options. It
accepts only `check`, `gpu` and `prepare`. The child inherits the thread
limits and device settings from `Cmd.Env`. It needs no display. Guigui's
clipboard emulation prevents background polling of the system clipboard.
Research commands stay in [tools/transcribe](../tools/transcribe).

The editor passes the absolute Studio root in `JIVE_STUDIO_ROOT`.
On macOS, [GLFW changes directory before main](https://github.com/hajimehoshi/ebiten/blob/ab7a373dc140/internal/glfw/init_darwin.go).
The worker must not look for weights inside the app bundle.
It checks CPU features before calling the native recogniser.
It reads verified weights and writes one transcript per track into a
temporary session. [Preparation](../internal/review/cache.go) drains
progress and waits for the child before retrying. Exit 3 requests model
selection. A completed session becomes visible only after validation.
An in-process call cannot interrupt native inference or contain a crash.

**Offline operation is not enforced isolation.** Studio does not impose a
Linux kernel restriction on creating sockets. Recognition must not send
recordings or fetch missing weights.
Observe network attempts during imports, then repeat with network access
denied externally. Keep the model downloader separate. Verify that
handover works without weights or a connection.

For Nix on Linux x86-64, query the Vulkan loader from the worker rather
than parsing diagnostic output. Respect driver overrides and the existing
single Radeon device rule. Keep driver and thread settings out of the
editor. A device name does not prove GPU computation. Check the compute
counter and retain CPU retry, except on cancellation or missing weights.
Visualiser's encoder probe tests video support, not recognition.
With static backends, changing the library search path cannot select the
CPU implementation. Disable Vulkan registration for the CPU worker and
check loader dependencies separately.

### Packaging and compatibility

[Native builds](../packaging/crispasr.sh) and [Nix](../nix/crispasr.nix)
use the same pinned CrispASR 0.8.61, GGML and C2PA sources. Use CMake's
static dependencies rather than a list of model archives maintained by
hand. Linux omits OpenBLAS and OpenMP. The static CPU and Vulkan builds
produced the same words and edges as their respective earlier builds in
Linux comparisons, with comparable CPU performance. Nix on x86-64 Linux
adds Vulkan with a runtime lookup. Apple silicon packages target macOS 15
and use embedded Metal shaders, system Accelerate and ad-hoc signing.
Virtual Metal timing does not establish acceleration on physical hardware.

Native Mac packaging and relocated worker checks have passed, including
Launch Services invocation. Native ARM Linux checks establish startup and
the CPU guard, not desktop or recognition parity. Martin confirmed on
24 December 2026 that Studio was tested extensively on a Mac. No complete trace
of the processes that Studio starts there exists.

Every build applies [crispasr-loops.patch](../packaging/crispasr-loops.patch).
On near silence, the decoder can repeat one word until its output is full.
CrispASR then retried the whole part with a slower search, which can repeat
as well. One 30-second part took 14 seconds on a GPU and 33 on a CPU. The
patch stops at the first sign of a loop and decodes the part in shorter
pieces. It keeps the slower search for a piece that still loops. On six
recordings, 460 parts gave the same words and times, and the slow part took
about one second. Only one of them looped, so the change can still alter the
words in another recording. Offer the patch to CrispASR after more episodes
confirm it. Remove it when a pinned release contains the fix.

Do not embed shared libraries for extraction at startup. The loader needs
them before Go starts, and extraction reintroduces a launcher and writable
library paths. Keep model weights downloadable. Retain application assets,
desktop entries, icons, signatures and notices alongside the executable.

Install Studio directly at the former launcher paths. Keep the relative
Debian symlink and the Mac bundle name. Nix supplies the GTK schemas,
graphics probe and driver paths before the desktop starts. Respect
explicit video driver paths and `TAILOR_NIXOS_DRIVERS=0`. Check relocation
through paths with spaces. Follow the [release checks](../wiki/Releases.md).

## Local transcription and timing

The Go engine uses CrispASR with Cohere Transcribe 2 2B and Cohere Transcribe
2 Nano in the desktop catalogue. Recommend 2B initially and Nano as the
smaller, faster alternative. Curate models for editing a conversation,
not general dictation. The timing ranking reversed on replication, so
neither is a proven accuracy winner. The choices do not establish a permanent
default, runtime or hardware backend. Other research models need not appear
in Studio: the retained word benchmark runs inference with the desktop
models only. Keep three concerns separate:

- The catalogue records each model's source, revision, licence, size and
  advertised languages.
- The runtime returns words and timings. On fresh imports, `just run`
  reports the selected device and timings in the terminal. Only a non-zero
  compute counter confirms recognition GPU work, independent of the editor's
  rendering backend.
- The [recognition benchmark](RECOGNITION-BENCHMARK.md) measures word
  error and both word edges against independent reference labels. Compare
  candidates on the same speech, including quiet replies, overlaps,
  hesitations, restarts and technical names. Record download size, speed
  and memory on named hardware. Distinguish tested languages from publisher
  claims. Dictation scores alone do not establish suitability for editing.

The opening screen, file chooser, dropped projects and command line
share one project reader. The pinned Guigui uses one application root.
Use its `basicwidget.Popup` for modal parts as in the
[correction popup](../internal/desktop/point_menu.go). Do not launch
another process or introduce a window toolkit. Restore focus and editing
position on close. See [Getting started](../wiki/Getting-Started.md) for
model selection and import.

**Setup:** model selection is not a condition of opening a project. The
Nix package links CrispASR into Studio. On x86-64
the CPU path requires AVX2, FMA and F16C, not AVX-512. Linux ARM64 requires
ASIMD dot product and scalar and vector half-precision floating point.
Use Radeon Vulkan acceleration when available and otherwise fall back to CPU. Verify download
size and checksum before making weights selectable. Remove only
Studio-managed weights, never a transcript or project. Installed and
development builds use the same `jive-studio` directory under the user's
configuration directory. Research commands use the same
[model directory](../wiki/Getting-Started.md#choose-a-transcription-model).
For isolated checks, set `JIVE_STUDIO_ROOT` to an absolute temporary
directory. This redirects models and preparation caches, not show profiles.

Apply a new selection to fresh preparations. Record the model revision,
language and runtime used. Do not silently prepare an existing session
again: until the first save, the cache holds corrections and edits against
the original words. Retain cached analysis and unplaced words. Linux import
checks cover CPU and acceleration.

State the language of an import once, for the whole project. The models can also
detect it, but short clips do better with a stated language, and a wrong guess
would waste the whole import. Start from the language used last on this
computer, and from English before the first choice. The project keeps the
language of its transcript in `Preparation.Language`. An older project without
one is English.

Studio finds an earlier preparation by a hash of the recordings and the
language. Without the language, the same recordings in another language would
open the old transcript. English adds nothing to the hash, so work from before
other languages still opens.

The models time Chinese and Japanese by piece and the other languages by word. A
name in Latin letters or a number inside a Chinese or Japanese sentence also
arrives in pieces, such as `sat`, `ell` and `ite`. Studio joins those pieces
with the spaces of the full text, so that one name stays one word for a cut or a
correction. The [language rules](../internal/language/language.go) decide
where a word ends.

On 24 December 2026, Transcribe 2 2B read six short
[FLEURS](https://huggingface.co/datasets/google/fleurs) recordings (CC BY 4.0) in
each of the 14 languages, on a Radeon 8060S. Every transcript was in the right
language and script, and every word had a time. The word error rate was 0.9% to
5.8% in ten languages. It was 14% in Arabic, where most of the differences are
vowel marks, and 21% in Korean, where most are spaces and numerals. The character error rate was 0.6% in Chinese
and 4.1% in Japanese. These samples are too small to rank languages. They do not
show that Studio suits a complete episode in a language.

Show progress for every recording during an import. Measure the levels first,
so that each waveform is on the card before recognition starts. The recogniser
already works in parts of up to 30 seconds. After each part, the worker writes
one JSON line with the track, the share that is ready and the new words. Fill
the waveform to that point only. For other stages, name the stage and move a
highlight instead of inventing a percentage. Estimate the time left from the
speed so far, and limit the effect of one slow part: a quiet part can need 30
times longer than the others. Show one phrase at a time, because a GPU produces
words faster than a person can read. Do not show the growing transcript: turns
need every track. **Cancel** stops the worker and leaves no partial session.
Martin accepted this card on 24 December 2026.

Transcribe each microphone locally. Identify the presenter by track.
Store each word's source times separately from corrections. Keep overlapping
contributions distinct. Unknown timing is not zero. Do not manufacture a
word end from the next start. A pair of valid times can still span silence.

The recogniser can also stretch a word over silence. In two episodes, three
of 11,857 words held 2.7 to 5.8 seconds of silence, and a cut would have
removed other people's speech. On a fresh import, a word that contains 500 ms
of silence shrinks to its loudest sound. A word with no sound keeps its time,
because several nearby sounds can match. There were two of those. Saved
projects do not change.

A homophone with the correct timing can select the intended sound. A missed
word cannot. Keep unlabelled sound accessible from the waveform. Agreement
between recognisers or aligners cannot certify the occurrence or both word
edges. Changing context recovered some phrases but lost replies elsewhere.
Retries, combining models and refining edges did not consistently improve
both-edge accuracy. Duplicate filtering also removed genuine overlapping
speech. Keep the original full-track pass rather than applying these
changes automatically.

[Speaker markers](../internal/review/speaker.go) require short, valid word
ranges supported by measured sound on that microphone. Unsupported words
break a repetition. Mark every transcribed `um`, `uh`, `er` and `erm`,
however short, and "you know" when punctuation follows it. Mark one to three words repeated within a second, except
brief acknowledgements and emphasis such as "very, very". Mark a longer
repeated phrase only with a gap before the restart. Preserve the ranges of
both restart attempts. Cut a marked word only when the producer asks, one
marker at a time or with [Magic Edit](#magic-edit).
[Shared markers](../internal/review/conversation.go) require measured sound
on both microphones and multiple distinct words on each for an overlap.
Unlabelled sound interrupts a quiet gap but cannot establish overlapping
speech. Pause markers locate unusually long measured gaps between audible
words.

In a 46-minute labelled sound study, broader detection rules found 68 of
120 events instead of 8, but increased unmatched prompts from 1 to 42.
The dialogues reused across speakers were not independent samples of each
speaker. Event detection does not establish editorial relevance. Keep
sound markers separate from editable words and do not automatically mute
unexplained sound.

The filler and repetition rules follow a producer's edit of a
33-minute episode. The earlier rules required 400 ms of sound for a filler
and a comma for a repeated word. They marked 42 places, and the producer cut
41. The current rules mark 101, and the producer cut 85. Of the 59 new
places, the producer had cut 44 without a marker. "You know" adds 22 places,
of which the producer cut 15. No other two-word filler came close: "sort of"
was cut 4 times in 11. The same edit gave no
reason to change the other rules. The producer cut none of the 12 shorter
restarts and 15 of the 17 marked pauses. This is one episode and one
producer, so repeat the comparison before changing the rules again.

On 24 December 2026 Martin said that the edit of LMP-98 is complete only in its
first segment. That programme is 33.8 minutes long, so it is probably the
episode above. Treat these counts as provisional, and do not choose a rule from
them. [Cleaner cuts and missed speech](#cleaner-cuts-and-missed-speech) uses
test cuts that do not depend on a producer's edit.

### Transcription models screen

This screen has passed engineering checks at three window sizes in both themes.
Martin accepted it on 24 December 2026.

The [screen](../internal/desktop/models.go) answers three questions: which model
to choose, what it costs, and whether it knows the language. It is a popup that
fills the window, so the project behind it keeps its place.

- Accuracy is 100 ticks with the wrong words in red, so that the scale is
  honest. A bar would need an invented one. Speed and download size are bars
  against the larger of the two.
- The figures are the publisher's: an average English word error rate of 4.39%
  and 5.22%, and speeds of 8,700 and 20,000 times real time on a GPU. Sources:
  the [announcement](https://cohere.com/blog/transcribe-2) and the
  [2B](https://huggingface.co/CohereLabs/cohere-transcribe-2.0) and
  [Nano](https://huggingface.co/CohereLabs/cohere-transcribe-2.0-nano) model
  cards. They describe the original weights, not the conversions or our own
  measurements. The footer names both sources.
- The interface does not mention our own trial. Its results stay in this
  section.
- A download shows the amount and the time left. It continues when the producer
  leaves the screen, and New project shows it too. **Cancel** stops it.
- A failure, a failed check and the question before removal take the place of the
  download size, beside the button that they concern.
- The screen lists the 13 languages that Studio offers, not the 14 of the models,
  because a producer cannot choose Arabic. It marks the language of new projects.
- With an open project, it names the model and the language of the transcript.

### Languages in the transcript

These rules have passed engineering checks with short FLEURS recordings in all
13 languages. Martin accepted the screens on 24 December 2026. No speaker of the
other 12 languages has reviewed the rules.

**One place for the rules.** The [language package](../internal/language/language.go)
holds the marks that end a sentence or a clause, the space between two words
and the width of a character. Speaker markers, transcript rows, corrections,
captions, the Markdown transcript, the import card and video titles all use it.
Add a rule there, not in one of them.

- Chinese and Japanese have no space between words. Two names in Latin letters
  still need one, as in "Linux Matters".
- The recogniser times Chinese and Japanese by character, so a transcript row
  there holds twice as many "words".
- A Chinese, Japanese or Korean character counts as two columns in a caption,
  because it is that wide on the screen.
- A Greek question ends with a semicolon.
- A thumbnail title has two lines. Without spaces, break near the middle, but
  not inside a katakana word or before a closing mark.
- A correction keeps the times of its original words in every language, because
  it names words by position and not by their text.

**Fonts.** Guigui's own Inter font supplies the Greek letters that Work Sans
lacks, and Work Sans supplies the Vietnamese letters that Fira Code lacks. Noto
Sans CJK supplies Chinese, Japanese and Korean everywhere. It makes the binary
about 20 MB larger, which Martin accepted, because Studio must show a
transcript that it can make without a font from the desktop.

- Choose the Chinese, Japanese or Korean form of a character from the language
  of the project. Guigui looks for fonts again only when the locale changes, so
  the languages of the interface and the project become the locales of the
  window. [Interface languages](#interface-languages) describes two forms at once.
- Unpack the font only for a project or a desktop in one of these languages. It
  takes 0.2 seconds, so do it before the window needs the font. In other
  projects, a Chinese, Japanese or Korean name in the interface shows boxes.
- Do not import Guigui's `cjkfont` package. It unpacks the font at every start
  and adds it to every window, which moves the text in the buttons.
- In a video or thumbnail, the font of the profile comes first. Noto Sans and
  Noto Sans CJK draw only the [letters that it lacks](../internal/video/letters.go).
  A title that needs neither is drawn exactly as before.

**Arabic is not offered.** On 24 December 2026, a test showed rows of real
Arabic recognition in the transcript, with Noto Sans Arabic. Recognition works,
but the row is wrong:

- The words read from right to left only while one font draws the whole line. A
  Latin name splits the sentence, and its second half then stands to the right
  of its first half.
- A full stop stands at the wrong end of the sentence.
- Letters such as ن and ي take their end-of-word form inside a word.

Arabic needs a right-to-left paragraph direction in Guigui's text widget, for
the order, wrapping, alignment, caret and selection. Ebitengine has that
setting, but Guigui does not pass it on. It also needs the cause of the wrong
letter forms, which is not known, and a video renderer that shapes text. Ask
Martin before Studio offers it.

### Interface languages

This is a plan from 24 December 2026. The order of work below says which steps
are built. The brief says
[which languages and why](BRIEF.md#interface-language).

**Tools.** Use three packages, all of them pure Go, so Studio stays one binary:

| Need | Use | Reason |
| --- | --- | --- |
| Texts and plurals | [go-i18n](https://github.com/nicksnyder/go-i18n) 2.7.0, MIT | The most used Go library for this, in development since 2012. The Fyne desktop toolkit uses it, and Hugo uses a fork |
| Dates and numbers | [go-playground/locales](https://github.com/go-playground/locales) 0.14.2, MIT | It wrote correct dates for all 13 languages in the trial. Go itself writes only English month names |
| Language of the desktop | Guigui | It already reads the setting on Linux, macOS and Windows |

A trial on 24 December 2026 with Go 1.27.4 showed that go-i18n fits:

- It chose the three Polish forms of "cut" correctly for 1, 2, 5 and 22.
- Its `goi18n` tool collected messages from variables, lists, maps, struct fields
  and function calls. It missed messages that used an alias of the type, so
  write `i18n.Message` in full.
- `goi18n merge` listed only the texts that a language lacks or that changed in
  English. For a complete language, it wrote no file. A lint check can use that.
- A missing translation returned the English text.
- A lookup took 0.1 microseconds, or 0.6 with a plural, so `Build` can look up
  every text on each rebuild.

Store the translations as JSON files in the repository and embed them. Weblate
can edit that format with the notes for translators, so a hosted service stays
possible without a new format. Do not choose a service until speakers ask for one.

Alternatives:

- [gotext](https://github.com/leonelquinteros/gotext) 1.8.0 reads gettext `.po`
  files, which more translation programs can edit. It is the second choice. The
  released `xgotext` tool failed on Go 1.27.4 until its `x/tools` dependency was
  replaced, and it missed texts that pass through a helper function. The English
  text is the key, so a corrected English word loses its translations unless
  another program merges them.
- [spreak](https://github.com/vorlif/spreak) 1.0.0 had the shortest calls and
  the best collection tool. One person wrote it, and the last change was in
  September 2025.
- `golang.org/x/text/message` comes from the Go team, but it cannot write dates,
  and its translations are generated Go code. Its plural rules
  [date from 2017](https://github.com/golang/go/issues/80753).
- [golocales](https://github.com/bep/golocales) has newer date rules, but its own
  README does not promise a long life.
- A table of our own would need the plural rules and the check for missing texts.

**Text is not program logic.** Studio decides with fixed values, such as
`review.SyncMarker` or `media.Rendering`, and never with a label on the screen.
Each sentence is one whole text with places for the values, because the word
order differs between languages. Two kinds of text stay separate and may stand
next to each other: independent facts, joined with " · ", and a tip with its
shortcut. The values that a project stores, such as the kind of an ignored
marker, are English words that nobody sees. Do not translate or rename them.

- Give each message a fixed name, its English text and, where the meaning is
  unclear, a note for the translator. "Cut" is a noun in one place and a verb in
  another.
- Do not save a translated text where the program reads it again. A project must
  open the same way in every interface language.
- A name that Studio suggests and the producer can change, such as a clip name,
  is the producer's text after that. Do not translate it again.
- System and FFmpeg error messages stay in English at first. So do the errors
  that report a fault in Studio or a damaged file, because the producer cannot
  act on them. Translate an error that tells the producer what to do.
- A warning about a file is text for the producer. It must not enter the file.

`internal/locale` holds this rule set in one place. `locale.Say` returns a text,
and `locale.Error` returns an error that looks up its text when it is shown. The
English texts are in the code, beside the place that shows them. The file
`active.en.json` is only the source for translators. `goi18n` writes it, and
Studio does not read it. A value named `Count` selects the plural form.
Times such as `00:03.1`, the names of formats and the units MB and kHz are the
same in every language.

`just lint` runs `goi18n` on the code. It fails when the English file is old, and
it names each text that a language lacks or that changed in English. One test
compares the places for values, because `goi18n` does not. The plural rules in
go-i18n 2.7.0 give Vietnamese a separate form for 0 and 1. The language has none,
so both forms hold the same text.

**Dates.** Use the full and medium forms from the library. Do not build
"December 2026" from its month name. In Polish that name is the form for a date
with a day, so make the calendar heading a translated message. The library has
no short names for the days of the week in Brazilian Portuguese, so the calendar
uses the abbreviated names there. File names keep the ISO form.

**Choice.** `internal/desktop/interface.go` has the choice. The file
`interface-language` beside the other settings of this computer holds the code
of the language. No file means "Same as the desktop". Studio then takes the first
language in the desktop's list that it has, or English when it has none of them.
The control is on the opening screen and in the title line of Help, which every
workspace has, so it needs no permanent place in the toolbar. A change looks up
every text again in the next `Build`. Nothing that the producer typed is a
looked-up text, so unsaved edits stay.

**Fonts.** Work Sans has the German, French, Polish and Vietnamese letters, and
Inter supplies Greek, as in the transcript. Chinese, Japanese and Korean need
more care, because a Japanese interface with a Chinese project needs both forms:

- The language of the interface is the first locale of the window, so its forms
  are the default. A sentence of the interface can hold a name from the project,
  and one sentence must not mix two forms.
- Text of the project alone uses the forms of the project: the transcript,
  presenter names, titles, tags, summaries and notes. `inProjectForms` gives
  these texts their own font.
- Guigui shapes every text in the first locale. The `locl` feature of Noto Sans
  CJK then replaces the Chinese forms with the Japanese ones, even in the Chinese
  font. Project text therefore turns that feature off. A check of 直 at
  940 × 560 found this.

**Space.** Many translations are longer than the English texts. A button or
label is as wide as its text needs, and never narrower than in English, so the
English screens keep their layout. The toolbar at 940 × 560 has no room to grow.
There it gives up, in this order, the word Save, the icons of Mute and Cut, and
the words of Mute and Cut. The icons then stay with their colours and tips. Check
each language at the three sizes in the brief. Some places have a fixed width,
such as the export tabs and the status of the model. A translation there must be
short, and it can use another word than the rest of the interface.

**Keyboard.** Ebitengine names a key by its position on a United States
keyboard. Studio therefore quit with Ctrl+A on a French keyboard, and Ctrl+Z was
Redo on a German one. `letterKey` now finds the key that types the
letter, with `ebiten.KeyName`. A layout without Latin letters, such as Greek,
keeps the position. The keys for the text size are not letters and also keep it.

Guigui has the same fault for the shortcuts inside a text field: Cut, Copy,
Paste, Select all, Undo and Redo. That code is not ours, and nobody has reported
it to the Guigui project yet. In the transcript, Studio handles Undo and Redo
itself, so there they follow the letters.

**macOS.** The system file dialogs can depend on the languages that `Info.plist`
declares. Nobody has checked this.

**Order of work:**

1. Make the shortcuts follow the letters on the keyboard. Built on 24 December
   2026.
2. Separate program logic from text, and turn joined pieces into whole sentences.
   Built on 24 December 2026.
3. Move the texts into go-i18n messages, with dates, plurals and the lint check.
   Built on 24 December 2026.
4. Add the choice of language with German, which tests the space, and Japanese,
   which tests the fonts and text input. Built on 24 December 2026.
5. Add the other 10 languages as machine translations, marked as drafts. Studio
   can be released from here. Built on 24 December 2026.
6. Correct the texts and the word lists when people report mistakes. A review by
   speakers was planned, and Martin cancelled it on 24 December 2026.

The usual language of a show in the [podcast profile](#podcast-profiles) is
independent of this order. Built on 24 December 2026.

### Fillers, repeats and the count-in

Magic Edit cuts what these rules mark, so a missed filler is better than a
damaged sentence. Each language has its own short lists in the
[language package](../internal/language/speech.go). There is no settings screen
for them.

- *Fillers* begin with sounds that are never words. A sound that also has a
  meaning counts only with a comma on each side. A sentence of its own is a
  reply.
- *Words that people repeat on purpose* never start a repetition. They are
  replies, emphasis and ordinary grammar: "nous nous levons" in French and
  "Leute, die die Musik lieben" in German are correct.
- *Repeated words*: Chinese and Japanese have no repetition marker, because
  the recogniser times them by character and one word fills the three places of
  the rule. Korean needs two words and Vietnamese three, because many
  Vietnamese words have two parts. A restart needs six words in every language.
- *The count-in* is the numbers one to four, as words or digits. English takes
  only words, so that an earlier episode keeps its result. When Studio finds no
  count-in, the producer chooses a sync word.
- Pauses and overlaps do not depend on the language.

A sound left out on purpose: "mm" and "hum" also agree, Chinese "嗯" and
Vietnamese "ừ" mean yes, and Chinese "那个", Korean "그" and Japanese "あの" are
the word "that".

No speaker has checked a list yet. When one does, write the date in the table.
The English list follows a producer's edit, which is probably incomplete, as described in
[Local transcription and timing](#local-transcription-and-timing).

| Language | Fillers | Only between commas | Source of the fillers | Checked |
| --- | --- | --- | --- | --- |
| Chinese | | 呃 | [Zhao and Jurafsky, 2005][zh], Wiktionary | No |
| Dutch | eh, ehm, uh, uhm, euh | | Wiktionary | No |
| English | um, uh, er, erm | | Edit of one episode, probably incomplete | In part |
| French | euh | | [Wiktionnaire][fr] | No |
| German | äh, ähm, öh, öhm | | [German Wiktionary][de] | No |
| Greek | εε, εεμ | | [Michalis][el], a study of spoken grammar | No |
| Italian | ehm | | Wiktionary | No |
| Japanese | えーと, えーっと | ええと, ええっと | Wiktionary | No |
| Korean | | 음 | Wiktionary | No |
| Polish | yyy | | [GeWiss transcription rules][pl] | No |
| Portuguese | aa, aam, amm, uum | | [Moniz and others, 2007][pt], [HESITA][pt2] | No |
| Spanish | | eh | [Rodríguez and Torres, 2003][es] | No |
| Vietnamese | ờm | | Wiktionary | No |

The numbers, the words that people repeat and the words of emphasis come from the translations of "one"
to "four", "yes", "no", "OK" and "very" in the English Wiktionary. The words
that grammar repeats come from the [repeated word rules][lt] of LanguageTool
for German, Italian, Portuguese, Spanish and Dutch, and from Wiktionary for
Greek "σιγά-σιγά".

The [second pass](#recognise-short-replies-in-a-second-pass) has its own list of
replies for each language. No speaker has checked these lists either, and only
the English list has a test with recordings.

| Language | Source of the replies |
| --- | --- |
| English | The replies found in LMP-97 and LMP-98, and Wiktionary |
| German | [Pilán and others, 2023][r1], [Knudsen and others, 2020][r2] |
| French | [Pilán and others, 2023][r1], [Prévot and others, 2013][r3] |
| Italian | [Pilán and others, 2023][r1], [Sbranna and others, 2022][r4] |
| Dutch | [Knudsen and others, 2020][r2], Wiktionary |
| Spanish | [Liesenfeld and Dingemanse, 2022][r5], [Amador Moreno and others, 2013][r6], Wiktionary |
| Korean, Polish | [Liesenfeld and Dingemanse, 2022][r5], Wiktionary |
| Chinese, Greek, Japanese, Portuguese, Vietnamese | Wiktionary |

[r1]: https://arxiv.org/abs/2309.15656
[r2]: https://pmc.ncbi.nlm.nih.gov/articles/PMC7677452/
[r3]: https://aclanthology.org/W13-4011.pdf
[r4]: https://www.isca-archive.org/speechprosody_2022/sbranna22_speechprosody.pdf
[r5]: https://www.isca-archive.org/interspeech_2022/liesenfeld22_interspeech.pdf
[r6]: https://dspace.mic.ul.ie/mic7/server/api/core/bitstreams/77922beb-9d2f-4367-a969-317400fe4d2e/content
[zh]: https://nlp.stanford.edu/pubs/zhao2005pauses.pdf
[fr]: https://fr.wiktionary.org/wiki/euh
[de]: https://de.wiktionary.org/wiki/%C3%A4hm
[el]: https://www.eshop.ins-auth.gr/images/companies/1/archive/MEG_PLIRI/MEG_35_374_387.pdf
[pl]: https://czasopisma.uwr.edu.pl/slin/article/view/4680
[pt]: https://doi.org/10.21437/Interspeech.2007-695
[pt2]: https://aclanthology.org/L14-1473.pdf
[es]: https://gtts.ehu.eus/gtts/NT/fulltext/RodriguezEtal03a.pdf
[lt]: https://github.com/languagetool-org/languagetool

## Shortening pauses

The manual **Shorten** action applies a reversible cut to a Pause marker.
[Pause analysis](../internal/review/pause.go) requires sync on all
microphones and limits timed word intervals to programme bounds.
Take their union before measuring gaps so overlapping speech is protected.
Use separate samples for pauses within each speaker's speech and handovers.

- Collect gaps from 200 ms through 3 seconds only when both neighbouring
  word edges are audible (at most 15 dB below speech within 400 ms) and every
  microphone stays below its limit for silence in the gap, excluding 50 ms at
  each edge. The limits follow
  [the level of each microphone](#measure-loudness-against-the-recording).
- Offer a cut for every Pause marker within programme bounds. Retain 400 ms
  or the median of at least eight comparable pauses, whichever is larger,
  distributed across both edges.
- Refuse the cut if a timed word on any microphone overlaps it.
- Warn, but still offer the cut, when any microphone comes within 50 dB of
  its speech level inside it or for 150 ms on either side, or has no measurement there. The sound
  can be a breath or a quiet word missing from the transcript.

An earlier version refused faint sound and required a longer pause than the
marker did. In the edit above it offered 4 of the 17 marked pauses,
although the producer cut 15. It also retained the third quartile, which
removed only 50 ms from one pause. The median retains 400 to 760 ms there.

The [editor](../internal/desktop/pause.go) exposes Shorten only on an
unapplied Pause marker. Reject overlaps with existing cuts, nearby music
(150 ms on either side in output time), and music errors. Apply the exact shared frame range
as a separate ordinary edit, so Restore undoes that decision independently.
The checks do not prove the absence of untranscribed speech.

Finding quiet audio does not establish which pauses should be shorter or
how natural a result sounds. Studio accepts prepared recordings without a
separate noise-removal stage. Linux Matters uses Jive Vocals for preparation.
Per-microphone checks protect against
cancellation but can reject genuine quiet passages. Never shorten
pauses until the producer asks. A historical release-to-source comparison could not
distinguish manual edits from automatic mix truncation or infer speech
cuts and mutes reliably. The automatic first-cut trials missed edits,
and contextual timing did not establish naturalness.

## Magic Edit

Agreed: one button in Edit applies the filler, repeat and pause suggestions
together, so the producer can proof and polish in one pass and restore the
edits that harm the cadence. The [editor](../internal/desktop/autoedit.go)
runs it only on request, never when a project opens.

- Place the button after **Cut audio**, away from the small marker arrows,
  where a stray click could apply every suggestion.
- Leave overlaps and restarts alone, because each needs a choice.
- Skip a cut that would remove another presenter's words, touch an existing
  edit or fall outside the programme.
- Save each result as an ordinary cut with its own Restore. One Undo reverses
  the whole batch.
- Save every restored cut in the project as `Kept`. Magic Edit skips a
  marker that contains the middle of one, so a second press never reverses a
  Restore. It also skips a marker when a kept cut holds its words and no others
  of that presenter, because the middle of a longer cut can be in the pause
  that went with the words. The exact range can change: a small sync adjustment
  moves the marker, and the programme bounds change the length of a shortened
  pause.
  Undo is not a Restore, so it adds nothing to `Kept`.
- Suggest a repetition only while both occurrences remain. The marker is on
  the first, so cutting it after a manual cut of the second loses the words.
- Skip corrected words. Suggestions come from the words as recognised, so the
  correction can show that they are not a filler or a repetition. Keep the
  marker, because the producer can still choose to cut them.
- Let the producer ignore a suggestion, for deliberate repetition or a cut that
  would break the cadence. Save it in the project as `Ignored`, by kind,
  microphone and range. It leaves the transcript, the marker arrows and Magic
  Edit. Keep this separate from `Kept`: after a Restore the suggestion returns,
  because the producer may want to cut the other attempt.
- Offer Ignore in the right-click menu of the words, the pause line and the
  marker's buttons, not as a third button in every row. The same words or pause
  line offer to show it again.

On the episode above, starting without its edits, Magic Edit applies
141 cuts. The producer had also cut 116 of those places. The other 25 are the
places to listen for. It removes 55 seconds, against 257 seconds in the
producer's edit, so it replaces the repetitive work and not the editorial work. The
edit is probably incomplete, so treat these counts as provisional.

## Cleaner cuts and missed speech

Agreed and built on 24 December 2026. WW-1161 tracks the work, and WW-1163 to
WW-1167 hold one part each, in the order below. Martin accepted the work on the
same day. No listening result is recorded for these cuts.

### What the measurements show

The measurements used LMP-97 and LMP-98: three presenters, English and Cohere 2B
on a Radeon 8060S. The test cuts were every filler and immediate repeat in the
transcript, and random words, on speech without any edits. Nobody listened to
the results.

| Question | Result |
| --- | --- |
| Does a cut damage the words beside it? | The recogniser still read both neighbours in 94% of 77 cuts with a pause of 100 ms or more on each side, and in 56% of 216 cuts inside a running phrase. Broken grammar causes part of that difference. |
| Does a join click? | With the 0.5 ms fade, 42 of 694 joins had a burst above the nearby sound. With 2.5 ms or 5 ms, none had. |
| What does a cut of a filler or repeat leave? | The pauses on both sides, with a median total of 320 ms and 375 ms. That is longer than 90% of the presenter's own gaps in 46% and 59% of the cuts. About two thirds hold faint sound. |
| Does the full pass miss replies? | Yes. Sound without a word gave 79 replies in LMP-98 and 74 in LMP-97 when recognised alone. In 55 of those 74 places the raw recording also gave a reply. |
| Can a cut remove a reply without a warning? | Yes. In LMP-98, 10 of 132 cuts held at least 60 ms of another presenter's voice with no word. |
| Do quiet recordings work? | Not well. The raw LMP-97 transcripts hold 101 fillers, but Studio marks 47. The processed recordings give 119 markers, including "you know". |
| Do the 30-second parts split words? | Rarely: one of 454 parts. |

A burst is energy above 5 kHz in the 3 ms around the join that is higher than the
95th percentile of the sound within 30 ms. To test the neighbours, recognise the
passage before and after the cut. Count only passages in which the recogniser
reads the original words correctly before the cut.

### The same measurements after the change

These numbers come from commit `225ac64`, with new imports of the same
recordings. Nobody has listened to the results.

| Measurement | Before | After |
| --- | --- | --- |
| Joins with a burst, of 532 | 38 | 0 |
| Fillers marked, LMP-97 processed, at 0, -6, -12 and -18 dB | 119, 117, 74 and 0 | 119 at each level |
| Fillers marked, raw LMP-97 and LMP-98 | 47 and 35 | 117 and 80 |
| Replies added, LMP-97 and LMP-98 | 0 and 0 | 77 and 76 |
| Time for the second pass beside the full pass | - | 8 s beside 64 s, and 13 s beside 61 s |
| The same without a graphics processor, on 18 minutes of audio | - | 5 s beside 60 s |
| Both neighbours read after the cut of a filler or repeat, processed | 262 of 297 | 264 of 297 |
| Both neighbours read after the cut of a filler or repeat, raw | 273 of 309 | 275 of 309 |
| Magic Edit cuts that leave two pauses, LMP-97 and LMP-98 | 101 and 64 | 28 and 13 |
| Sound markers for each hour, LMP-97 and LMP-98 | 0 and 0 | 37 and 39 |

The times of the second pass come from commit `ef29d4d`. The transcription code
did not change after it. The words of the full pass are identical before and
after in all four sets. A copy of the saved LMP-98 project keeps its words and
its 166 cuts. Without cuts, mutes or clips it exports the same FLAC and WAV
files, byte for byte.

### Fade each side of a cut for 2.5 ms

Delivered in WW-1163, not yet heard by Martin. The 22-frame ramp at 44,100 Hz is
now 110 frames. It is the shortest fade in the trial that left no burst. On 532
other test joins of LMP-97 and LMP-98, the gain that Studio applies left a burst
at 38 before the change and at none after it. A longer fade softens more of the speech beside the
cut: an earlier study of 1,920 cuts chose the shortest fade that met its limit
for the same reason. That study measured the size of the step at the join, not
the burst that it makes.

The saved edit does not change, but the exported audio of an existing project
does. The rules about edges, mutes and the start and end of a recording stay.

Rejected: moving each cut to the quietest point within 30 ms. The neighbours
stayed intact in 62% of cuts inside a phrase instead of 56%, which is too small a
gain on this sample. The earlier study also rejected it, because it increased the
step at 402 of 1,920 joins.

### Measure loudness against the recording

Delivered in WW-1164. The [brief](BRIEF.md#what-a-good-edit-sounds-like) asks for
this. The earlier fixed limits suited recordings at about -16 LUFS only.
[`loudness`](../internal/review/sound.go) now measures each microphone:

- Speech is the median 10 ms block inside its timed words. Ignore words longer
  than 1.5 s, because the recogniser can stretch one over silence. When the words
  are not 15 dB louder than the sound between them, nobody speaks there and the
  recogniser was wrong. Speech then counts as -20 dBFS, as in a prepared recording.
- Silence is below a limit of 30 dB under speech. When the usual sound between
  the words is less than 15 dB below that limit, the limit rises to 15 dB above
  that sound, but never to less than 15 dB under speech. A raw recording needs
  this because of its room noise.

| Purpose | Before | Now |
| --- | --- | --- |
| A word is loud enough for a filler, repeat or restart | -30 dBFS | speech - 10 dB |
| A word counts for an overlap or beside a pause | -35 dBFS | speech - 15 dB |
| Silence in a pause, beside Start and End, and in a stretched word | -50 dBFS | the limit for silence |
| Warning about faint sound in a pause | -70 dBFS | speech - 50 dB |

LMP-97 at 0, -6, -12 and -18 dB now gives the same markers at each level, and so
do LMP-98 and the raw recordings of both. Before, -18 dB left one marker in
LMP-97. Only the end of the sync marker still follows its fixed limit.

| Markers at the original level | Fillers | Repeats and restarts | Overlaps | Pauses |
| --- | --- | --- | --- | --- |
| LMP-97 processed, before | 119 | 75 | 6 | 25 |
| LMP-97 processed, now | 119 | 75 | 6 | 23 |
| LMP-98 processed, before | 79 | 62 | 5 | 22 |
| LMP-98 processed, now | 79 | 64 | 5 | 16 |
| LMP-97 raw, before | 47 | 34 | 2 | 20 |
| LMP-97 raw, now | 117 | 77 | 7 | 17 |
| LMP-98 raw, before | 35 | 26 | 2 | 16 |
| LMP-98 raw, now | 80 | 70 | 6 | 20 |

Fillers include "you know". All 101 of "um", "uh", "er" and "erm" in raw LMP-97
have a marker, against 46 before. The raw recordings used the sync points of the
processed ones.

These markers changed on the processed recordings:

- LMP-97 lost two pauses, of 1.0 s and 1.6 s. Sound between the old and the new
  limit now divides them.
- LMP-98 gained two repeats. The speech of that presenter is 1.3 dB quieter than
  the level that the old limits suited, so two words were just too quiet.
- LMP-98 lost seven pauses of 1.06 to 1.10 s. Studio compares each pause with the
  others in the episode, and that limit moved from 1.05 to 1.12 s. The episode
  gained one pause, because a faint sound no longer divides it.
- Other pauses and one overlap start or end 10 to 70 ms earlier or later.

The limit for silence in raw recordings comes from a sweep on these two episodes,
with the processed pauses as the reference. It finds 22 of 39, against 15 with
-50 dBFS, and marks 37 pauses instead of 36. Check it on another show.

Studio finds suggestions again when it opens a project, so a saved project can
show different suggestions. Its edits and words do not change. The limits that
place the sync point stay fixed, because a change there can move a whole
recording. Follow-up, not planned: automatic sync needs a peak of -23 dBFS and
quiet below -60 dBFS before it. A complete import of LMP-97 at -18 dB found 120
fillers and 75 repeats, but no sync point. Studio shows overlaps and pauses only
after the producer sets it.

### Recognise short replies in a second pass

Delivered in WW-1165, not yet heard by Martin. After the full pass of a
recording, [`unheard`](../internal/transcription/replies.go) finds sound that has
no word on that microphone, and the recogniser reads each stretch alone. Studio
adds the result only when every word is on the
[list of replies](#fillers-repeats-and-the-count-in) for the language, such as
"yeah" and "mm-hmm". It never changes, moves or removes a word of the full pass.

This differs from the rejected retries, which replaced or averaged the times of
existing words. The list is necessary. Of 21 other texts in LMP-97, the raw
recording gave the same text only twice, and in the first trial the recogniser
wrote "Thank you" for five of 75 faint sounds. Its confidence value was 1.0 for
every reply, so it cannot separate good results from bad ones.

- Sound: 5 ms blocks above a level 22 dB below the loud speech of that
  microphone (the 97th percentile of blocks above -100 dBFS).
- A stretch: at least 100 ms of sound, joined across gaps of up to 120 ms, and
  at least 60 ms from a word. Between two words with an untimed word between
  them, there is no stretch, because that word can be the sound.
- The clip: 100 ms more on each side, but never into a neighbouring word, with
  400 ms of silence before and after it.
- The time of the reply is the time of the sound. Several words share it equally.

A reply looks and behaves like any other word: the producer can cut, mute or
correct it, Studio warns before a cut removes it, and exports contain it. The
saved word has the mark `Added`. The search for fillers and repeats ignores
these words, so a reply is never marked and never divides a repeat.

| Recording | Replies added | Words of the full pass | Full pass | Second pass |
| --- | --- | --- | --- | --- |
| LMP-97 processed | 77 | 6,149, all the same | 64 s | 8 s |
| LMP-98 processed | 76 | 5,708, all the same | 61 s | 13 s |
| LMP-97 raw | 62 | 6,150, all the same | 65 s | 10 s |
| LMP-98 raw | 68 | 5,722, all the same | 61 s | 9 s |

Without a GPU, a part of LMP-97 with 18 minutes of recordings took 60 s for the
full pass and 5 s for the second one. That part has more sound without a word
than the whole episode. So the second pass takes 8% to 21% of the time of the
full pass on this computer.

Of the 155 words added to the processed recordings, 131 have a word in the raw
transcript at the same place. On 75 faint sounds without speech, the pass added
nothing. The sync points did not move. One overlap marker and one pause marker
appeared, and one overlap marker became longer. In one place, three words share 120 ms, which
is too short for speech.

The progress of an import counts the second pass as a fifth of the work of each
recording. Only a new transcription gets the replies. A saved project and a
transcript that Studio already has keep their words, until the producer chooses
**Transcribe again**. The other 12 languages have no test with recordings.

### Remove one of the two pauses

Delivered in WW-1166, not yet heard by Martin. The rule is in
[Text, cuts and mutes](#text-cuts-and-mutes), and
[`OnePause`](../internal/review/pause.go) finds the range. Studio extends the cut
when the producer makes it, and saves the result as an ordinary cut. The renderer
still never moves an edge, and a saved project does not change.

The first trial changed 102 of 292 cuts of fillers and repeats, and removed a
median of 90 ms and 140 ms more. Both neighbours stayed intact in 136 of 140
fillers instead of 130, and in 104 of 113 repeats instead of 98. The delivered
version, on every filler and repeat, recognised with 5 s on each side:

| Recordings | Cuts | Longer | Both neighbours read, exact | Both neighbours read, longer |
| --- | ---: | ---: | ---: | ---: |
| LMP-97 processed | 166 | 73 | 149 | 150 |
| LMP-98 processed | 131 | 52 | 113 | 114 |
| LMP-97 raw | 167 | 72 | 153 | 155 |
| LMP-98 raw | 142 | 55 | 120 | 120 |

No join that was correct with the exact cut became wrong with the longer one. The
counts differ from the trial because the transcripts now hold short replies, and
because this check needs both neighbours side by side in the text.

With Magic Edit on processed recordings without edits:

| | LMP-97 | LMP-98 |
| --- | ---: | ---: |
| Cuts of words | 182 | 135 |
| Longer than the words | 86 | 58 |
| Extra time removed, median and 90th percentile | 60 and 300 ms | 60 and 313 ms |
| Two pauses of 40 ms or more left, before and after | 101 and 28 | 64 and 13 |
| Pause left in total, median, before and after | 390 and 330 ms | 280 and 240 ms |
| Longer cuts over a timed word or 60 ms of voice | 0 | 0 |

The pauses that stay double have another cut or sound without a word between the
words. Studio does not look past an earlier cut, so "um, uh" can keep part of a
second pause. It also does not shorten the pause that stays, because timing alone
does not show that a pause sounds wrong. A listening study of that question
(WW-1123) was cancelled. Look at it again if producers report joins that sound
wrong.

### Mark sound without words

Delivered in WW-1167, and accepted by Martin on 24 December 2026.
[`soundMarkers`](../internal/review/speaker.go) marks 400 ms or more of sound that
still has no word after the second pass, on the microphone that recorded it. It
can be laughter, a cough or missed speech, so the marker names only the presenter
and the length. It offers no cut and no mute, and Magic Edit leaves it alone.

- Count sound that reaches 10 dB below the speech of that microphone, the limit
  that a filler must also reach. Join sounds up to 120 ms apart, and count only
  the blocks with sound.
- Leave 60 ms beside each timed word, because its time is an estimate. Skip the
  place of a word without a time.
- Give each sound a row, as a pause has, because no words exist to hold the
  buttons. The row divides the turn of a presenter who stopped for more than
  750 ms. During playback, highlight the presenter who talks over the sound.
- A click on the row selects the sound on its microphone. The producer can then
  use Mute, for example for a cough.
- The marker arrows visit it, and Ignore hides the button and saves the choice.
  The previous version opens such a project and passes over the unknown kind.

| | LMP-97 | LMP-98 | LMP-97 raw | LMP-98 raw |
| --- | ---: | ---: | ---: | ---: |
| Sound markers | 24 | 27 | 27 | 24 |
| For each hour after the sync point | 37 | 39 | 43 | 40 |
| Over a timed word on that microphone | 0 | 0 | 0 | 0 |

The first trial found 28 places in LMP-97 and 22 in LMP-98. It counted only the
sound that the recogniser read as nothing or as "ha". The markers also hold
sounds that it reads as "yeah" when it hears them with more silence around them.
At 15 dB below speech there were 40 and 42 markers, and most of the extra ones
were faint.

Broader rules in an earlier study raised the prompts without a matching event
from 1 to 42 in 46 minutes, so the limit of 400 ms matters. Keep the marker only
if a producer finds it useful.

### Laughter, later

WW-1162 holds this study, and nothing beyond it is agreed. The recogniser
sometimes writes "Ha ha ha" for sound that it hears alone: four places in LMP-98
and eight in LMP-97. That is not a detector.

A small sound classifier could label the places that have no words. Candidates
include [CED-tiny](https://huggingface.co/mudler/ced-gguf) (5.5 million
parameters, Apache-2.0) and
[Zencastr's laughter model](https://huggingface.co/zencastr/laughter-detection)
(90.7 million parameters, MIT). Zencastr reports 88% precision and 70% recall on
its own podcast audio, with starts that are 1.6 seconds off. The level of the
microphone can place the start better. CrispASR 0.8.61 has no function for such a
model, so either candidate needs a second runtime inside the one binary. Weigh
that cost first.
