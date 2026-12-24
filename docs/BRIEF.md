# Jive Studio design brief

Jive Studio helps a producer turn separate microphone recordings into a
finished podcast by editing the conversation as text. The transcript is
the editing surface, with audio available for every decision.

This brief records product intent, not a list of implemented features.
The [producer guide](../wiki/Home.md) describes current capabilities.
The [technical design](DESIGN.md) explains engineering constraints and choices.

## Audience and scope

Studio is for one producer editing a multi-presenter podcast, including
a team whose members take turns editing. It is an independent Go desktop
application, built to control the editing experience and product direction.
ShareCut Studio covers much of the workflow, but its multitrack workstation
and collaboration emphasis differs from ours. Maintaining its Python
application would also take us away from Go. This is a product choice, not
a finding about ShareCut's audio quality. Reuse suitable libraries without
committing to a permanent toolkit or recognition engine.
Prioritise Linux and macOS, with Windows if practical. A producer should
be able to return after a break without rebuilding a workspace,
configuring plugins or remembering settings. Aim for a fast, uncluttered
interface. Prefer one good default to another switch.

The workflow starts with recorded tracks and ends with local delivery
files and publication text. Recording, live calls, audio processing
before editing, publishing and simultaneous editing are not requirements.
An automatic first cut is a product aspiration, not a prerequisite for
manual editing.

Linux Matters is the reference show. It records as live, uses processed
microphone tracks and prepares a programme around conversations separated
by music. Producers primarily remove distractions rather than rearrange
the show. Studio must not require a particular presenter count, naming
scheme, count-in, segment structure or music arrangement. It must accept
Jive Vocals outputs without requiring the corresponding raw recordings
or a noise sample. Use one recording per presenter, from a
solo show to a group of six.

## Desktop experience

| Workspace | Producer's task |
| --- | --- |
| Show | Choose a podcast profile, check the recordings and find settings for this computer. |
| Edit | Edit the conversation in the transcript and horizontal waveforms. |
| Order | Arrange segments and adverts, name chapters, assign clips and listen to transitions. |
| Export | Enter episode details, inspect and create files, finish Show Notes and copy the Video Description. |

- Open a saved project or start a new one without setting up a profile. The
  opening screen offers both, and shows the version. Before Studio transcribes
  anything, the producer confirms the recordings, the podcast profile and the
  language. Agreed on 24 December 2026, and accepted that this adds one click.
- Give the opening screen, New project, Transcription models and Podcast
  profiles the whole window. Each is a task of its own, and small dialogues made
  them dense. See [Opening screen and New project](DESIGN.md#opening-screen-and-new-project).
- Keep one editable transcript and horizontal waveforms visible together.
  Use the familiar, fixed time scale below the transcript, without an
  alternative vertical layout or a layout switch. Selection must not move
  the document to make room for controls. Keep Mute, Cut and Save predictable.
- Keep the spoken line between 40% and 60% of the visible page where
  practical. Respect manual scrolling and text correction. Keep the caret,
  timecode and playhead together. Seeking, paging and jumping between
  segments must not start playback.
- Select across turns and speakers, or select exact time on all microphones,
  including silence. Extend the selection past either edge without losing
  its origin. Distinguish hover preview from the playhead.
- Correct repeated names in one action and undo the batch. Preserve original
  words and timing, and show which words changed. Text correction must not
  remove audio. Use familiar desktop shortcuts.
- Listen and edit in one pass. When playing, replay the affected turn and
  continue. When paused, stay paused. Allow independent review and restoration
  without losing the producer's place. Ignoring a suggestion keeps the sound.
  Show removed words without drawing audio that no longer plays.

## What a good edit sounds like

The presenters should sound like themselves, talking to one another.
Remove distractions without changing meaning, comic timing or the
character of the conversation. Shortening an episode is not a measure
of success.

| Situation | Intended behaviour |
| --- | --- |
| The transcript misspells a name | Correct text without changing the recording. |
| A presenter abandons a sentence and starts again | Cut the false start across the conversation, keeping all tracks in sync. |
| One presenter coughs while another speaks | Mute only the cough on that microphone without removing time. |
| Two or more people speak at once | Show coincident words. Let the producer mute one voice without cutting the others. Preserve laughter and natural responses. |
| An unusually long pause interrupts the flow | Shorten it in context, preserving deliberate pauses and music. |
| A cut word had a pause on each side | Leave one natural pause, not both. Never remove another voice to do it. |
| A presenter breathes | Normally keep the breath. Reduce only an intrusive breath when the result sounds natural. |

Retain fillers, repetitions and abandoned starts in the transcript.
Show short replies such as "yeah" and "mm-hmm" as words.
Aim to show laughs, coughs, claps, overlaps and long pauses with their
duration. Studio shows a longer sound without words, but does not say what it is.
Identifying a sound does not mean it should be removed.

Calculate silence thresholds from the programme, not a fixed decibel
setting for the producer to adjust. A quiet recording must get the same
suggestions as a loud one. Judge whether a pause interrupts the
conversation separately from how much quiet to leave. Do not apply a
universal duration.

A cut removes the selected time on every microphone. If other timed
speech would disappear, identify it and require confirmation. Never
silently turn a cut into a mute. Timed words do not identify every
reply. Let the producer hear the original as well as the result.

## Local transcription

Agreed on 24 December 2026: transcribe every language that the models support,
not only English. Studio is for podcast producers anywhere, and some of the
first people waiting for it do not record in English. Both models support
Arabic, Chinese (Mandarin), Dutch, English, French, German, Greek, Italian,
Japanese, Korean, Polish, Portuguese, Spanish and Vietnamese. The transcript,
edits, captions and exports must work in each of them, not only the
recognition. Studio's own interface follows the same list, as
[Interface language](#interface-language) describes.

Transcribe on this computer, with the processor or a GPU where it helps. Do not require a hosted service or a powerful GPU. Opening a prepared
project must not require recognition or access to the internet.

Offer the [curated model catalogue](DESIGN.md#local-transcription-and-timing)
with one recommended download, without requiring an initial model choice.
Describe the models with the publisher's own facts, and say plainly that Nano
is less accurate. Compare accuracy, speed and download size side by side, and
show the supported languages with flags and names. Mark the language of new
projects among them. Let the producer select, explicitly download and
remove models without a terminal. Fetch weights from their publishers
and identify any conversion source. Cancel transcription without losing
edits. Keep model settings local.

Keep the source transcript and timing. Accurate wording matters for
search and captions, but the test for an edit is what the producer hears.
Never hide apparently duplicated speech automatically. Keep the recording
accessible when timing is unknown.

## Interface language

Agreed on 24 December 2026: show Studio in every language that it can
transcribe, which is the 13 languages above without Arabic. A producer who
does not read English must be able to finish an episode. Translate the
application only. The producer guide, this brief and the other documents stay
in English. All 13 are built. The 12 translations are machine translations that
no speaker has reviewed, and Studio marks each one as a draft. Chinese is
Simplified Chinese and Portuguese is Brazilian. A desktop in another form of
these two languages gets the form that Studio has.

"The same in every language" means the same features. It does not promise the
same accuracy, because the models are better in some languages than in others.

Martin asked for this plan to be built on 24 December 2026, and accepted the
result that day. The wording still needs a speaker of each language. Keep three
languages apart, because a German producer can edit an English podcast for a
client:

- **Interface:** belongs to the person at this computer. It follows the desktop
  until the producer chooses another language on the opening screen or in Help.
  A change applies at once and keeps unsaved edits. The list shows each language
  by its own name, so that a producer finds it in any interface language. Do not
  store the choice in a `.jive` file or a podcast profile, because both go to
  other people.
- **Speech:** belongs to the project. New project asks for it, as now. The
  profile can hold the usual language of the show, and New project then selects
  it first. Without one, New project selects the language of the last project.
- **Published text:** belongs to the show. The templates in the profile set it,
  as now. The interface language must never change an exported file.

Use Brazilian Portuguese and Simplified Chinese, because most readers of those
two languages use them. Show English for a text that has no translation.

Magic Edit cuts what the word lists mark, so a wrong word in a list damages an
episode. A speaker who checks one complete episode is worth more than a longer
list.

Agreed on 24 December 2026: release machine translations before a speaker has
reviewed them. All 13 languages then arrive together, and producers can report
the mistakes. Mark such a language as a draft until a speaker has reviewed it in
the application. The [technical plan](DESIGN.md#interface-languages) has the
tools and the order of work.

## Manual editing and an automatic first cut

Preparation does not grant permission to edit. A producer must be able
to finish a manual edit without accepting automatic cuts. Preserve the
source recordings. Restoring one change after reopening must leave
later decisions intact.

**Magic Edit** is the first step towards an automatic first cut. The producer
presses one button to cut fillers and repeats and shorten pauses, then listens
through and restores whatever harms the cadence. It never runs by itself or
reverses a Restore. A complete first cut remains a proposal. The aim is a
playable edit rather than a queue of suggestions. Keep uncertain speech, explain
each edit and let the producer check exceptions, review every change or listen
throughout.

For a typical 35-minute Linux Matters episode, the target is a near-final cut in
under ten minutes of active work, including review, missed edits and
repairs. Measure unattended processing separately. This is a target,
not a demonstrated result.

## Align the recordings and mark what to keep

Align the same sound at its own position on each recording. Suggest a
cue when the word and the sound agree. Moving one microphone's cue
must not move the others. Until every track has a cue, identify the
missing cues rather than inferring shared pauses or interruptions.

Start and End bound speech across all tracks. Allow a little quiet
around the chosen turn. Unset boundaries use the recording edges.
Preserve exact points in existing edits. Excluding the count-in must
not disturb sync. Reopening restores alignment, bounds, edits and analysis.

## Running order and transcript folds

Mark the structure before assigning audio. Use turn timecodes to set
Start and End, start a segment or mark an ad break with a context menu.
Keep left-click for seeking. Start opens Segment 1. Use thin transcript
dividers and number segments and ad breaks independently in programme order.

In Order, assign an intro, bumpers and an outro through reusable Clips.
Preserve inherited assignments, individual exceptions and the option to
return to an inherited clip. An advert plays in full and does not start
another segment. When markers share a point, play the advert before the
sting. Detaching a clip preserves its marker. Shows without music or adverts
need no clip setup and can still use segments.

For a new join, start the bumper at the end of the outgoing segment or
its shared advert without requiring a manual gap cut. Preserve uncertain
sounds for listening review and make the join reversible. Keep existing
mixes unchanged unless the producer opts in.

Start the next voice at the clip end by default. Warn about automatic
entries in Export without blocking it. Confirming an entry at clip end
changes only the warning. Allow earlier speech starts on two waveforms
and playback of the whole clip with both sides of the join. Show closing
speech against the outro. Keep the outgoing gap separate from incoming
voice entry. Reuse music cues between episodes. Earlier cuts must not
disturb the relationship between speech and music.

Collapse the preamble, excluded ending and cuts across all microphones
when opening or reopening a project. Let the producer expand or collapse
each passage and retain those choices when switching workspaces. Show
the reason for the fold and its duration. Expanding a passage reveals
the text without restoring audio or suggestions for excluded speech.
Keep Sync available and let the producer review and restore the outer
cut before showing the smaller edits it covers. Never fold retained
speech or lose the producer's place.

## One project file

Agreed on 23 December 2026. The [design](DESIGN.md#one-project-file)
holds the technical plan.

Save one `.jive` file, and share that same file. It holds the recordings,
assigned clips, podcast profile, transcript, edits and episode details, so
another producer can open it and finish the episode without gathering or
importing anything else. Do not add a second file type for sharing.

Leave the producer's original recordings untouched. Accept a larger file and
a second copy of the audio in return. One producer edits at a time. Merging
two edited copies is out of scope.

When Studio includes Jive Vocals, the producer drops in source recordings
and the project keeps only the processed audio. The producer keeps the
originals, because changing the processing later needs them.

## Podcast profiles

Profiles share the show name, usual spoken language, branding, music, voice entry
points, naming, metadata and publication templates across producers and episodes. Projects without
a profile remain unbranded.

Name presenters from what differs between the recording filenames, and let
the producer rename them. A new project starts with the
profile that the producer chose last on that computer, and shows that choice
beside **No profile** and **New** before it starts. Model settings do
not travel with a project.

Studio is a general tool and includes no show's branding, music or rules.
Linux Matters uses an exported profile, as any other show does. Co-hosts
import the same file to share its template.

Let producers create, edit, export and import their own profiles, with
named bumpers, visual voice entry points and colour pickers alongside hex
values. Deleting a profile must not break projects that use it.
Offer every bumper in the profile without alternating them automatically.

Agreed on 23 December 2026: list each profile once, at its latest version,
and never show revision codes. Set the version from the date and time of the
last change. Each project keeps its own copy of the profile, so changing or
deleting an installed profile cannot affect an episode. See
[simpler profiles](DESIGN.md#simpler-profiles).

## Delivery

Enter episode details once. Keep recording date distinct from intended
publication time. Opening a calendar must not schedule a release.
Keep Show Notes as one editable Markdown draft, separate from corrected
transcript and timed captions. Let a template include host, guest,
sponsor, YouTube and PeerTube IDs in editable front matter. Generate
timestamps from named chapters in the finished programme. Changing video
IDs must not require another render.

Preserve manual Show Notes edits when MP3 measurements change. Identify
their source and age, including on handover. Locating an MP3 must not
authorise replacement or deletion.

- Default to mono, FLAC, MP3, MP4 and Markdown transcript. Include a
  thumbnail with MP4. Offer mono or stereo FLAC and WAV. Preserve
  explicit format and channel choices. Do not offer plain text.
- Show cover, thumbnail and animated video preview. With MP4 off, play
  the full current mix with a display that follows the audio. With MP4
  on, play the current exported video where possible. Distinguish a
  preview of the joins, an old export and a verified file. Without a current
  video, the preview plays every join: the intro, the start of each later segment and
  the outro. The joins are what a producer needs to check before a long export.
- Embed chapters where players support them. Require an explicit choice
  to embed reviewed captions in each video export. Offer WebVTT, feed
  chapter JSON and timestamps for sites that need separate information.
- Keep output names and status together. Explain genuine blockers beside
  the export action and give a direct route to resolve them. Resolve
  collisions before mixing, inspect prior exports after reopening and confirm
  deletion. Never treat recordings or assigned clips as output files.
- Choose hardware video encoding automatically with a software fallback.
  Show the active codec and device, frame, speed, size and estimated time
  remaining. Finish with the file results.

Import, preview, export and inspection must work without command-line
media tools or separate installations of Encoder or Visualiser. Publishing
and retiring the standalone tools are separate decisions. Keep Encoder and
Visualiser available until the cross-platform comparison and an independent
producer handover succeed.

## A producer can finish an episode

The purpose of 0.1.0 is to put an installable candidate in the hands of
the co-hosts. Their desktop and listening checks are part of the trial,
not prerequisites for receiving it.

Judge the workflow by what a producer can do without developer help.
Start with the installed application, not a development shell.

1. On a fresh machine, accept or choose a model, download it and prepare
   processed microphones locally without a terminal, build tools or GPU.
   Cancel and retry preparation without losing a saved edit.
2. Sync and bound the programme, correct a repeated name, select
   overlapping speech, mute one voice, listen and restore the edit without
   losing place. Mark segments before assigning clips. Check a transition
   with and without an advert.
3. Save, then reopen on a second machine with only the `.jive` file. With no
   network or recognition model, finish the episode with the same edits, cues,
   chapter names and branding.
4. Check the profile and recordings in Show. In Export, enter episode
   details, inspect artwork, tags, chapters, preview, output names and
   destination. Produce the files together, finish Show Notes and copy
   video text without leaving Export.

Compare editing tasks at 940 × 560, 1150 × 760 and 1640 × 940 using the
same prepared material and starting state before and after a change.
Keep engineering verification, platform interaction checks and producer
listening and desktop acceptance separate. A passing build is not
producer acceptance or permission for wider distribution.

## Open product questions

- Which language should be tested first with a complete episode from a
  producer who speaks it?
- Who can review the interface and the word lists in each of the other 12
  languages?
- How should a producer align a clap or a recording without timed words?
  How should they place Start and End within silence?
- Do joins sound natural when the editor preserves unlabelled audio?
- Does a producer want laughter named in the transcript, and is that worth
  another model?
- How much of an automatic draft can a producer trust without listening
  throughout? Can another presenter finish it on modest hardware?
- Should Studio integrate Jive Vocals or continue to accept prepared
  tracks? Would local recording and group calls belong in a separate
  application? Is drift correction necessary when real recordings show
  evidence of drift?
