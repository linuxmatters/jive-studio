# Jive Studio design

Studio stores edit decisions without changing the recordings.
A project ties each word to its microphone, aligns the recordings and
describes what to play. Preview and export use the same decisions.

The [brief](BRIEF.md) defines the intended experience. The
[producer manual](../wiki/Home.md) describes today's desktop.
The [workspace review after 0ded105](research/guigui.md#workspace-review-after-0ded105)
supersedes conflicting interaction requirements from WW-1089. See the
[review history](BRIEF.md#review-history) for earlier requirements and
the distinction between engineering checks and producer acceptance.

We [chose to build in Go](decisions/001-build-jive-studio.md).
The current toolkit, recogniser and media libraries are implementations,
not permanent commitments. The [original assessment](ORIGINAL-ASSESSMENT.md#original-assessment)
records the alternatives we started with.

## Application and verification tools

[Decision 005](decisions/005-separate-studio-from-research.md) separates
the application from tools used to check it. At `34a7284`, Just, Nix and
the package scripts already build only `cmd/jive-studio`. The remaining
problem is what that command imports and which tools the project maintains.

| Responsibility | Current source | Target |
| --- | --- | --- |
| Desktop, icons, fonts and editor tests | `experiments/guigui` | `internal/desktop` |
| Safe pause suggestions | `experiments/firstcut` and the editor's `pauseCut` | Analysis in `internal/review`, actions in `internal/desktop` |
| Synthetic presenter pair | `experiments/transcription/pair.go` | `tools/fixtures` |
| Reference recognition and offline preparation | `cmd/transcribe` and `experiments/transcription/prepare.sh` | `tools/transcribe` |
| Word timing and labelled samples | `cmd/wordbench` and `experiments/transcription/maptask` | `tools/wordbench` and its input preparation tools |

The editor needs the session reader, presenter names and transcript
types even after the demo goes. The pause action uses only the quiet
middle of a gap that passes the context checks. Preserve the exact
frame range, sync and programme bounds, evidence from every microphone,
music and cut exclusions, and Restore. It must not run the automatic
draft or shorten pauses on open.

The [packaged worker check](research/desktop-runtime.md#apple-silicon-and-arm-linux)
needs an independent command to compare against Studio's private
worker mode. Both use the same recognition library. Neither the
reference command nor the generator belongs in a desktop package.
Keep test support shared with the editor accessible to its tests
without importing tool code into the application.

Use the [development build](../wiki/Development.md#build-and-check-a-change)
for routine work. Run benchmarks only on request, with explicit input
and output locations. A clean checkout must build without a private
episode, a model download or an old `renders/` tree.

## Editing a conversation

The [desktop design review](research/guigui.md#desktop-design-review)
updates the [reviewed prototype](research/guigui.md#reference-for-editor-changes).
See [Edit the conversation](../wiki/Edit-the-Conversation.md) for the current
controls. At `e5fe701` these still used a project menu, now superseded by
the workspace navigation.

### Proposed workspace navigation

The [workspace implementation](../experiments/guigui/workspaces.go)
replaces the project menu with persistent destinations and a Save action.
It stops the outgoing workspace's preview, but does not stop export jobs.
The editor retains the current project and manual fold choices.
The [earlier desktop checks](research/delivery.md#desktop-review-results)
cover the original thirteen interactions. The [workspace checks](research/guigui.md#linux-workspace-checks-after-0ded105)
compare the revised controls and separate Linux results from producer review.

Martin preferred left-hand destinations and a persistent Save action after
seeing the [right-hand layout](research/guigui.md#workspace-selector-placement).
The [brief](BRIEF.md#desktop-experience) specifies the agreed controls.
Segment navigation shares Order's ordered markers, including Start but
skipping adverts. A jump pauses at the source anchor and reveals the
corresponding passage.

Workspace switches must preserve selection, scroll position, playhead,
keyboard focus and the episode draft. They must not trigger recognition or
export. Models are local settings, not part of a profile.

Use one episode draft for the form, generated text, previews, filenames,
repairs and export. A repair opens its specific field or transition.
A running export uses a snapshot independent of the next draft.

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

A text cut uses the earliest start and latest end of the selected words,
including intervening silence. If an unselected audible word overlaps the
range, require confirmation that the cut removes all voices. A waveform
selection already includes every microphone. A mute targets one microphone
only when the selection identifies it.

Route editing keys to the correction field while it has focus. Find
matches in displayed wording, including earlier corrections, within each
transcript turn. A batch replacement takes one undo step. Cancel changes
nothing. See the [correction study](research/guigui.md#correcting-a-transcript).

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

At `0ded105` the [running order](../experiments/guigui/running_order.go) sorts indices
by source position, not the stored markers themselves. Later segments
inherit the default sting unless they have their own clip or the producer
chooses **Detach clip**. **Use default** restores inheritance. An ad break
never inherits music.

The [transition study](research/episode-mix.md#explaining-a-transition-in-order)
maps the old actions to the refined controls, including legacy gap states.
Show chapter starts in finished mix time and locate markers in source time.
Keep marker movement separate from clip replacement.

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
At `f208b6a`, Running order reported available or shortened time and
offered Preview, Shorten gap and Restore gap.
The arrangement derives shortening from retained source intervals on each
render, rather than saving a
second cut. Changing a cue, moving a marker or reopening recalculates the
same decision instead of subtracting the gap twice.

At that revision new stings opted in to shortening. Existing markers
keep that timing on open. Unassigned markers do not shorten audio.

See [project versions](#projects-and-recordings) for compatibility rules.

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

The revision after `b334f24` removed the setup view in favour of the
transcript. Cut, mute and programme markers require a cue for each
microphone. Opening or dismissing a menu must not change the project or seek.

Sync acts on the microphone of the word under the pointer, not the caret
or first speaker in the selection. A track without timed words has no
word to click for its initial cue.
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

Read project formats 1 to 6 and local sessions, writing the earliest
format that preserves the whole edit. Earlier readers reject incompatible
data rather than discarding it on save. Treat earlier sting breaks as
segment transitions and preserve positions, clip overrides and audio.
Version 3 supports ad breaks and segments without a sting. Version 4
supports prepared tracks, phrase corrections, named chapters, gap choices
and recognition provenance. Keep the installed model separate from the
record of how the original words were produced.

Version 5 stores publication settings and profile clip references. Both
saved projects and preparation caches use the earliest version that can
preserve the decisions. Even unbranded publication settings need version 5
because older readers selected Linux Matters by show name. Version 4
projects with explicitly saved Linux Matters details migrate to its
profile reference. They still require a local unlock to use the assets.
Version 6 protects automatic entries, outgoing joins, unresolved source
dates and geographic publication zones. Opening a project does not infer
a recording date from the timestamps of its copies. See the
[handover guide](../wiki/Project-Handover.md) for the media and profile revision
requirements.

The first project save uses a hard link to avoid overwriting an existing
file. New profile bundles and Show Notes files use the same protection.
The separate [lossless export helper](../internal/render/export.go) also
uses hard links. Desktop media export stages files and commits them through
atomic rename or exchange operations instead. See
[destination checks](#export-episode) for ownership rules.

The [episode export](research/episode-export.md) checked that an edit could
survive reopening, selective restoration and rendering. It did not check
whether the producer wanted that edit. Compare the original and the join.
If a join loses speech, check the word times before blaming the audio cut.

## Playback and lossless export

The [Statigo trials](research/statigo-audio.md) established lossless
decoding and export with both library profiles. The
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

At `e5fe701`, the [renderer](../internal/render/episode.go) used the show
name to select Linux Matters artwork and tags. A label is not a profile
identity. The subsequent design separates three kinds of state:

- Application: a versioned built-in profile with fixed
  [assets and templates](research/delivery.md#linux-matters-show-profile).
  Portable user profiles contain reusable settings and assets, not episode
  data, local paths, model weights or unlock state.
- Computer: activation persists in local settings across restarts and
  upgrades, not in the project. The trial PIN prevents accidental use.
  It cannot protect shipped assets. Confidential distribution would need
  a separate trust boundary.
- Project: the identifier, revision, editorial fields and actual choices.
  Suggest a match from recording filenames, but never activate it or
  reapply defaults on open. Check both `frameEdits.version` and
  `Session.writeProject` when introducing incompatible fields.

Export a user profile as a versioned bundle with its own assets and
voice cues. Validate names, references and content before import.
Reject paths outside the bundle and do not overwrite a profile on a
name clash. An imported profile cannot claim the built-in identity.

The [profile store](../internal/profile/bundle.go) uses versioned
`.jive-profile` bundles. Saved profile revisions retain their own assets,
and the latest revision can be edited without changing existing projects.
At `0ded105` the profile editor separated Details, Artwork, Music,
Website and Video text. The later refinement changed the controls, now
described in [Show and podcast profiles](../wiki/Show-and-Podcast-Profiles.md).
Selecting or saving a revision does not change assigned music. Import does
not activate a profile for an episode. Deleting a user profile removes the
choice without losing revisions or assets required by saved episodes,
including episodes not currently open. Profile defaults apply only to new
assignments; episode overrides retain their own native-frame cue.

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

### Export episode

See [Preview and export](../wiki/Preview-and-Export.md) for today's
controls. The production review distinguishes blockers from warnings.
An unavailable asset, invalid anchor or unresolved sync error blocks
export. An automatic voice entry does not. Recheck readiness after repair
without resetting selected files; distinguish temporary busy states.

At `e5fe701` Studio listed the automatic PNG separately and refused existing
destinations. The [export review](research/delivery.md#export-review-of-e5fe701)
supersedes both choices. New projects default to mono. Preserve saved
explicit layout and format choices, as well as legacy automatic layout
until the producer selects a layout. Explain obsolete standalone PNG,
plain text and timestamp choices on reopen. A legacy PNG selection does not
select MP4.

The current file sidebar holds formats, filenames and states separately
from the selected preview or publication editor. Destination accepts an
editable path, a folder picker or a folder drop.
Cover & tags lists the resolved metadata and programme chapter times,
including format-specific omissions. See the
[format comparison and preview rules](research/delivery.md#inspecting-outputs-after-0ded105)
and [Linux output checks](research/delivery.md#linux-output-checks-after-0ded105).
Use the [preview player](../experiments/guigui/export_player.go) to play
the full current audio mix when MP4 is off. With MP4 selected, decode a
verified current video export or label the temporary animation as a
short sample. Use the audio clock to advance frames and chapter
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

**Progress:** the [live export study](research/delivery.md#live-export-progress)
adapts Visualiser's progress layout and Encoder's format details for
a common audio and video display.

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
and opt-in embedded captions. See the
[format checks](research/delivery.md#where-chapters-and-captions-go) for
the player and upload evidence.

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

### Statigo media integration

Studio uses the [Statigo Go bindings](decisions/004-use-statigo-for-all-media.md)
for all FFmpeg work. The shell, tests, Nix package and native builds use
the same default 8.1.3.0 profile as Visualiser, without the `embedded`
tag. The smaller profile covered lossless audio but not Studio's x264
fallback. The [source map](research/delivery.md#reuse-the-export-code)
and [Linux results](research/delivery.md#bindings-only-delivery) distinguish
what we adapted from what we tested. Neither sibling is a dependency.

- **Inspection.** Restrict recording inputs to local FLAC and WAV files.
  Inspect the finished MP3 separately, after the muxer closes. Check the
  stream, duration and file identity. A selected MP3 supplies measurements,
  not ownership. Keep the saved values for offline handover.
- **Audio.** Encoder's packet loop reads Studio's private 24-bit WAV.
  Its filter graph supplies the codec's rate, format and channel layout.
  Write the profile cover as a packet. Drain the decoder, graph and
  encoder, including a partial last frame, before closing the container.
- **Timing.** Derive chapters and captions from the finished arrangement.
  Copy FLAC packets without decoding them again. Write ordered Xiph tags,
  native chapters or late Nero chapters as the format requires. For MP4,
  split overlapping reviewed cues into intervals with all active voices.
  Write those as timed UTF-8 samples, not as text painted on the video.
- **Video.** Feed Studio's drawings into Visualiser's colour conversion
  and H.264 encoder. Copy each channel of the master into its own AAC
  plane. Only the spectrum uses mono. Count samples and pictures separately,
  rescale packet times to each stream and drain both codecs. If hardware
  encoding fails, start the next candidate from the beginning. A write
  or close error fails the file instead.
- **Playback.** Give each decoder a separately verified open file, not
  the destination path. Limit the demuxer to the MOV family and the
  `fd` protocol. On a seek, cancel the old workers and decode from an
  earlier point. Discard preroll and AAC padding. Use the audio position
  at 22,050 Hz to choose a picture from three reusable buffers. Keep the
  current mix and short sample independent of any earlier export.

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
silicon results and producer acceptance separate. The [delivery checks](research/delivery.md#before-retiring-either-tool)
remain necessary even when a build succeeds.

## Desktop runtime

Studio installs one executable and starts a second instance for recognition.
The [runtime study](research/desktop-runtime.md) compares the candidate with
`b6b2f57`. The [implementation issues](https://linear.app/wimpress/issue/WW-1105)
track native checks separately from producer acceptance.

For 0.1.0, allow only Ebitengine's Linux `glxinfo` probe as an external
utility at runtime. Do not bundle it. This limit excludes build tools, development
experiments or native calls to the operating system. System libraries,
desktop services, drivers and the app's own recognition process are not
utilities that the producer has to install.

### Desktop integration

- **File selection.** The [Guigui example](research/desktop-runtime.md#native-file-dialogues)
  uses `github.com/hajimehoshi/dialog`. The [local adaptation](../third_party/dialog)
  runs GTK 3 on one locked thread and schedules an AppKit sheet on the
  main queue. The importer applies one result at a time in `Tick`. Cancel
  leaves the selection intact. An accepted empty path or failed GTK
  initialisation is an error. Save As still refuses to replace a file.
- **Preferences.** Select conventional Control shortcuts on Linux and
  Command on macOS. Retain Studio's dark appearance. Check the first use
  of text fields and lists, not just startup. There is no need to read
  the desktop's Emacs key theme or replace one settings command with another.
- **Graphics.** Keep Ebitengine unmodified. Debian and Nix supply
  [the graphics probe](research/desktop-runtime.md#toolkit-probes-on-linux).
  The Nix build puts its provider first on the desktop search path. The separate
  [Ebitengine patch](https://linear.app/wimpress/issue/WW-1116) would
  query GLFW directly. It does not block 0.1.0.

### Recognition without a second installed programme

[Command](../internal/transcription/runtime.go) uses `os.Executable` and
`exec.CommandContext`, never a project path or an environment override.
Studio dispatches `--studio-worker` before parsing desktop options. It
accepts only `check`, `gpu` and `prepare`. The child inherits the thread
limits and device settings from `Cmd.Env`. It needs no display. Guigui's
clipboard emulation prevents background polling of the system clipboard.
Research commands stay in [cmd/transcribe](../cmd/transcribe).

The editor passes the absolute Studio root in `JIVE_STUDIO_ROOT`.
On macOS, [GLFW changes directory before main](https://github.com/hajimehoshi/ebiten/blob/ab7a373dc140/internal/glfw/init_darwin.go).
The worker must not look for weights inside the app bundle.
It checks CPU features before calling the native recogniser.
It reads verified weights and writes one transcript per track into a
temporary session. [Preparation](../internal/review/cache.go) drains
progress and waits for the child before retrying. Exit 3 requests model
selection. A completed session becomes visible only after validation.
An in-process call cannot interrupt native inference or contain a crash.

**Offline operation is not enforced isolation.** Removing `offline` and
`setpriv` removes the Linux kernel restriction on creating sockets.
It does not permit recognition to send recordings or fetch missing weights.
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
check [loader dependencies](research/desktop-runtime.md#gpu-selection-and-performance)
separately.

### Packaging and compatibility

[Native builds](../packaging/crispasr.sh) and [Nix](../nix/crispasr.nix)
use the same pinned CrispASR 0.8.61, GGML and C2PA sources. Use CMake's
static dependencies rather than a list of model archives maintained by
hand. Linux omits OpenBLAS and OpenMP. The [comparison](research/prepared-compute.md)
covers both catalogue models. Nix on x86-64 Linux adds Vulkan with a
runtime lookup. Apple silicon targets embedded Metal shaders and system
Accelerate. The [native Mac build](research/desktop-runtime.md#apple-silicon-and-arm-linux)
verified the relocated worker, not the interactive editor.

Do not embed shared libraries for extraction at startup. The loader needs
them before Go starts, and extraction reintroduces a launcher and writable
library paths. Keep model weights downloadable. Retain application assets,
desktop entries, icons, signatures and notices alongside the executable.

Install Studio directly at the former launcher paths. Keep the relative
Debian symlink and the Mac bundle name. Nix supplies the GTK schemas,
graphics probe and driver paths before the desktop starts. Respect
explicit video driver paths and `TAILOR_NIXOS_DRIVERS=0`. Check relocation
through paths with spaces. Follow the [runtime checks](research/desktop-runtime.md#repeat-the-inventory-and-validate-changes)
and [delivery checks](research/delivery.md#bindings-only-delivery).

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

The opening dialogue, file chooser, dropped projects and command line
share one project reader. The pinned Guigui uses one application root.
Use its `basicwidget.Popup` for the modal model dialogue as in the
[correction popup](../experiments/guigui/point_menu.go). Do not launch
another process or introduce a window toolkit. Restore focus and editing
position on close. See [Getting started](../wiki/Getting-Started.md) for
model selection and import.

**Setup:** model selection is not a condition of opening a project. The
Nix package links CrispASR into Studio. On x86-64
the CPU path requires AVX2, FMA and F16C, not AVX-512. Use Radeon Vulkan
acceleration when available and otherwise fall back to CPU. Verify download
size and checksum before making weights selectable. Remove only
Studio-managed weights, never a transcript or project. Installed and
development builds use the same `jive-studio` directory under the user's
configuration directory. Research commands use the same
[model directory](../wiki/Getting-Started.md#choose-a-transcription-model).
For isolated checks, set `JIVE_STUDIO_ROOT` to an absolute temporary
directory. This redirects models and preparation caches, not show profiles.

Apply a new selection to fresh preparations. Record the model revision,
language and runtime used. Do not silently prepare an existing session
again: the recording-based cache holds corrections and edits against
the original words. See the [catalogue comparison](research/transcription-trial.md#model-choices-for-the-desktop).

The [packaged import checks](research/transcription-trial.md#packaged-imports)
cover Linux x86-64 with and without acceleration. The [producer
workflow](BRIEF.md#a-producer-can-finish-an-episode) still needs a second
presenter. The [native Apple silicon build](research/delivery.md#bindings-only-delivery)
passed its package checks. Import, playback and export still need desktop checks.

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

The initial discussion of 19 December 2026 describes the starting point,
not the current implementation or the work queue.

### Original assessment

Read the [complete, unchanged assessment](ORIGINAL-ASSESSMENT.md#original-assessment).

### 1. What we can learn from Ducking

Read the [Ducking assessment](ORIGINAL-ASSESSMENT.md#1-what-we-can-learn-from-ducking).
