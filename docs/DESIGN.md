# Jive Studio design

This initial assessment is a proposal for discussion, not a specification.
Read the [current design brief](BRIEF.md) for the editing principles, reference
workflow and research questions that emerged from later conversations.

## Desktop interface proposal

Try one readable transcript with playback controls and a slim episode overview.
Borrow the link between text, audio and position from Ducking, not its full set
of panels. Compare horizontal tracks below the transcript with vertical
tracks beside it. Both layouts always show the waveforms. Switching layouts
must preserve the selection, playhead and edits.

Use [Guigui](https://github.com/guigui-gui/guigui) widgets wherever they meet
the need. Compose existing widgets before writing a custom one. If a gap
affects other applications too, isolate it in a small example for upstream
discussion. Keep podcast-specific behaviour, such as mapping words to audio,
in Studio. Use custom Ebitengine drawing only where the toolkit falls short.

### First experiment: edit one exchange

Run `just prototype` to try the [current layouts and review tasks](research/guigui.md).
The experiment has its own Go module. It does not change the release command.

The first experiment used a selectable Guigui text widget for each turn.
[Guigui's text widget](https://github.com/guigui-gui/guigui/blob/215086d5f85d4009b06eb56e2cabe472096319ac/basicwidget/text.go#L575-L617)
distinguishes a click on a marked range from a drag to select text. Those
click targets stop working when the text is directly editable. The
[first review](research/guigui.md#first-review) found that clicking to play
and using a separate correction field got in the way of editing.

### Second experiment: edit across speakers

Use one editable Guigui document. Keep names, times and audio actions in
the margins, outside the editable text. Mouse and keyboard selections can
cross speaker turns. In the synthetic example, typing, Backspace and
Delete change only the text.
Keep Space for typing and use Ctrl+Enter or Command+Enter for playback.

Keep word times in source samples. Map the changing text back to these
times rather than moving the audio to match a correction. Store cuts and
mutes separately. A cut removes time across all tracks. A mute affects
one microphone without removing time. Draw the waveforms from the edited
tracks, not the original recordings.

A marker previews the passage in context. Offer **Cut** or **Mute** for
a suggestion. The toolbar offers the same audio edits for unmarked
selections.

After an edit, show **Restore** beside the marker. Restore acts on that
edit alone, even if Studio made it before the editor opened the first cut.
Undo and redo follow a single history of both text and audio changes.

### Third experiment: select a pause

In the [second review](research/guigui.md#second-review), the editor tried
to select silence in the waveform. Test the same gesture in both layouts.
Keep the exact time range when highlighting words that overlap it. Do not
round a drag out to whole words. In a gap, place the caret between the
surrounding words and show the playhead within the gap.

Show an unusually long pause as a quiet divider with its duration, not
as editable text. Selecting the divider selects the gap on every track.
Preview the join in context. Offer **Shorten**, then **Restore**
after shortening. Remove time from the middle, not from the edges of speech.

Find candidate pauses where no presenter speaks in the edited mix. Compare
gaps between turns with other handovers in the episode, and gaps within a
turn with that speaker's usual pauses. Check for music, laughter and other
audible events before suggesting a change. A gap in word timings alone is
not evidence of silence. Leave uncertain cases for review.

The [experiment](research/guigui.md#third-experiment) tests gaps between
turns on synthetic tracks. It shows the timecode and selection duration
beside the waveforms. The transport jumps to the episode start and the
start of each audible turn. It skips muted and cut contributions.

### Third experiment: correct text and edit overlapping speech

Keep copy, but do not accept pasted text. Allow corrections within
an existing utterance, including missing words and changes to word breaks.
Do not let typing create a new turn in a pause. In this text correction
experiment, Backspace and Delete correct text only, even during an overlap.

Start with an audible two-way interruption and a staggered three-way
exchange. Mark only the words that coincide with another audible voice.
Use an amber underline and a shared bracket in the margin. Keep speaker
colours and reserve the selection highlight for the editor's own selection.

When the editor selects one voice during an overlap, offer **Mute Tom**
and show which other voices remain audible. Keep **Cut audio** distinct.
Before removing time across tracks, show all affected words. If the cut
would remove unselected speech, require an explicit **Cut all voices**
action. Never silently change a cut into a mute. Test whether the editor
can predict the result before playing it, then restore one voice alone.

### Fourth experiment: finding the current turn

The [third review](research/guigui.md#third-review) found that the caret
alone was hard to follow. Highlight the current timecode even when paused.
During an overlap, mark the turn the editor navigated to. Keep the amber
underlines for simultaneous speech.

The fourth experiment moved the playhead to the start of a turn but left
the caret alone if it was already in that turn. The fifth experiment
replaces this exception. Leave the clicked row under the pointer. For
Previous and Next, centre the destination within the available scroll
range. Do not centre the transcript again on every word during playback.

On hover, draw a faint parallel line across the tracks at the pointer.
Keep the actual playhead solid. Hover must not change playback or selection.

Leaving a suggestion alone preserves the audio. The fourth experiment
removes **Keep** because there is no review queue that needs a separate
dismissal. **Cut**, **Mute** and **Shorten** each change to **Restore**
in the same place.

### Fifth experiment: follow the playhead and listen back

The [fourth review](research/guigui.md#fourth-review) found that the
highlighted timecode identifies the turn but not the insertion point.
Clicking any timecode now moves both positions to the start of the turn
without playing. During playback the caret follows the current word or
pause unless the editor has selected text or time. Keep the insertion
point visible when playback stops.

Each marker has one **Play** control that changes to **Pause** during
the preview. Play the current mix from just before the edit to just
after it, then stop. Choose [preview boundaries](research/guigui.md#fifth-experiment)
on the edited clock so a long cut does not use up the listening time.
Pause and resume within that range. After the preview ends, pressing
**Play** on the marker repeats the passage. This tests whether the editor
can check a join without a separate rewind button.

### Waveforms after an edit

Keep both waveform layouts on the edited clock. A mute leaves time in
place, so a faint source waveform would fit, but it would look like quiet
speech. A cut removes time. Drawing the removed samples in place would
either leave a false gap or cover the audio that moved into it.

Use the transcript to show what changed and the waveforms to show what
will play. If a join proves hard to find, test a thin mark at the join
when the editor points at the corresponding transcript marker.

### Lessons from existing editors

Use the [prior-art checks](research/prior-art.md#checks-for-jive-studio)
to evaluate Jive Studio. Three cases deserve particular attention:

- **Check the final interval.** When a cut moves to a quieter point,
  check the adjusted interval on every microphone. Do not rely on the
  transcript to rule out a quiet reply. If another presenter speaks,
  preview a mute on the intended track rather than cutting time.
- **Restore one decision.** Keep adjacent cuts and overlapping mutes
  distinct even when they play as one continuous edit. Restoring one
  mute must not expose sound still covered by another.
- **Keep the music cue.** Attach the voice entry in a pre-ducked sting
  to the next spoken passage. After an earlier cut, verify the overlap
  in the exported mix. If the edit removes the cue itself, flag the
  transition for review.

These are [design proposals to test](research/prior-art.md#editing-methods-to-test),
not a change to the synthetic prototype.

### Review a real conversation before editing

Run `just review` to open the [read-only episode 98 trial](research/marker-placement.md).
Use the same Guigui layouts and transport as the synthetic example.
Load the saved transcript and candidates without running a recogniser.
Keep the original word times on each microphone. Add its delay once to
place words, playback and waveforms on the episode clock. Keep marker
ranges separate from the longer passages that play around them.

For this recording, match the spoken count-in against a rise in sound
on each microphone. Withhold shared markers if those checks fail.
Check the sound on every microphone before marking a pause. Look for
simultaneous words and sound on separate microphones before marking
an overlap. A candidate identifies where to listen, not whom to mute.
This trial does not require other programmes to use a count-in.

Run `just episode` to try the [prepared review](research/prepared-review.md)
on the same recordings. Run `just studio` to drop in another set.
Keep the transcript, sound measurements and producer's choices separate.
Save each change to sync, Start, End or cuts without changing the transcript.
Build the mix, waveform and markers from the same offsets each time.
For a possible restart, store both ranges. Let the producer play either
attempt with context, without selecting the intervening speech.

### Cut a passage in a prepared episode

Typing corrects one timed word without changing its source time or audio.
Delete acts on a selection, not a caret. Use the earliest start and latest end of the selected words,
including intervening silence. If an unselected audible word overlaps that range,
require **Cut all voices**. A waveform selection already includes every
microphone. Neither gesture means mute the highlighted microphone.

The check uses timed words, not proof that no other voice is present.
In the [cut safety trial](research/cut-safety.md), comparing levels
rejected a quieter copy but also missed quiet replies. Both sound
checks exceeded the confirmation limit on episode 98. Keep them out
of Delete. Assess missed replies separately from misplaced word edges.

Save each cut separately as a half-open range of 22,050 Hz playback
frames relative to sync. Derive playback,
waveforms, seeking and preview from the same retained intervals. Keep the
transcript on the source clock and cross out the removed words. Restore
one passage by removing its cut, not by rolling back subsequent changes.

The [desktop trial](research/episode-export.md) uses the same range for
a single-microphone mute, but keeps the time. Preview a restart before
choosing which attempt to cut. On an overlap, name the microphone that
the action will mute. Save the original words, corrections, sound levels,
sync points, bounds and decisions in a `.jive` project. Store relative
recording paths and check their contents before reuse.

At a jump between retained samples, apply the same [11-frame ramp](research/passage-joins.md)
on each microphone. Use only retained audio. Do not move an edge, shorten
the programme further or fade the start or end of the recording. A mute
does not start or end a ramp. If only a few frames remain between two
cuts, use the nearer ramp rather than multiplying both gains. Show the
resulting peaks, including partial blocks at the edges of a waveform bar.

### Proposed first proof of concept: edit a real conversation

Keep the synthetic example for quick interaction checks. Use the current
Guigui layouts to try the [first practical experiment](#the-first-practical-experiment)
on five to ten minutes of a real episode. The next question is whether
the edits sound right, not whether we can draw the controls.

Start with the three complete Jive Vocals outputs for episode 98 so the
count-in is available. These are the only audio inputs for the trial.
Use [manual sync points and programme boundaries](#sync-points-and-programme-boundaries).
Keep the checked count-in suggestion where available. Leave the choice
of programme boundaries to the producer.
Use the boundaries to isolate five to ten minutes for the editing trial.
Keep the source recordings and edit decisions separate. Use the same
decisions for preview and FLAC export. Reopen the edit without repeating
transcription, restore one change and check the others still play as intended.

Compare ten edits with a manual reference. Count joins that need repair,
lost speech and changes to the wrong voice. Record active editing time
separately from preparation. If a join fails, repeat it with checked word
times to distinguish transcription errors from poor audio boundaries.
Then test a whole episode before judging the editing time target.

### Choosing the audio tools

The [Statigo trials](research/statigo-audio.md) led to embedded
`ffmpeg-statigo` for decoding and lossless export. The
[converter comparison](research/resampler.md) favours standalone SoXR
for analysis, playback and mixed rates. Render from the recordings,
not the preview. Use the highest input rate and convert each absolute
boundary once. Use one plan for cuts, mutes and ramps in preview and
export. The [episode export results](research/episode-export.md) cover
Linux x86-64. macOS packaging and playback still need testing.

### Comparing local transcription models

The [transcription study](research/transcription.md) led to a
[comparison of three models](research/transcription-trial.md). The
[experiment](goals/transcription.md) uses one Go entry point,
`Engine.Transcribe`, for both the development command and the editor's
count-in check. CrispASR runs both model families. The caller changes
the weights, not the code. This does not commit Studio to that runtime.

Keep three things distinct:

- **Model catalogue.** Record what to download, its source, revision,
  licence, size and advertised languages. A different set of weights
  need not mean a new Go implementation.
- **Runtime.** Adapt each inference tool to return the same word and
  timing data. One runtime can run several models. Record which device
  actually ran inference, including any fallback to the CPU.
- **Evidence.** Compare English speech on the same recordings. Report
  recognition, word timing and resource use separately. A fast model
  that drops hesitations can cost the editor more time.

In the [listening pilot](research/transcription-accuracy-trial.md), all
three models recognised the same phrase. One started it too early and
another ended it too late. Check both ends of the selected audio.
Deleting apparently invented words could remove a snigger and leave
the speech the editor meant to cut.

The [context trial](research/transcription-accuracy-trial.md#context-trial)
recovered one misplaced phrase by changing the surrounding audio. The
same treatment lost a short contribution elsewhere. Keep the full-track
pass and test a retry only for suspect timings. Compare the words as
well as their positions before accepting a replacement. The [accuracy
review](research/transcription-accuracy.md) describes the runtime's
existing retries and why a detector tuned for representative speech
in Vocals need not find every interjection.

The [acoustic verification review](research/acoustic-verification.md)
led to a [fixed-text comparison](research/word-alignment.md) using
CrispASR and English wav2vec2. Two spellings of the same sound gave
identical times on the count-in. The aligner also placed a displaced
phrase inside the listener's interval, but gave some repeated words
only 20 ms each. Keep the original times for now. Use disagreements to
find passages to check. Neither a second estimate nor agreement between
models proves a cut is safe.

The [independent timing benchmark](research/prepared-benchmark.md)
scored both edges even for a misspelt word. Nano led on the first
comparison and 2B on the replication. The [second passes](research/prepared-variants.md)
did not improve both edges consistently. Keep the full 2B pass for
this experiment. Do not suppress a quieter duplicate automatically.
The same rule also removed a genuine contribution during overlap.

### What belongs in the transcript

Show one transcript regardless of the model. Preserve what was said
without a switch between clean and verbatim text.

Transcribe each track locally and keep word times relative to its source.
Use the track to identify the presenter. Map the times onto the shared
clock after alignment. Keep overlapping contributions separate. A spelling
correction must not change audio timing.

Preserve the recogniser's word times as evidence, not as permission to
cut. Even a pair of valid times can span a long quiet interval. If
alignment fails, keep the words with unknown times. Do not estimate an
end from the next word or replace a missing time with zero.

The [event comparison](research/prepared-events.md) recovered more
labelled sounds at the cost of many more prompts. Keep untyped sounds
out of the review queue until we can show which ones need attention.

Keep sound markers separate from editable words. A laugh can overlap a
word and a cough can overlap a different presenter. A detector can suggest
where to listen without knowing exactly where to cut. If speech has no
reliable word times, keep the audio accessible from the waveform.

Find pauses across the aligned conversation, not between words on one
microphone. Check for speech and other sounds before offering **Shorten**.
In particular, a gap in recognition is not evidence of silence. Preserve
the pause if there is doubt.

### Sync points and programme boundaries

**Set sync point** acts on one recording. In the transcript, use the
start of the selected word on that presenter's track. On the waveform,
use the exact point on the chosen track, even without a transcript.
Show the same mark in both views so the editor can refine a word time
by ear or mark a clap that has no text. Highlight the selected microphone.
Drag its blue handle to replace just that point. Show two seconds around
Sync in the paused horizontal view. For new spoken cues, try the
[rise into the vowel](research/sync-refinement.md). Never recalculate
saved points on opening.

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

**Set start** and **Set end** act on the whole conversation. From text,
allow up to 100 ms before the first word or 200 ms after the last.
Stop at a timed word, a missing measurement or a 10 ms block at or above
-50 dBFS on any microphone. From a waveform, use the playhead or selection
edge without adding time, even in silence. Leave an
unset boundary at the corresponding edge of the recordings. Let the editor
move or clear either boundary without changing the other.

Apply these bounds to the aligned presenter tracks for playback and
export. Keep the excluded audio and its sync points in the project.
An intro can start before the first retained word and an outro can
continue after the last one. Neither should be trimmed with the speech.

Check the result by listening to the count-in together, setting Start
after the chat and reopening the project. Verify that the count-in stays
out of the export and that moving Start back reveals the same alignment.

One sync point per track corrects different start times. Linux Matters
has not encountered clock drift. Defer drift detection and correction
unless a real recording demonstrates the problem.

### A reversible first cut

The [export trial](research/episode-export.md) proved that a specified
edit can survive reopening and render exactly. It did not test whether
Studio should choose that edit. The [first-cut trial](research/first-cut.md)
tested the [proposal](proposals/first-cut.md) on separate projects. Store
ordinary cuts in the draft, not a rule to run on open. This lets the
existing playback, Restore and export paths honour a producer's changes.

Check sync before generating a draft. A cut that fits an isolated filler
can leave part of it behind if its speaker's cue moves. Check all microphones
even in a gap between words. Do not mute unexplained sounds automatically.
The detector frequently selected speech, laughter and breaths.

The [historical study](research/historical-edits.md) matched each microphone
to the release before reading Studio's decisions. Measure the time between
the same sounds, not the position of a splice in silence. Only pause
shortening passed the [proposed checks](proposals/historical-edits.md).
The method missed too many known speech cuts to score them. A missing
voice does not prove a mute. Keep both classes out of the comparison.

Test automatic silence shortening separately from removing a hesitation.
The [silence trial](research/silence-truncation.md) found that a locally
calculated threshold protected quiet fragments in a controlled test but
could cut an intro fade. Exclude known music from the estimate and from
cuts. Find gaps in the edited mix, then check every audible microphone
and timed word before removing any shared time. Without a reliable
background estimate, leave the audio alone. The estimator is still open.

The [adaptive pause trial](research/adaptive-pauses.md) protected sounds
that cancelled in the mix. The same microphone checks rejected 15 of
16 proposed cuts in long gaps with artificially amplified backgrounds.
Some breaths passed as silence on separate Map Task recordings.
Neither result justifies another noise removal stage.

On [unmodified Jive Vocals outputs](research/processed-pauses.md),
one calculated threshold per programme found quiet audio at all
102 historical gap midpoints. Using a fixed duration would also
shorten many pauses that the releases kept. Start with the simple
mix check. Flag microphone disagreements for listening rather than
assuming they identify speech.

The [timing study](research/conversational-timing.md) found that two
groups, handovers and pauses within a turn, predicted usual timing
better than one. More detailed presenter and punctuation rules added
no consistent benefit. At equal review counts, unusual pauses did
not identify more historical reductions than the longest gaps. Compare
the cases where these rules disagree by ear. Test which gaps to
shorten separately from how much time to leave.

For manual cuts, compare the aligned sources with the edit before
truncation. A producer would still need to identify which cuts removed
hesitations.

Do not relax the sound check at the edges of a word gap. The trial added
two cuts but no full match. Check cue sensitivity before acting on a gap.
On episode 89, moving one microphone by 90 ms changed a decision from
shorten to keep. Test shorter acoustic gaps separately from missing words
and speech that the recogniser timed incorrectly.

### Music and delivery experiments

The [episode mix trial](research/episode-mix.md) tests the
[proposal](proposals/episode-mix.md) in both desktop layouts. Start and
End still bound speech. The [shared arrangement](../internal/render/music.go)
maps the retained voices and music to output frames. The mix clock includes
the intro, inserted time at breaks and the full outro. The source clock
stops during inserted time. One extra waveform shows music without
adding a microphone to sync, transcription or automatic editing.

Save breaks relative to sync and voice cues in the clip's original frames.
Keep the original word index for breaks set in the transcript. If a cut,
mute or sync change invalidates a break, keep it for repair and stop export.
Reuse the previous project's roles, not a live link to its decisions.

Average stereo presenters for speech, but preserve both music channels
until the producer chooses a layout. Start in mono unless a placed clip
is stereo. Preview that choice and render the master from the original
recordings. Compare the generated examples with the show's real music
before relying on the suggested voice entry.

For delivery, give Jive Encoder and Jive Visualiser the same finished
master, artwork and metadata. Use their MP3, MP4 and PNG outputs as
references. Compare integrating those tools with reimplementing the
required behaviour in Studio. Check metadata, duration, picture and sound
sync, packaging on Linux and macOS, and the cost of maintaining two
implementations. Do not make either project a dependency yet.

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
