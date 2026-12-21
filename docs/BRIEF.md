# Jive Studio design brief

Jive Studio helps one producer turn separate microphone recordings into a
finished podcast by editing the conversation as text. **The transcript is
the editing surface**, whether the producer starts with the whole recording
or reviews an automatic first cut.

This brief records what we want, not what has shipped. See the [README](../README.md)
for current capabilities and the [design](DESIGN.md) for how Studio works.
Where intent and implementation differ, keep the distinction visible.

## Desktop experience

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

- **Keep the conversation in view.** Use one editable document and a small,
  stable toolbar. Always show waveforms below the transcript in Transcript
  view or beside it in Vertical. Preserve the selection, position and edits
  when switching. Selecting words must not shift the document to fit controls.
  Keep Mute and Cut visible. Put project setup, Running order and export under the
  project title, with a clear route back to the conversation.
- **Navigate without playing.** A click places the caret and playhead.
  A timecode click moves both to the start of that turn. Highlight the
  current timecode even when paused. Centre the previous or next audible
  turn where space allows. Keep the insertion point visible without focus.
- **Edit in place.** After a manual cut or mute, leave the caret at the
  start of the edited passage. Keep the transcript in place through
  Restore, Undo and Redo. During playback, scroll only when needed to
  keep the current turn visible.
- **Select text or time.** Select across lines and speakers. A waveform
  drag selects the exact time on all microphones, including silence.
  Highlight the corresponding words. Show which microphone a click targets
  for sync. Hover shows a faint playhead without moving the real one.
- **Correct what was said.** Type in place without altering audio. Allow
  copying out, not pasting or inventing speech. Follow Common User Access
  (CUA) and VS Code conventions, not Vim bindings.
- **Listen and edit in one pass.** Put Play beside each suggestion. During
  playback, applying or restoring a marker edit replays the affected turn
  and continues through the episode. An edit while paused stays paused.
  Show Review and Restore together after an edit. Review plays the edited
  turn once, or the transition across a removed turn or shortened pause.
  Ignoring a suggestion keeps the audio. Show removed words in the
  transcript, not a ghost waveform where the sound used to be.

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

For an interruption such as a phone call, select across turns and press
<kbd>Delete</kbd> or <kbd>Ctrl</kbd>+<kbd>K</kbd>. Cut that exact span on
every microphone. If other timed speech would also disappear, show which
words and require **Cut all voices**. Use <kbd>Ctrl</kbd>+<kbd>L</kbd> to
mute a single microphone without removing time. On macOS, use <kbd>Command</kbd>
in place of <kbd>Ctrl</kbd>. Never silently turn a cut into a mute. An
untranscribed reply can escape the warning, so keep the original available
to hear.

## Local transcription

Start with English and local CPU inference. Use a GPU where it helps.
The producer should not need a hosted service, a powerful GPU or a model
choice to get started. A prepared project should travel to another editor
without repeating recognition.

If we offer a small model catalogue, recommend a default. Fetch weights
from their publishers. As in Handy, distinguish advertised languages from
tested ones and explain accuracy and speed on relevant hardware.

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
when the word and sound agree. Allow a word start or an exact waveform
point, such as a clap. Moving one microphone's cue must not move the others.
Until all tracks have a cue, do not infer shared pauses or interruptions.

Start and End bound speech across all tracks. Allow a little quiet around
a selected word and respect exact waveform points, even in silence. Keep
unset boundaries at the recording edges. Show thin breaks for sync and
programme bounds. Offer setup from those labels and point commands on the
transcript and waveforms. Excluding the count-in must not disturb sync.
Reopening should restore alignment, bounds, edits and analysis.

## Running order and transcript folds

Mark the structure of the conversation first. Attach audio afterwards.
Right-click a turn timecode to set Start or End, start a new segment or
mark an ad break. Keep left-click for seeking. Start opens Segment 1.
Show thin dividers in the transcript. Number segments and ad breaks
independently in programme order, even when the producer works backwards.

Use **Running order** in the project menu to manage the marked programme.
Assign an intro, a reusable sting and an outro without repeating the
assignment at every segment. Allow a different sting at one transition.
An ad break has its own recording, plays in full and does not start a
new segment. When both markers share a point, play the advert first,
then the sting. Bring in speech at the sting's voice entry.
Detaching a clip keeps the marker. Shows without adverts need no advert
setup. A show without music can still use segments.

Let the producer fold a long preamble, an excluded ending or an
interruption cut across all microphones. Leave the choice to the producer.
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
MP4 for PeerTube and YouTube and a PNG thumbnail. Producing those files
together is desirable. Publishing is separate.

## Open product questions

How much of a draft can a producer trust without a full listen? Can another
presenter finish it on modest hardware? Should Studio integrate Jive Vocals
or continue to accept prepared tracks? Captions timed to the final mix,
local recording and a group video call remain possibilities. Recording
could belong in a separate Jive application. None is required to edit
existing tracks.
