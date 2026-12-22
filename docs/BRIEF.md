# Jive Studio design brief

Jive Studio helps one producer turn separate microphone recordings into a
finished podcast by editing the conversation as text. **The transcript is
the editing surface**, whether the producer starts with the whole recording
or reviews an automatic first cut.

This brief records the intended experience. The [Studio manual](../wiki/Home.md)
describes what producers can do today. The [technical design](DESIGN.md)
explains how Studio works. An automatic first cut remains a research proposal.

## Desktop experience

The [workspace review after 0ded105](research/guigui.md#workspace-review-after-0ded105)
defines the toolbar, publishing and preview requirements. It preserves the
transcript editor and the sound of saved mixes. Martin endorsed the proposals.
Producer acceptance of the implementation remains separate.

| Workspace | Producer's task |
| --- | --- |
| **Show** | Choose a podcast profile, check the recordings and find settings for this computer. |
| **Edit** | Edit the conversation in the transcript and horizontal waveforms. |
| **Order** | Arrange segments and adverts, name chapters, assign clips and listen to transitions. |
| **Export** | Enter episode details, inspect and create files, finish Show Notes and copy the Video Description. |

Build [an independent Go application](decisions/001-build-jive-studio.md).
Prioritise Linux and macOS, with Windows if practical. One producer should
be able to return after a break and finish an episode without rebuilding a
workspace, configuring plugins or remembering settings. Aim for the speed
and visual restraint of Zed. Prefer one good default to another switch.

Use the [reviewed desktop design](research/guigui.md#desktop-design-review)
and the [reviewed prototype](research/guigui.md#reference-for-editor-changes)
as the references for everyday interactions. Judge the experience by doing
a job: can the producer hear an overlap, mute one contribution and check
the result without losing their place?

- **Make the first step obvious.** Offer both a saved project and a fresh
  import from the opening dialogue. Do not make profile setup a prerequisite.
  See [Getting started](../wiki/Getting-Started.md).
- **Keep the conversation in view.** Use one editable document with
  [horizontal waveforms](decisions/003-use-horizontal-waveforms.md).
  Selecting words must not move the document to make room for controls.
  Keep Mute, Cut and Save predictable across selections and workspace changes.
  The [workspace design](DESIGN.md#proposed-workspace-navigation) defines the toolbar.
- **Keep the producer's place.** Aim to keep the spoken line between 40% and
  60% of the visible page. Respect manual scrolling and text correction.
  Keep the caret, current timecode and playhead together even when paused.
  Seeking, paging and jumping between segments must not start playback.
- **Select speech or time.** Select across turns and speakers, or select
  exact time on all microphones, including silence. Let the producer drag
  past either edge without losing the starting point. Distinguish a hover
  preview from the actual playhead.
- **Protect the audio during correction.** Let producers fix a repeated
  name in one action and undo the batch. Keep original words and timing.
  Show which words changed. Removing text in a correction must not cut
  audio. Support familiar desktop shortcuts rather than Vim bindings.
- **Listen and edit in one pass.** When playing, replay the affected turn
  and continue. When paused, stay paused. Allow a single review of an edit
  and an independent restore without losing the producer's place. Ignoring
  a suggestion keeps the sound. Show removed words without drawing audio
  that no longer plays.

The [editing guide](../wiki/Edit-the-Conversation.md) describes the current
gestures, shortcuts and review controls.

## What a good edit sounds like

The presenters should sound like themselves, talking to one another. Remove
distractions without changing meaning, comic timing or the character of the
conversation. Shortening the episode is not a measure of success.

| Situation | Intended behaviour |
| --- | --- |
| The transcript misspells a name | Correct the text without changing the recording. |
| A presenter abandons a sentence and starts again | Cut the false start across the conversation, keeping all presenters in sync. |
| One presenter coughs while another speaks | Mute the cough on that microphone without removing time from any track. |
| Two or more people speak at once | Show which words coincide. Let the editor mute one voice without cutting the others. Preserve laughter and natural responses. |
| An unusually long pause interrupts the flow | Shorten it in context. Preserve deliberate pauses and music. Do not ask for a universal duration. |
| A presenter takes a breath | Normally keep it. Consider reducing a long, intrusive breath only if the result sounds natural. |

Keep "um", "er", repetitions and abandoned starts in the transcript.
Show laughs, coughs, claps and overlaps where they occur, and long pauses
with their duration. Identifying a sound does not mean it should be cut.
Calculate a silence threshold from the programme, never a fixed decibel
setting for the producer to adjust. Judge whether a pause interrupts the
conversation separately from how much silence to leave.

A cut removes the selected time on every microphone. If other timed speech
would also disappear, identify the words and require confirmation.
Never silently turn a cut into a mute. An untranscribed reply can escape
the warning, so keep the original available to hear.
See [Cut or mute audio](../wiki/Edit-the-Conversation.md#cut-or-mute-audio).

## Local transcription

Start with English and local CPU inference. Use a GPU where it helps.
The producer should not need a hosted service, a powerful GPU or a model
choice to get started. A prepared project should travel to another editor
without repeating recognition.

Start with [two Cohere models](decisions/002-curate-the-desktop-model-catalogue.md):
Transcribe 2 2B and Transcribe 2 Nano. Recommend one download.
Let producers select, download and remove models without a terminal.
Fetch weights from their publishers. Identify who supplied any conversion.
Open **Transcription models** over the current window. Keep the project
visible behind it. As in [Handy](https://handy.computer/), group installed
and available models. Make the recommendation, smaller download, speed
and active choice easy to compare. Use labelled icons for actions.
Give each model its own capabilities and full language names.
Put the [trial evidence](research/transcription-trial.md#model-choices-for-the-desktop)
behind the comparison, not in the way of choosing a model. Distinguish
the publisher's languages from the language of this import. Keep saved
edits independent of the models installed on this computer.

Keep the source transcript. A misspelt word can still select the right
sound. Accurate wording matters for search and captions, but the test for
an edit is what the producer hears. Never hide apparently duplicated speech
automatically. If a time is unknown, keep the recording accessible.

## Manual editing and an automatic first cut

Preparation does not grant permission to edit. A producer must be able to
finish a manual edit without accepting automatic cuts. For an automatic
draft, the aim is a playable edit, not a queue of suggestions to approve.
Keep uncertain speech. Let the producer check exceptions, review every
change or listen throughout. Preserve the originals and explain each edit.
Restoring one change after reopening must leave later decisions intact.

For a typical 35-minute Linux Matters episode the aim is a near-final cut
in **under ten minutes of active work**. Include review and repairs. Measure
unattended processing separately. This is a target, not a result.
The [first cut](research/first-cut.md) is still experimental.

## Align the recordings and mark what to keep

Use one recording per presenter. For Linux Matters, use Jive Vocals outputs
throughout. Never require a second set of raw tracks or a noise sample.

Align the same sound at its own position on each recording. Suggest a cue
when the word and sound agree. Moving one microphone's cue must not move the
others. Until every track has a cue, identify the missing cues rather than
inferring shared pauses or interruptions.

Start and End bound speech across all tracks. Allow a little quiet around
the chosen turn. Unset boundaries use the recording edges. Preserve exact
points in existing edits. Excluding the count-in must not disturb sync.
Reopening should restore alignment, bounds, edits and analysis.
See [Align the microphones](../wiki/Edit-the-Conversation.md#align-the-microphones)
for the controls.

## Running order and transcript folds

Mark the structure of the conversation first. Attach audio afterwards.
Right-click a turn timecode to set Start or End, start a new segment or
mark an ad break. Keep left-click for seeking. Start opens Segment 1.
Show thin dividers in the transcript. Number segments and ad breaks
independently in programme order, even when the producer works backwards.

Use **Order** to manage the marked programme. Use **Clips** for the
reusable audio, not the workspace. Assign an intro, bumpers and an outro.
Remove the permanent Default sting control. Preserve existing shared
assignments, exceptions and the ability to return to an inherited clip.
An ad break has its own recording, plays in full and does not start a
new segment. When both markers share a point, play the advert first,
then the sting. Bring in speech at the sting's voice entry.
Detaching a clip keeps the marker. Shows without adverts need no advert
setup. A show without music can still use segments.

For a new join, start the bumper at the end of the outgoing segment or
its shared advert. Do not make the producer cut the gap by hand. Preserve
speech and flag uncertain sounds for review. Make the join reversible.
Keep existing mixes unchanged unless the producer opts in.

Start the next voice at the end of the intro, bumper or sting by default.
Warn about automatic entries in Export without requiring confirmation.
Choosing **Confirm clip end** keeps the timing and removes that warning.
Let the producer align speech earlier against the music on two waveforms
and hear both sides of the join. Play the full clip. Show the closing
speech against the outro too. Show the gap before a clip separately from
its [voice entry point](research/episode-mix.md#explaining-a-transition-in-order).
Explain every genuine export blocker beside
the action and provide a direct route to fix it.

Whenever a project opens or reopens, collapse every foldable passage:
the preamble, the excluded ending and cuts across all microphones.
Let the producer expand or collapse each passage while working.
Returning to Edit in the same project must keep those choices.
Show why the passage is absent and how much time it covers. Expanding it
must reveal the text and editing controls, not restore the audio.
Never hide a retained contribution or lose the producer's place.
See the [interaction and audio rules](DESIGN.md#running-order-and-transcript-folds).

## Reference workflow: Linux Matters

This is one show, not a requirement for a particular presenter count,
format, naming convention, count-in or running order.

### Recording and preparation

Mark, Martin and Alan talk over Talky.io and record their microphones
locally in Audacity. One counts to three and all say "four" together.
That word aligns the tracks. They record about 15 seconds of room tone
out of habit, sometimes chat for a couple of minutes, then start the show.
They stop recording after the last segment.

Each uploads a mono 44.1 kHz `LMP-<nn>-<presenter>.flac` to a private
Telegram channel. The rotating editor runs Jive Vocals on the three files
and edits the processed audio in Audacity. No one has noticed drift.
Revisit drift correction only if an example needs it.

### What listeners hear

```text
Intro → segment 1 → sting → segment 2 → sting → segment 3 → outro
```

Each presenter leads a 10 to 15 minute conversation about something they
have made, done, played or discovered. The order varies. Each segment
starts directly, without introductions or routine greetings.

The fourth track holds an intro, outro and one or two similar stings.
The fades and ducking are already in the music. Speech starts over the
trailing fade. Reuse these cues between episodes. The producer should
only need to mark where the next segment starts. Earlier cuts must not
disturb that relationship. Other shows can use any number of breaks or none.

### Editing, review and delivery

The team records as live, rarely repeats a take and keeps no edit notes.
They remove distractions rather than rearrange sections. Jive Vocals
handles the noise floor. Idle microphones and ordinary breaths stay in.

Some pauses are cut by hand, sometimes with a hesitation. Audacity's
Truncate Silence then shortens gaps on the final mix using its defaults.
The team has not measured those settings. The recollection of 0.75 to
1 second remaining is not a specification for Studio.

Recordings usually last 30 to 45 minutes. Martin spends about 60 to 90
minutes editing. The editor shares the mix on Telegram for checks at normal
speed, sometimes on headphones or in a car. Not everyone hears the full
episode. The aim is consistent results whichever presenter edits, not
simultaneous editing.

Preview and export mono or stereo FLAC and WAV. Today, Jive Encoder turns
`LMP<nn>.flac` into an MP3 for Cloudflare R2. Jive Visualiser produces an
MP4 for PeerTube and YouTube and a PNG thumbnail.

Any of the three producers must be able to finish those files in Studio
without installing other tools or copying artwork between machines.
[Reuse Encoder and Visualiser through Statigo](decisions/004-use-statigo-for-all-media.md).
Import, preview, export and inspection must work without command-line
media tools, including bundled copies.

Suggest Linux Matters when recording names agree. A suggestion
must not unlock a profile or change an existing edit. Show the cover, thumbnail
and animated video preview before export. Keep publishing separate.

### Proposed show profile

Give all three presenters the same Linux Matters artwork, music, voice
entry points, naming, metadata and publication templates with Studio.
Unlock the profile with a PIN once per local user on each computer.
Activation prevents accidental selection. It does not protect the embedded
assets. Neither activation nor local model settings travel with an episode.
Keep the embedded templates fixed. Anyone can create, edit, export
and import their own show profiles. Projects without a profile remain
unbranded.
The [design proposal](DESIGN.md#proposed-show-profile)
distinguishes enabling a preset from protecting its contents.

Keep the show name in the podcast profile. Support a variable number of
named bumpers, visual voice entry points and colour pickers alongside
hexadecimal values. Let the producer delete a personal or imported profile
without breaking projects that use its revisions.

Enter episode details once. Keep the recording date distinct from the
intended publication time. Opening a calendar must never schedule a release.
Keep Linux Matters host, guest, sponsor, YouTube and PeerTube IDs in editable
Show Notes front matter. Use one Markdown draft, not one field per segment.
Preserve manual edits when the MP3 measurements change. Explain the source
and age of the measurements, including on handover. Locating an MP3 must not
give Studio permission to replace or delete it.

Keep Show Notes separate from the corrected transcript and timed captions.
Generate timestamps from named chapters in the finished programme. Allow
video IDs to change without rendering the episode again. See the
[publication guide](../wiki/Publication-Text.md), the
[profile guide](../wiki/Show-and-Podcast-Profiles.md) and the
[template assessment](research/delivery.md#linux-matters-show-profile).
Offer both Linux Matters bumpers in Order. Never alternate them automatically.

## A producer can finish an episode

The purpose of 0.1.0 is to put an installable candidate in the hands of
the co-hosts. Their desktop and listening checks are part of the trial,
not prerequisites for receiving it. A passing build is not producer
acceptance or approval for wider distribution.

The [desktop runtime](DESIGN.md#desktop-runtime) uses the same executable
for the editor and a separate recognition process. For 0.1.0 the Linux packages
provide Ebitengine's graphics probe through the package manager. The tarball
lists this dependency separately.

A producer should be able to cancel local transcription
without losing an edit. Downloading a model is a separate, explicit action.

Judge the next round by what another presenter can do without the
developer's help. Start from the installed application, not a development
shell. Keep the existing manual editing workflow available throughout.
Track the [workspace, profile and export review](https://linear.app/wimpress/issue/WW-1075)
in Linear. This review supersedes conflicting navigation and export
instructions in the earlier [editor changes](https://linear.app/wimpress/issue/WW-1054)
and [setup, corrections and exports](https://linear.app/wimpress/issue/WW-1058).
Record producer acceptance separately from engineering checks.

1. On a fresh machine, choose or accept a model, download it and prepare
   the processed microphones locally. No terminal, build tools or GPU
   should be necessary. Opening an existing project skips model setup.
2. Sync and bound the programme, navigate the transcript, correct a
   repeated name, review an overlap and restore an edit. Mark segments
   before assigning clips. Check a transition with and without an advert.
3. Save and reopen on a second machine with the project, recordings and
   assigned clips. Unlock Linux Matters locally or import the required user
   profile revisions. Without network access or a recognition model, finish
   the episode with the same edits, cues, chapter names and branding.
4. In **Show**, check the profile and recordings. In **Export**, enter
   the episode details and inspect the artwork, tags, chapters, preview,
   output names and destination. Produce the files together. Finish
   Show Notes and copy the video text without leaving Export. No separate
   installation of Encoder, Visualiser or the website should be necessary.

### Delivery criteria

- **Useful defaults.** Start in mono with FLAC, MP3, MP4 and the Markdown
  transcript. Include the thumbnail with MP4. Preserve explicit format and
  channel choices. The [format reference](../wiki/Formats-and-Chapters.md)
  lists the alternatives. Do not offer plain text.
- **Honest previews.** With MP4 off, play the full current audio mix with a
  display that follows the sound. With MP4 on, play the current exported video
  when possible. Distinguish a short sample, an old export and a verified file.
  See the [delivery review](research/delivery.md#inspecting-outputs-after-0ded105).
- **Portable results.** Embed chapters where players can use them. Require an
  explicit choice to embed reviewed video captions each time. Offer WebVTT,
  feed chapter JSON and timestamps for sites that need separate information.
  See the [player and upload checks](research/delivery.md#where-chapters-and-captions-go).
- **Safe files.** Keep names and status together. Let producers inspect existing
  files after restart, confirm deletion and resolve collisions before mixing.
  Never treat a recording or assigned clip as an export. The
  [export guide](../wiki/Preview-and-Export.md) covers the controls and protections.
- **Visible progress.** Choose hardware video encoding automatically with a
  software fallback. Show the active codec, device, current frame, speed, size
  and time remaining. Finish with file results. Follow the
  [export review](research/delivery.md#export-review-of-e5fe701).

Studio produces files locally. Publishing the episode and retiring the
standalone tools are separate decisions.

### Review history

Martin's [desktop review](research/guigui.md#producer-feedback-on-b334f24)
at `b334f24` identified useful text correction, not acceptance of the whole workflow.
The [production review](https://linear.app/wimpress/issue/WW-1089) after episode 98
superseded conflicting requirements from WW-1075. The desktop implemented the
fourteen production changes before the [workspace refinement](research/guigui.md#workspace-review-after-0ded105),
which now takes precedence for interactions.

See the [editing](research/guigui.md#production-edit-after-f208b6a),
[mix](research/episode-mix.md#production-review-of-the-joins) and
[delivery](research/delivery.md#export-readiness-and-the-production-reference)
checks. Keep Linux engineering results, Apple silicon checks and producer
acceptance separate.

## Open product questions

How should someone align a clap or a microphone with no timed words
when initial sync uses words only? The previous waveform command also
let a producer place Start and End in silence.

Do the new joins sound natural where Studio retains unlabelled audio?
See the [episode 98 joins](research/episode-mix.md#production-review-of-the-joins).

How much of a draft can a producer trust without a full listen? Can another
presenter finish it on modest hardware? Should Studio integrate Jive Vocals
or continue to accept prepared tracks? Local recording and a group video
call remain possibilities. Recording could belong in a separate Jive
application. None is required to edit existing tracks.
