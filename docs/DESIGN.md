# Jive Studio design

Studio stores edit decisions without changing the recordings.
A project ties each word to its microphone, aligns the recordings and
describes what to play. Preview and export use the same decisions.

The [brief](BRIEF.md) defines the intended experience. The [README](../README.md)
describes today's desktop. The [review of b334f24](research/guigui.md#producer-feedback-on-b334f24)
distinguishes requested changes from proposals and tested behaviour.
The [workspace, profile and export review](https://linear.app/wimpress/issue/WW-1075)
supersedes conflicting instructions from that review. The later
[production review](https://linear.app/wimpress/issue/WW-1089)
takes precedence over both. The implemented changes await producer acceptance.
The [workspace review after 0ded105](research/guigui.md#workspace-review-after-0ded105)
supersedes conflicting interaction requirements from WW-1089.
Martin endorsed the proposals. The local desktop implements the
refinement, which still awaits his review.
We [chose to build in Go](decisions/001-build-jive-studio.md).
The current toolkit, recogniser and media libraries are implementations,
not permanent commitments. The [original assessment](#original-assessment)
records the alternatives we started with.

## Editing a conversation

The [desktop design review](research/guigui.md#desktop-design-review)
updates the [reviewed prototype](research/guigui.md#reference-for-editor-changes).
Keep Mute and Cut visible. At `e5fe701` the project menu contains
Save project, Running order, Export episode and Models. Inline markers
keep their labels and previews beside the relevant actions.

### Proposed workspace navigation

The [workspace implementation](../experiments/guigui/workspaces.go)
replaces the project menu with persistent destinations and a Save action.
It stops the outgoing workspace's preview, but does not stop export jobs.
The editor retains the current project and manual fold choices.
The [earlier desktop checks](research/delivery.md#desktop-review-results)
cover the original thirteen interactions. The [workspace checks](research/guigui.md#linux-workspace-checks-after-0ded105)
compare the revised controls and separate Linux results from producer review.

Put **Show**, **Edit**, **Order** and **Export** together on the left
instead of the project menu. Martin preferred this placement after
seeing the [right-hand layout](research/guigui.md#workspace-selector-placement).
Keep the active destination visible in every workspace. These are
destinations, not required steps. Keep one fixed-height toolbar. Anchor
the document icon and **Save** immediately after Export in all four views.
Move the project filename to the native window title and Show. Remove the
title's hover area, not the shortcut hints on controls. Centre the active
workspace's transport or view selectors in the available space.

In Edit, keep playback and the two navigators together. Segment navigation
uses the same ordered markers as Order, including Start but skipping adverts.
Go to pauses at the source anchor and reveals the corresponding passage.
At narrow widths, shorten the marker count and omit icons before
removing labels from the four
destinations. Reserve room for **Mute Martin** and **Cut all voices**
so selecting an overlap does not move the controls under the pointer.
Keep Undo and Redo accessible. Keep Ctrl+S and Ctrl+E (Command on macOS).
On returning to Edit, check the selection, scroll position, playhead
and keyboard focus.
Switching views must not trigger transcription, export or a reset of the
producer's draft. A running export continues in the background.

Show identifies the project, active profile and revision, artwork,
available clips, templates and source recordings. **Episode details**
opens the single form in Export. Keep **Podcast profiles** and
**Transcription models** on opening and in Show. Group the latter under
**On this computer**. Models do not travel with a profile.
Keep modal input separate from navigation. Do not require Done to switch.

Use one episode draft for the form, generated text, previews, names,
repairs and export. Clicking a repair must open the relevant field or
transition, not the workspace that used to contain it. Preserve the
running job's snapshot if the producer edits the next draft.

### Transcript and waveform interaction

The [desktop entry point](../cmd/jive-studio/main.go) and synthetic demo
share [Guigui code](../experiments/guigui/). Prefer existing widgets and
compose them before drawing custom Ebitengine content. Isolate general
toolkit problems for upstream. Keep podcast behaviour in Studio.

Use one text document so a selection can cross speakers. Keep names,
timecodes and audio actions outside the editable text. Map the selection
back to source times, not positions in rendered audio. From a waveform,
keep the exact dragged interval even inside a word. Highlight simultaneous
words separately when their text is not adjacent. A gap can contain a
playhead or selection without containing a word.

**Page navigation:** page by the height of the visible transcript,
not a count of turns or seconds. Count wrapped lines and closed folds as
displayed. Keep the caret near its previous screen position and seek to
the destination word as for a click. Leave wheel scrolling independent.

**Playback:** measure the spoken line in the wrapped document, including
folds. Reposition only when the line leaves the middle 40% to 60% band.
Manual scrolling suspends following until the line returns to that band
or playback restarts. Do not move an active selection or correction.

**[Horizontal waveforms only](decisions/003-use-horizontal-waveforms.md):**
the editor uses a single layout without per-turn waveform strips. Keep
the transcript scrollable. At either edge of the horizontal waveform,
scroll the time window while the pointer
remains down. Hold the original source sample fixed as the other endpoint
moves. Keep selection separate from dragging a sync handle. Check both
endpoints on release, not just the highlight.

A marker locates a passage to check. It does not identify the right edit.
Keep its range separate from the longer contextual preview. For a restart,
store both attempts so either can play without selecting the conversation
between them. For an overlap, show which other voices a shared cut would
remove. The [read-only marker trial](research/marker-placement.md) and
[prepared editor](research/prepared-review.md) use different detection
and editing paths. Do not infer overlap from coincident word times alone.

After an edit, **Review** plays the edited mix from the start of the
marker's transcript turn to its end. Use the clicked row, not the most
recent speaker at the playhead. If the turn has gone or the marker sits
on a pause, include speech either side. During playback, a successful
marker action starts at the same point but keeps playing to the end of
the programme, including music. Do not start playback on a paused edit.

### Text, cuts and mutes

Typing corrects one timed word without changing its source time or audio.
<kbd>Delete</kbd> and <kbd>Ctrl</kbd>+<kbd>K</kbd> act on a selection,
not a caret. Use the earliest start and latest end of the selected words,
including intervening silence. If an
unselected audible word overlaps that range, require **Cut all voices**.
A waveform selection already includes every microphone. Neither gesture
means mute the highlighted microphone. <kbd>Ctrl</kbd>+<kbd>L</kbd> mutes
a single microphone when the selection makes that target clear. Use
<kbd>Command</kbd> instead of <kbd>Ctrl</kbd> on macOS.

**Correction control:** right-click selected text to open
**Correct text** with the wording already selected. The only other
command on selected words should set sync for the clicked word's
microphone. While the field has focus, route editing keys to the field,
not the audio shortcuts. Default to one replacement. Find matches in
the displayed wording, including earlier corrections. Show the count
and context before **Replace all**. Match within one transcript turn,
not across turn boundaries. A batch replacement takes one undo step. Cancel changes
nothing. Preserve direct typing over one word in the transcript.
See the [current interaction](research/guigui.md#correcting-a-transcript).

Keep corrections tied to original word references. For a phrase that
changes the word count, preserve the original range on one microphone.
Do not invent timings for replacement words. If a later cut splits the
range, flag it for review rather than printing the full phrase against
partial speech. Version 4 protects multi-word corrections from older readers.

Compare displayed UTF-8 byte ranges with the original words before
mapping them into the folded view. Tint only changed wording, leaving
matching words at either end of an insertion plain. Playback, risks
and selection take precedence. The tint is not part of the document.
Use original lengths and sentence endings to group timed captions,
so a longer replacement does not shift the next cue. Keep a corrected
phrase together over its retained source range.

The check uses timed words, not proof that no other voice is present.
In the [cut safety trial](research/cut-safety.md), comparing levels
rejected a quieter copy but also missed quiet replies. Both sound
checks exceeded the confirmation limit on episode 98. Keep them out
of Delete. Assess missed replies separately from misplaced word edges.

Save each cut separately as a half-open range of 22,050 Hz playback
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
would show a false gap or cover the sound now playing there. See the
[prior-art checks](research/prior-art.md#checks-for-jive-studio) for
overlapping edits, individual restoration and music cues.

## Running order and transcript folds

The desktop editor now supports the workflow from episode 98. See the
[interaction checks](research/guigui.md#running-order-and-fold-checks)
and [audio checks](research/episode-mix.md#running-order-and-adverts).
Producer review is incomplete. Keep the existing
[editing interactions](#editing-a-conversation) and horizontal waveforms.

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

The [transcript view](../experiments/guigui/folds.go) replaces each closed
range with one space in the text widget. It maps selections and corrections
back to the original text. The project stores no fold state.
Apply the default once when opening a saved project or resuming a
prepared session. Do not apply it again on redraw, edit, Undo, Redo or
return to Edit. Keep newly made cuts available for immediate review.
An explicit jump to hidden speech still reveals it. Initial positioning
must not reopen the preamble.

### Mark the conversation

Right-click a turn timecode. Opening or dismissing the menu must not
seek, change the selection or edit the project. Left-click still seeks.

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

**Order** manages the running order. Present the intro at Segment 1,
later segments with their stings, ad breaks and the outro at End in
listening order. Support assigning, replacing, previewing and detaching
clips without deleting markers. Retain reusable music, voice entry cues
and per-segment exceptions. An unassigned segment or ad break adds no
time or audio to playback or export. Distinguish this from a missing
file or an invalid anchor for an assigned clip. Preserve the assignment
for repair rather than silently dropping it or moving it to another word.

Use the [same arrangement for playback and export](#music-and-delivery).
Keep the pre-ducked overlap for music. Play a supplied advert in full,
without speech over it or a default sting in its place. Do not copy
advert assignments when reusing another episode's music.

**Shared boundary:** allow one ad break and one new segment at the same
point. Finish any preceding music tail, play the full advert, then start
the sting. Bring in speech at the sting's voice entry. Do not reuse any
of the advert as quiet time for the sting. Reject duplicate markers of
the same kind there. Preview either clip to hear the whole transition.

At `0ded105` the [running order](../experiments/guigui/running_order.go) sorts indices
by source position, not the stored markers themselves. Later segments
inherit the default sting unless they have their own clip or the producer
chooses **Detach clip**. **Use default** restores inheritance. An ad break
never inherits music.

**Refined controls:** replace the Running order heading with Undo, Redo,
return to the start of the transition and **Play transition**. Toggle
Pause and Resume in place. Keep Enter and preview both sides of the join.
Show chapter starts in the finished mix beside the programme list.
Keep source time for locating or moving a marker in Edit. Put **Show in
Edit** and a marker menu beside the selected segment, above its chapter
title. Keep marker movement and removal separate from clip replacement
and detachment. The [transition study](research/episode-mix.md#explaining-a-transition-in-order)
maps the old actions to the new controls, including legacy gap states.

**Production review after f208b6a:** distinguish the end of the outgoing
programme from the incoming voice anchor. For a new join, place the
sting at the established end after edits and any shared advert. Preserve
tails, quiet replies and unidentified sound. If the boundary is uncertain,
show the retained interval for review rather than deleting it. Reuse the
same reversible arrangement for playback, preview, chapters, captions
and export. Never retime an existing mix just because Studio opened it.

Resolve an unset entry to the clip's final boundary, not a guessed ducking
point. Keep automatic end distinct from a confirmed end at the same frame.
Preserve explicit alignments in native frames across overrides, reuse,
save and offline handover. No incoming cue applies to an outro. See the
[join checks](research/episode-mix.md#production-review-of-the-joins).

**Implementation:** `Clip.Cue = -1` resolves to the native frame count.
An explicit end stores that count. The MP3 measurement key uses the
resolved cue so confirmation alone cannot invalidate the measurement.
Order draws the music and retained speech against the same output range
that Preview plays, including the closing words before the outro.

New markers with music and first sting assignments set `Break.Join`.
The arrangement finds the last retained word end, including partial
mutes, and protects earlier markers and music tails. It removes only
measured quiet from retained passages. It leaves 150 ms beside unknown
sound where available, not at a known word edge. **Check join** points
to retained sound for preview. If the split crosses speech or an
unlabelled reply, move the marker. The advert and sting move together.
Changing the incoming cue changes the overlap, not the outgoing end.
**After previous segment** opts an old mix in. The gap menu offers
**Restore: Shortened gap** or **Restore: Original gap** to clear the join
and return to the previous setting, including legacy shortening.

**Gap handling at f208b6a:** use the [marked segment](research/episode-mix.md#episode-98-segment-gaps)
to find the preceding gap after edits. Preview from the outgoing speech,
not just the two seconds before the clip. Count the sting up to voice entry,
not its overlapping tail. Preserve the full advert and all music.
The [transition arrangement](../internal/render/transition.go) looks for
continuous quiet across the retained voices between timed speech and the
clip. It checks measured levels, leaving margins around non-quiet sounds.
Missing measurements and sound without timed words cannot establish quiet.
Running order reports available or shortened time and offers **Preview**,
**Shorten gap** and **Restore gap**. The arrangement derives shortening
from the retained source intervals on each render, rather than saving a
second cut. Changing a cue, moving a marker or reopening recalculates the
same decision instead of subtracting the gap twice.

At that revision new stings opted in to shortening. Existing markers
keep that timing on open. Unassigned markers do not shorten audio.

Keep existing version 1 to 3 projects and local sessions readable. Treat
earlier sting breaks as segment transitions. Keep their original positions,
clip overrides and sound. Ad breaks and segments without a sting need
version 3. Version 4 protects gap choices, named chapters, publication
settings, multi-word corrections and recognition provenance. Earlier
readers reject new incompatible data rather than discarding it on save.
Keep writing earlier formats when they can express the whole edit.

### Check the complete edit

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

The revision after `b334f24` removes the setup view. Unsynchronised
imports open the transcript. The status names microphones still needing
a cue, and the timecode commands stay disabled until all have one.
Opening or dismissing a menu must not change the project or seek.

**Set sync point** acts on one recording. Right-click an unselected
word for sync alone. In a selection, sync targets the word under the
pointer, not the caret or the first speaker. Correction applies to the
selection. Keep the existing safeguards for invalid ranges.
Show the mark on both transcript and waveform. Drag an existing blue
waveform handle to refine its cue. Right-click it to clear that cue.
A track without timed words has no word to click for its initial cue.
This remains an [open question](BRIEF.md#open-product-questions).
Automatic count-in suggestions use the
[rise into the vowel](research/sync-refinement.md). A manual choice uses
the clicked word's start. Never recalculate saved points on opening.

Store each point as a position in the source audio, independent of the
word's spelling. Subtract that track's sync time from each source time to
place it on the shared clock. The three instances of "four" now coincide
at zero. Earlier audio has negative times and remains available for review.
Word corrections and later cuts must not move a sync point.

The [desktop experiment](research/prepared-review.md#what-studio-saves)
displays time from the earliest recording rather than showing negative
times. Add the latest source cue to the shared clock for display.
Remember that origin if a cue is cleared. When sync changes, move the
displayed programme boundaries by the change in origin. Correcting one
microphone must not move the programme on the other microphones.
Keep cues and programme boundaries in playback frames. Convert each word
time from milliseconds once, then add the exact padding for its microphone.
Use the decoded length, not a duration rounded to milliseconds. Earlier
sessions keep their original rounded delays and edit positions on load.

**Set Start** and **Set End** act on the whole conversation. From a timecode,
allow up to 100 ms before the first word or 200 ms after the last.
Stop at a timed word, a missing measurement or a 10 ms block at or above
-50 dBFS on any microphone. Leave an unset boundary at the corresponding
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

[Preparation](../internal/review/cache.go) caches the transcript and
measurements separately from editorial choices. A [saved project](../internal/review/project.go)
stores the original words, corrections, sound levels, sync points, bounds,
edits and music settings. Save references to the media using relative
paths and verify their contents before reuse. A saved project can open
without running the recogniser. Moving the project requires moving its
media with it.

Keep versions 1 to 4 and local sessions readable. Store new editorial
decisions, including phrase corrections, named segments and the chosen
show details, with the episode. Protect incompatible saves from older
readers. Keep the model installed on this machine separate from the
record of how the original words were produced.

Version 5 stores publication settings and profile clip references. Both
saved projects and preparation caches use the earliest version that can
preserve the decisions. Even unbranded publication settings need version 5
because older readers selected Linux Matters by show name. Version 4
projects with explicitly saved Linux Matters details migrate to its
profile reference. They still require a local unlock to use the assets.
Version 6 protects automatic entries, outgoing joins, unresolved source
dates and geographic publication zones. Opening a project does not infer
a recording date from the timestamps of its copies.

The [episode export](research/episode-export.md) checked that an edit could
survive reopening, selective restoration and rendering. It did not check
whether the producer wanted that edit. Compare the original and the join.
If a join loses speech, check the word times before blaming the audio cut.

## Playback and lossless export

The [Statigo trials](research/statigo-audio.md) led to embedded
`ffmpeg-statigo` for decoding and lossless export. The
[converter comparison](research/resampler.md) favours standalone SoXR
for analysis, playback and mixed rates. Render from the recordings,
not the preview. Use the highest input rate and convert each absolute
boundary once. Use one plan for cuts, mutes and ramps in preview and
export. The [episode export results](research/episode-export.md) cover
Linux x86-64. macOS packaging and playback still need testing.

At a jump between retained samples, apply the same [11-frame ramp](research/passage-joins.md)
on each microphone. Use only retained audio. Do not move an edge, shorten
the programme further or fade the start or end of the recording. A mute
does not start or end a ramp. If only a few frames remain between two
cuts, use the nearer ramp rather than multiplying both gains. Show the
resulting peaks, including partial blocks at the edges of a waveform bar.

### Music and delivery

The [episode mix trial](research/episode-mix.md) used generated music in
both layouts. Start and End bound speech. Anchor a break to incoming speech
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
and stop export. Check clip contents for playback, export and reuse.
Opening and saving must still work when a clip is missing or has changed.
Reuse the previous project's roles, not a live link to its decisions.

Average stereo presenters for speech, but preserve both music channels
until the producer chooses a layout. At `b334f24`, a stereo clip selected
stereo automatically. New projects now start in mono instead.
Preview the selected layout and render the master from the original
recordings. Compare the generated examples with the show's real music
before relying on the suggested voice entry.

### Proposed show profile

At `e5fe701`, the [renderer](../internal/render/episode.go) uses the show
name to select Linux Matters artwork and tags. A label is not a profile
identity. Separate three kinds of state:

- **Application:** ship a versioned Linux Matters profile with the
  [assets and templates](research/delivery.md#linux-matters-show-profile).
  Share the same defaults and fixed templates between the three presenters.
  Let other producers create and edit their own profiles. A portable
  profile should contain its reusable settings, templates and assets,
  not episode data, local paths, model weights or unlock state.
- **Computer:** offer Podcast profiles in the opening dialogue. Remember
  activation across restarts and upgrades in the local user's settings,
  not the project. The temporary six-digit PIN is `000000` for testing only.
  A PIN can prevent accidental use. It cannot restrict access to assets shipped
  in the application. A presenter-only distribution would need a
  separate trust boundary if confidentiality matters.
- **Project:** offer the profile picker in Show. Store the
  profile identifier and revision, editorial fields and actual choices.
  Suggest a match from filenames, never from a typed show name alone.
  Preserve earlier projects and existing assignments. Never replace
  music or reapply defaults on opening. Protect new fields from older
  writers in both the saved project and the preparation cache. Check
  both `frameEdits.version` and `Session.writeProject`. Prepared tracks
  require at least version 4, but publication and profile clips require
  version 5.

Export a user profile as a versioned bundle with its own assets and
voice cues. Validate names, references and content before import.
Reject paths outside the bundle and do not overwrite a profile on a
name clash. An imported profile cannot claim the built-in identity.

The [profile store](../internal/profile/bundle.go) uses versioned
`.jive-profile` bundles. Saved profile revisions retain their own assets,
and the latest revision can be edited without changing existing projects.
At `0ded105` the editor separates Details, Artwork, Music, Website and Video text.
Apply a profile revision explicitly in Show. Selecting or saving a revision
does not change assigned music. Import does not activate a profile for an episode.
For offline handover, import every revision referenced by the project,
including those used by its music clips. Built-in media and templates ship
with the application and require only local activation.

**Refined profile editor:** use **Details**, **Artwork**, **Clips**,
**Show Notes** and **Video Description**. On Artwork, pair each text
and bar colour field with a swatch and picker. Synchronise both directions
with `#RRGGBB` and preview the title and bars over the chosen background.
Offer **Delete profile…** with confirmation for user-created and imported
profiles only. Remove the choice without losing revisions or assets
needed by saved episodes, including episodes not currently open.

Keep the show name in Details, not the episode form. Preserve old saved
names, unbranded projects and existing substitutions. Never activate a
profile because a name matches. In Clips, offer Intro, a variable list of
named bumpers with **Add bumper**, and Outro. Selecting a clip shows
playback, a waveform and the same draggable voice entry point as Order,
without a speech lane. Show the precise offset. Omit the cue for outros.
Use profile defaults for new assignments only. Allow episode overrides.

The [profile roles](../internal/profile/music.go), bundle validation,
project references and Order chooser use the same numbered bumper keys.
The display name is separate. Renaming a bumper or removing its neighbour
does not renumber it. Old `bumper-1` and `bumper-2` references still
resolve against their saved revisions. Never alternate automatically.
Resolve built-in music by stable role, revision and content hash, not a machine-specific
path. Keep producer-supplied clips relative to the project. If the
required profile is locked or unavailable, explain how to restore it
without changing the saved project or silently exporting a different mix.

Keep the publication date, time and zone separate from the recording
date. The [production review](research/delivery.md#episode-details-and-publishing-controls)
replaces the empty time and numeric zone picker with editable local
defaults. Keep the draft separate from the confirmed instant. Preserve
legacy fixed offsets rather than guessing a geographic zone.
On first import prefer embedded recording dates across the recordings.
Only when none exist, use file modification dates. Keep conflicting
dates for the producer to choose. For publication resolve the chosen
wall time against the zone rules on that date. Reject skipped times and
offer both offsets for repeated times. Save the date, time, zone and
offset together so handover does not reinterpret the instant.
Use one Markdown editor in Export. Populate the draft from episode fields
and the template once. Refresh computed fields without replacing edited
prose. Never silently overwrite a manual change to a generated value.
Copy the complete website document including its front matter.
**Save as** opens a file chooser with `<nn>.md` as the suggested name.
It writes a new file rather than overwriting an existing file. Linux Matters
host, guest and sponsor lists, YouTube ID and PeerTube short ID belong
to the editable front matter. Keep them out of general forms.
Preserve saved values and substitutions for imported profiles.
Keep this separate from saving the project or exporting the transcript.
Use named substitutions in the supplied video template. Keep the MP3
measurements with the export they describe. The [MP3 resolver](../internal/render/mp3.go)
prefers a verified current output, retains matching measurements saved
with a moved project, and can measure a producer-selected local MP3.
Measuring a file does not confer ownership. Flag missing, changed or stale
files and explain the measurement source. Adding video IDs or editing
notes does not change the encoded audio. Copy each read-only video field separately, without
including warnings or publishing. Use monospace for both template editors,
the Markdown draft and selectable video title and description. Keep the
ordinary interface and transcript typography unchanged.

### Export episode

**Production review:** show all current blockers next to Export, ahead
of notices, previous results and on-disk status. Link each reason to its
repair in Show, Edit, Order or Export. Recheck after a repair without
resetting the selected files. Explain temporary busy states separately.
Name transitions using automatic clip end in a warning with a route to
Order. Never gate playback or export on this warning. An unavailable
asset, an invalid anchor or an unresolved sync error still blocks export.

The **Export** workspace replaces the **Export episode** menu item.
Ctrl+E (Command+E on macOS) opens it without writing files.

For a new export, select mono and four outputs: FLAC, MP3, MP4 and
Markdown. Do not downmix an existing project when it opens. Respect an
explicit channel choice and saved format choices. At `e5fe701` Studio
lists the automatic PNG separately and refuses existing destinations.
The [export review](research/delivery.md#export-review-of-e5fe701)
supersedes both choices.
Keep WAV, M4A and Opus available. Offer only Markdown for the transcript.
Explain obsolete selections when reopening an older project rather
than starting a video because someone once selected a thumbnail.
Keep the legacy automatic layout for older projects until the producer
chooses Mono or Stereo. Remove obsolete standalone PNG, plain text and
timestamp file choices from the panel, without adding replacement outputs.

**Refined Export layout:** centre **Episode**, **Cover & tags**,
**Thumbnail**, **Preview**, **Show Notes** and **Video Description**
in the toolbar after Save. Separate the two text views visually. Use the
full width for them. Keep Copy and Save as above the Markdown, and each
video copy action beside its field. Keep title, number, summary and count,
recording date and confirmed publication time and zone together in Episode.

Keep file choices in a right sidebar beside the other views. Group
**Exported files**, compact Mono/Stereo and fixed-height rows for
Format, Filename and Status.
Label Markdown **Transcript** to distinguish it from Show Notes. Nest
reviewed captions and the automatic PNG under MP4. Keep WebVTT independent.
Give Destination an editable path and **Choose…** folder picker. Keep
folder drops. Group Destination, repairs, warnings and the primary
**Export N formats** action together. Scroll the list and notices as
needed, not the action out of reach. Preserve choices across views.

In Cover & tags, align artwork and dimensions with a table of resolved
tags. Link **Edit episode** to the form. Below, pair chapter names with
mix times, links to Order and a copy glyph on **Copy timestamps**.
Describe what each selected format actually embeds and explain omissions.
See the [format comparison and preview rules](research/delivery.md#inspecting-outputs-after-0ded105)
and [Linux output checks](research/delivery.md#linux-output-checks-after-0ded105).
When MP4 is off, hide Thumbnail and embedded captions, not Preview.
Use the [preview player](../experiments/guigui/export_player.go) to play
the full current audio mix when MP4 is off. With MP4 selected, decode a
verified current video export or label the temporary animation as a
short sample. Use the audio clock to advance frames and chapter
navigation. Stop the previous source when switching modes. Seek the
video and audio streams to the same frame boundary.
Keep this playback separate from running export jobs.

**Files:** distinguish the last attempt from current files on disk.
Refresh the destination on open, restart and after each file operation.
Use a full-width list with file icons, names, sizes, modification dates
and times. Keep warnings beside the affected output and show the final
MP3 byte count and duration. Keep failures visible even when there is
nothing to browse. A matching filename alone does not authorise deletion.

**Replacement and deletion:** check all target paths before mixing,
including the automatic thumbnail. List collisions once. Offer Replace,
Skip existing or Cancel. Confirm deletion separately. Identify every
affected file and recheck it before acting. Protect source recordings,
assigned clips, projects and unrelated files. Never follow a link to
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

**Progress:** when export starts, give the space occupied by the setup
controls to a live display. Keep the files and their states visible.
Use [Visualiser's layout and motion](research/delivery.md#live-export-progress)
with native graphics. Place the stage and progress bar above four aligned
gauges for time, speed, size and time remaining. Pair the frame count with
the codecs and active encoder. Give the spectrum and current render room
to move below them. Keep labels and digits steady as values change.
Use the same gauges and one gradient bar for audio. Keep Encoder's
format details, not its animated symbols or second progress indicator.
Give the speed trace more space in both views.

**Automatic encoder selection:** follow Visualiser's platform order.
Test an H.264 encode with the packaged FFmpeg and the actual conversion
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
**Copy timestamps** calculates video description timestamps and warns
when they fail YouTube's chapter rules. **WebVTT upload** and **Feed
chapters** are optional files. Embedding reviewed captions in MP4 is
opt-in each time Export opens. See the
[format checks](research/delivery.md#where-chapters-and-captions-go).

Resolve show, number, title, date and output names once. Let the producer
choose the channel layout, deliverables and destination, inspect the
actual cover, tags, thumbnail and animated preview, then follow progress.
Keep existing files safe. Identify any failed output rather than reporting
the whole selection as complete.

The [episode renderer](../internal/render/episode.go) uses one lossless
master and one arrangement for the selected outputs. Compressed audio and
video encode from a private WAV, not from another compressed output.
Preserve stereo in the soundtrack, even if the spectrum uses mono.
At `e5fe701`, matching recording filenames suggest Linux Matters and
the episode number. A confirmed show, number, title, date and file
selection travel with the project. The destination is local to the
exporting computer. Keep unrelated projects free of Linux Matters branding.

Map retained speech through each microphone's alignment, cuts, mutes
and inserted clips. Apply corrections without moving source boundaries.
Do not print excluded speech because its fold was open. Flag uncertain
word ranges and missing advert captions instead of manufacturing text.

Keep a chapter name with its segment when the order changes. When named,
the opening segment starts at zero. For later chapters use the bumper start after
any shared advert, or the retained boundary without a bumper. Captions
follow the voice, not the bumper. Recalculate both on export. See the
[measured example and format rules](research/delivery.md#one-clock-for-every-output).

The [delivery comparison](research/delivery.md#installed-desktop-checks)
covers the adapted Go presets and drawing code. The Nix package supplies
FFmpeg and FFprobe for compressed output and preview. This keeps x264
separate from the embedded Statigo build. Neither Jive tool is a runtime
dependency. Keep both as references pending macOS and producer checks.

## Local transcription and timing

The [transcription study](research/transcription.md) led to a
[comparison of three models](research/transcription-trial.md#original-comparison-protocol).
The Go engine uses CrispASR with different weights. Preparation supports
both 2B and Nano in the
[initial desktop catalogue](decisions/002-curate-the-desktop-model-catalogue.md).
Recommend 2B initially and show Nano as the
smaller, faster alternative. Keep three concerns separate:

- The catalogue records the source, revision, licence, size and advertised
  languages of each model.
- The runtime returns words and timings. On fresh imports, `just run`
  reports the selected device and timings in the terminal. Only a non-zero
  compute counter from the recogniser confirms GPU work. The Vulkan driver
  selection applies to transcription, not the editor window.
  The [compute comparison](research/prepared-compute.md)
  used a [synthetic pair](research/prepared-pair.md), not a general speed test.
- Compare recognition, both word edges and resource use on the same speech.
  [Independent labels](research/timing-corpus.md) let us score the sound
  of a word even when the spelling differs.

**Opening dialogue:** Studio builds the same editor before and after
loading. Until a project is ready, the toolbar is inactive and the
transcript and waveform areas are empty. **Open project** uses the system
file chooser. The chooser, dropped projects and command line all use the
same project reader. Cancelling returns to the opening dialogue.

**Models dialogue:** a centred modal opens over the inactive editor.
It replaces the opening dialogue if no project is open.
The pinned Guigui uses one application root. Its `basicwidget.Popup`
supports modal content, as the [correction popup](../experiments/guigui/point_menu.go)
illustrates. Do not launch another process or introduce a window toolkit.
Restore focus and the editing position on close.

Group Installed and Available rows. Align model, download size,
recommendation, status and actions. Use recognisable icons with labels
or tooltips, including a bin for removal. Show download progress, cancel,
verification, retry and removal confirmation beside the affected model.
Each model owns its full language names, source, licence, capabilities
and [trial details](research/transcription-trial.md#what-the-model-picker-should-explain).
Do not use country flags for languages or a shared language footer.

**Setup:** offer the recommended download when recordings need
recognition, never as a condition of opening a project. The Nix package
includes CrispASR and the transcription helper. On x86-64 the CPU path
requires AVX2, FMA and F16C, not AVX-512. Use Radeon Vulkan acceleration
when available and otherwise fall back to CPU. Weight downloads are
separate from the application. Models lists installed and available
weights, the active choice, size, languages and measured performance.
Show progress, cancellation and retry. Verify size and checksum before
making a download selectable. Remove only Studio-managed weights, never
a transcript or project. The installed application stores models and
preparation caches under the user's configuration directory, in
`jive-studio`. Developer launches use the repository's ignored directories.

Apply a new selection to fresh preparations. Record the model revision,
language and runtime used. Do not silently prepare an existing session
again: the recording-based cache holds corrections and edits against
the original words. See the [catalogue comparison](research/transcription-trial.md#model-choices-for-the-desktop).

The [packaged import checks](research/transcription-trial.md#packaged-imports)
cover Linux x86-64 with and without acceleration. The [producer
workflow](BRIEF.md#a-producer-can-finish-an-episode) still needs a second
presenter. Apple silicon needs separate build, import, playback and
export checks.

Transcribe each microphone locally. Identify the presenter by track.
Store each word's source times separately from corrections. Keep overlapping
contributions distinct. Unknown timing is not zero. Do not manufacture a
word end from the next start. A pair of valid times can still span silence.

| Evidence | Consequence |
| --- | --- |
| [Listening pilot and context trial](research/transcription-accuracy-trial.md) | All three models found a phrase but disagreed on its extent. A window change recovered the phrase and lost a reply elsewhere. |
| [Recognition methods](research/transcription-accuracy.md) and [selective retries](research/prepared-variants.md) | Keep the original pass. Retrying, combining timings and acoustic refinement did not consistently improve both edges. Filtering duplicates also removed genuine speech. |
| [Acoustic verification](research/acoustic-verification.md) and [fixed-text alignment](research/word-alignment.md) | A displaced phrase improved, but repetitions shrank to 20 ms. Agreement between methods cannot certify a cut. |
| [Independent benchmark](research/prepared-benchmark.md) and [Whisper comparison](research/prepared-alternative.md) | Nano led initially, 2B on replication. The tested Whisper build did not justify a switch. |
| [Sound events](research/prepared-events.md) | Detecting more labelled sounds caused more interruptions. Keep sound markers separate from editable words. Do not automatically mute an unexplained sound. |

## A reversible first cut

**Experimental, not the desktop default.** The [first-cut trial](research/first-cut.md)
writes ordinary edits to a separate project. The private decision log
includes rejected and uncertain candidates. They are not desktop markers.
Reopening a project must not rerun the rules and reverse a producer's choices.

Verify sync before considering a cut. Moving one microphone by 90 ms in
episode 89 changed a decision from shorten to keep. Check all microphones
even between words. A gap in recognition need not be silent. Leave uncertain
audio alone.

The [historical comparison](research/historical-edits.md#frozen-protocol)
matched microphones to the release before reading the draft decisions.
Only pause reductions passed qualification. A missing voice does not prove
a mute. The method missed too many known speech cuts to score them.
The [corpus record](research/historical-edits.md#corpus-preparation-and-provenance)
distinguishes measured and inferred sync. Exclude `LMP-81s-*` demos,
not episode 81. Use processed presenter tracks, not paired raw copies.

### Finding silence is not permission to shorten it

1. **Find quiet audio.** The [processed recordings](research/processed-pauses.md)
   support a simple threshold calculated from the programme. Leave noise
   removal to Jive Vocals. A [controlled mix](research/silence-truncation.md)
   exposed a risk to fades. Exclude known music from estimation and cuts.
   [Per-microphone checks](research/adaptive-pauses.md) can expose cancellation
   in the mix, but can also reject genuine gaps.
2. **Choose what to shorten.** The simple check found quiet sound at all
   102 selected historical midpoints, not every editorial opportunity.
   The release combines manual edits and Audacity truncation. Only a mix
   captured before and after the effect isolates its changes. A producer
   must identify manual hesitation cuts.
3. **Choose how much to leave.** [Handovers and within-turn pauses](research/conversational-timing.md)
   have different typical lengths. That improved timing predictions but
   did not select more historical reductions than taking the longest gaps
   first. Neither result establishes what sounds natural.

## Historical appendix

The text from "Original assessment" onwards preserves the initial
19 December 2026 discussion verbatim. Its proposals describe the starting
point, not the current implementation or the work queue.

## Original assessment

**I think Jive Studio is a very good idea, and technically achievable.** Your existing production workflow gives you several advantages that a general-purpose podcast editor would not have.

I would approach this as building a **spoken-word document editor that understands audio**, rather than building an audio editor that also understands text.

That distinction should inform almost every design decision we make.

## 1. What we can learn from Ducking

I read both articles, examined the application screenshot and ran the interactive illustrations. There are some excellent ideas in here, including several that I think we should adopt regardless of the eventual user interface.

### Designing a better podcast editor

[Adam Solove's first article](https://www.adamsolove.com/ui/ducking/2026/06/03/better-podcast-ui.html) challenges some assumptions inherited from music production software that make editing spoken-word audio unnecessarily difficult.

![Ducking podcast editor](https://www.adamsolove.com/making-of/assets/screenshot.png)

*Ducking, by Adam Solove. The vertical waveform, transcript and project overview share a common playback position.*

There are five ideas worth examining individually.

#### Magnetic time

Traditional audio editors position audio clips at specific points in time. Ducking instead treats them as an ordered sequence, calculating their positions from the duration of preceding material.

Remove ten seconds from the introduction and everything that follows moves ten seconds earlier. Intentional silence is an explicit part of the arrangement.

This is exactly the behaviour I would expect from a transcript editor. Deleting a paragraph from a document does not leave an empty space where the paragraph was.

**Adopt this principle.** For Jive Studio, however, the three presenter recordings must share the same underlying timeline.

[Interactive examples: absolute and magnetic layouts](https://www.adamsolove.com/ui/ducking/2026/06/03/better-podcast-ui.html#fig-2)

#### Skip regions

This is probably my favourite idea in either article.

Rather than splitting recordings into hundreds of disconnected clips, Ducking marks portions of the original recording to skip during playback. The editor can expand those regions again, much like folding code in a text editor.

Consider this transcript:

> **Martin:** This week I've been experimenting with, erm, what's it called, oh yes, PipeWire.

After editing:

> **Martin:** This week I've been experimenting with `[…]` PipeWire.

The omitted recording still exists. Clicking the omission could reveal what was removed, restore it or adjust the cut.

This gives us non-destructive editing, understandable edit history and the freedom to experiment without damaging the source recordings.

[Interactive example: skip regions](https://www.adamsolove.com/ui/ducking/2026/06/03/better-podcast-ui.html#fig-5)

#### Pin-based alignment

This is particularly relevant to your stings, bumpers, introductions and outros.

Ducking allows music to be attached to meaningful positions in the preceding and following speech. The music remains associated with those positions as the episode changes.

The important observation is that you are rarely making a creative decision such as:

> Start playing this sting at 00:23:17.450.

You are making a decision such as:

> Play this sting between the end of Mark's segment and the beginning of Alan's.

Those are fundamentally different instructions.

Jive Studio could make this considerably simpler than Ducking because your production requirements are narrower. A sting could be an object inserted directly between paragraphs in the transcript.

```text
MARTIN
And that is what I have been working on this week.

────────────────────────────────────────
  ♫  Linux Matters • Section sting
────────────────────────────────────────

ALAN
Well, this week I have been playing with...
```

Moving or removing preceding speech would automatically reposition the sting.

I would investigate whether we can express most of your music arrangements through sensible placement and fade defaults, without exposing pins or automation curves at all.

[Interactive example: pins and constraints](https://www.adamsolove.com/ui/ducking/2026/06/03/better-podcast-ui.html#fig-7)

#### Vertical audio navigation

Rotating the traditional waveform timeline through 90 degrees is an inspired decision.

It allows three representations of the episode to scroll together:

- A complete episode overview.
- A detailed view of the audio.
- A readable transcript.

The interactive demonstration also shows how the project overview can indicate section boundaries, search results and historical changes.

However, this is where I would depart from Ducking. Adam explicitly describes the transcript as neither an afterthought nor the primary editing surface.

**For Jive Studio, I think the transcript should be the primary editing surface.**

I would investigate keeping waveforms available for precision work without requiring the editor to interact with them during routine editing.

[Interactive example: synchronised navigation](https://www.adamsolove.com/ui/ducking/2026/06/03/better-podcast-ui.html#fig-8)

#### The limitations of Ducking as our reference

The application screenshot also illustrates what I would avoid. It dedicates considerable space to equalisation, compression, gain reduction, attack, release and other audio engineering controls.

Jive Vocals already demonstrates that we can make those decisions automatically.

We should preserve that philosophy.

## 2. What we can learn from the multiplayer architecture

[The second article](https://www.adamsolove.com/ui/ducking/2026/06/10/podcast-multiplayer.html) is ostensibly about collaborative editing with Automerge. I think its most valuable lessons for Jive Studio are about the underlying data model, even if we never implement collaborative editing.

### Keep the original audio immutable

Ducking distinguishes between three things:

1. The original audio recording.
2. The instructions describing which parts to play and how.
3. The resulting position of that audio in the edited episode.

This distinction is essential.

For example, suppose Martin coughs 23 minutes into the original recording. We suppress that cough and subsequently remove five minutes of earlier conversation.

The instruction to suppress the cough should remain attached to the original recording at 23 minutes. It should not need to be recalculated because the cough now occurs 18 minutes into the edited episode.

[Interactive example: the anatomy of a clip](https://www.adamsolove.com/ui/ducking/2026/06/10/podcast-multiplayer.html#fig-2)

### Associate words with recording timestamps

Ducking attaches timing information to individual words in its transcript.

Correcting a spelling mistake preserves the associated timing. Replacing a whole sentence can lose the individual word timings while retaining the surrounding boundaries.

This exposes an important distinction for Jive Studio:

| User action | Expected result |
|---|---|
| Correct a transcription error | Change the text, preserve the audio |
| Delete spoken words | Remove the corresponding audio from playback |
| Restore deleted words | Restore the original audio |
| Move a passage | Rearrange the corresponding audio |
| Insert a sting | Introduce new audio at that position |

We need to make these operations intuitive without confusing transcript correction with audio editing.

[Interactive example: transcript timing marks](https://www.adamsolove.com/ui/ducking/2026/06/10/podcast-multiplayer.html#fig-4)

### Store editorial decisions, not rendered results

This is the architectural principle I would take from the article.

A Jive Studio project should describe how to produce an episode from its source recordings. It should not require repeatedly rewriting those recordings.

That gives us a natural basis for undo, redo, saved projects, restoring deleted material and rendering the finished episode.

Adam's use of audio fingerprints to verify that project format migrations did not change the resulting audio is also worth remembering.

### Multiplayer can wait

Real-time collaboration is interesting, particularly for a podcast with three technically capable presenters.

However, the second article demonstrates how much additional complexity comes from synchronisation, conflict resolution, audio distribution, caching and permissions.

I would not make multiplayer a requirement. Nor would I commit to Automerge at this stage.

There is an important distinction between **multi-presenter audio editing and multi-user editing**. We only need the former to validate this idea.

## 3. Why I think Jive Studio is particularly viable

Your existing workflow simplifies several difficult technical problems.

| Challenge | Advantage we already have |
|---|---|
| Identifying speakers | Each presenter has a separate recording |
| Separating overlapping speech | Each voice is already on its own track |
| Inconsistent microphone quality | Jive Vocals |
| Matching presenter loudness | Jive Vocals |
| Audio decoding and encoding | FFmpeg Statigo |
| Distribution formats and metadata | Jive Encoder |
| Video production | Jive Visualiser |
| Representative evaluation material | Existing Linux Matters recordings, where retained |

In particular, we do not need to begin with speaker diarisation, the process of working out who spoke when in a mixed recording.

We already know who owns each microphone.

We can transcribe each presenter independently and combine the results chronologically into a single conversation.

```text
Mark.flac   ──► Transcription ──┐
                               │
Martin.flac ──► Transcription ──┼──► Unified transcript
                               │           │
Alan.flac   ──► Transcription ──┘           │
                                           ▼
                                    Editorial decisions
                                           │
Stings and bumpers ────────────────────────┤
                                           ▼
                                     Episode master
                                      ┌────┴────┐
                                      ▼         ▼
                                   Encoder  Visualiser
```

There is also some encouraging academic precedent. Researchers at UC Berkeley and Adobe Research demonstrated transcript-based editing of independently recorded interview tracks, linked editing, pause manipulation, retake selection and automatic crossfades in [Content-Based Tools for Editing Audio Stories](https://vis-ucb-maneesh.stanford.edu/papers/audiostories/audiostories.pdf).

Their work is particularly relevant because it addresses the relationship between editing text and maintaining synchronised audio tracks.

## 4. The difficult problems we need to solve

I do not think transcription itself is the biggest technical risk.

**The biggest risk is whether editing the transcript produces natural-sounding conversation without requiring frequent manual repairs.**

### Word-level timing accuracy

Recognising what someone said and identifying precisely where each word begins and ends are different problems.

Consider:

> I was going to install Ubuntu, sorry, Fedora on that machine.

Removing "Ubuntu, sorry" should produce:

> I was going to install Fedora on that machine.

A successful edit must preserve the end of "install", the beginning of "Fedora", a natural pause and the surrounding acoustic characteristics.

Even a perfectly accurate transcript does not guarantee a convincing edit.

We need to investigate:

- Word-level timestamps.
- Forced alignment, which matches a known transcript more precisely to recorded speech.
- Detection of suitable audio cut points.
- Automatic short crossfades.
- Preservation of breaths, pauses and room tone.

Whisper.cpp is an obvious initial candidate for local transcription, although its [word-level timestamp functionality is described as experimental](https://github.com/ggml-org/whisper.cpp#word-level-timestamp-experimental).

[WhisperX](https://github.com/m-bain/whisperX) is an interesting reference for improving alignment accuracy using an additional speech model. Its [research paper](https://www.isca-archive.org/interspeech_2023/bain23_interspeech.pdf) also illustrates why transcription benchmarks alone cannot establish suitability for audio editing.

These are candidates for evaluation, not technology selections.

### Overlapping conversation

This is probably the most interesting design challenge specific to Linux Matters.

Imagine this exchange:

```text
MARTIN  I installed the latest version of Ubuntu...
MARK                          Oh, nice!
MARTIN  ...on my old ThinkPad.
```

What happens when I select and delete "Oh, nice!"?

Removing that period of time from all three tracks would also remove part of Martin's sentence.

Instead, the editor needs to distinguish between two fundamental operations:

| Operation | Behaviour |
|---|---|
| Remove part of the conversation | Close the gap across all presenter tracks |
| Remove an individual contribution | Silence that presenter while preserving everyone else's timing |

These are different editorial intentions.

I would investigate whether Studio can infer the appropriate behaviour from the selection and surrounding speech, with a straightforward way to override it.

We must also account for laughter, interruptions, acknowledgements, coughing and other sounds that may not appear in the transcript.

### Silence is part of the conversation

A transcript does not adequately describe timing.

> That's brilliant.

And:

> That's... brilliant.

Can convey entirely different meanings.

We need a way to represent and manipulate meaningful pauses without requiring the editor to return to waveform editing.

Likewise, I would resist automatically removing every filler word, hesitation and silence. A conversational podcast should still sound conversational.

### Maintaining synchronisation

We need to understand how your source recordings are captured and aligned today.

Independent recordings can introduce different start times, clock drift and occasional discontinuities.

Transcript timestamps must refer to a reliable shared timeline before we can safely edit all three presenters together.

### Playback must be immediate

The editing experience will depend heavily on how quickly the user can:

- Click a word and hear it.
- Select a sentence and audition it.
- Delete a passage and hear the resulting join.
- Undo an edit.
- Jump elsewhere in an hour-long recording.

We should treat interactive playback and final rendering as separate technical concerns, while ensuring that both interpret the same editorial decisions.

## 5. Where Jive Vocals fits

My initial recommendation is to **retain Jive Vocals as a separate processing step during discovery, but leave open the possibility of an integrated user experience.**

There is no reason to introduce uncertainty into an audio processing pipeline that has already proved itself.

Longer term, I like the idea of a user dropping their original recordings into Studio and having the application prepare everything automatically.

```text
Import recordings
       │
       ▼
Analyse and prepare voices
       │
       ▼
Transcribe and align
       │
       ▼
Ready to edit
```

The user does not necessarily need to know that Jive Vocals performed the preparation.

Whether that involves invoking the existing executable or extracting reusable Go packages is an engineering decision for later.

The [current brief](BRIEF.md#align-the-recordings-and-mark-what-to-keep)
supersedes the original proposal to compare raw and processed recordings.
Use the same presenter files throughout the edit.

## 6. What I would investigate next

I would organise discovery into five areas, in this order.

| Priority | Investigation | Question to answer |
|---|---|---|
| 1 | Transcription and alignment | Can we produce sufficiently accurate, word-timed transcripts locally? |
| 2 | Audio editing | Can we turn transcript selections into convincing audio edits automatically? |
| 3 | Conversation modelling | How do we represent simultaneous speakers, pauses, interruptions and non-verbal audio? |
| 4 | Editing interface | How do we make the transcript sufficient for almost all everyday editing? |
| 5 | Go technology | Which libraries and frameworks support responsive playback, rendering and the intended interface? |

I would put recording, remote recording, multiplayer editing and publishing integrations aside until we have established the quality of the core editing experience.

### The first practical experiment

Before committing to a user interface framework, project format or application architecture, I would take a representative five to ten minutes of an existing Linux Matters recording.

Choose a passage containing:

- All three presenters.
- A false start or retake.
- Overlapping speech.
- Laughter and interruptions.
- Technical vocabulary and proper nouns.
- A long pause.
- A section transition.

Identify ten representative edits using the existing Audacity workflow. Then investigate whether we can reproduce those edits using transcript selections and automatically calculated audio boundaries.

Listen to the resulting mix and measure how many edits require manual correction, what went wrong and how long the process took.

That experiment will tell us considerably more about the viability of Jive Studio than selecting a GUI toolkit.

---

## 7. My provisional vision for Jive Studio

I would describe the application as follows:

> **Jive Studio is a podcast editor that lets you edit a conversation as easily as editing a document.**

I would like us to explore these principles:

- **Transcript first.** Edit what people said, rather than the graphical representation of the sound they made.
- **Audio aware.** Preserve the timing, character and natural rhythm of conversation.
- **Non-destructive.** Never modify the original recordings.
- **Opinionated.** Make the ordinary production decisions automatically.
- **Local by default.** Investigate an experience that requires neither a subscription nor uploading unpublished recordings.
- **Podcast specific.** Do not attempt to build a general-purpose digital audio workstation.

The opportunity is not to recreate Audacity with transcription bolted on. It is to make most of the reasons you currently open Audacity disappear.

**The next thing I would like to understand is how you actually edit an episode of Linux Matters.** Particularly what you remove, what you rearrange, how you deal with people talking over each other, how you align the recordings and how you place the stings.

That will give us the real editorial operations against which to assess the available technology.
