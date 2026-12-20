# Jive Studio design brief

Jive Studio is a transcript-based audio editor for multi-presenter podcasts.
The editor can start with the original conversation or ask Studio to produce
a first cut. **The transcript is the editing surface in both cases.**

This is the current direction from the design conversations, not a list of
implemented features. The [initial assessment](DESIGN.md) preserves the original
ideas, references and alternatives. Where the two differ, use this brief.

## Desktop experience

Build [an independent Go application](decisions/001-build-jive-studio.md).
Design for one producer editing a conversation. Keep waveforms visible
but give the transcript the most space and attention. Collaborative
editing is not a goal.

Prioritise Linux and macOS. Support Windows
if practical. [Guigui on Ebitengine](DESIGN.md#desktop-interface-proposal) is
the first option to try, not a settled choice.

Use Zed as a reference for responsiveness and visual restraint. The lesson
from OBS Studio is about preparation as much as appearance. An editor should
be able to return after a break and produce an episode without rebuilding a
workspace, configuring plugins or remembering a sequence of settings.

Judge layouts by editing the same conversation in each one. In particular,
can the editor hear an overlap, mute one contribution and check the result
without losing their place in the transcript?

The transcript should feel like one editable document. A click places the
caret without starting playback. Select across lines and speakers, type
over a selection or fix a letter in place. Keep common actions together
in a small toolbar at the top. Follow Common User Access (CUA) and VS Code
keyboard conventions, not Vim bindings. Text edits correct what someone
said. They do not add speech. Allow copying text out, but not pasting
text into the transcript.

**Transcript** shows horizontal tracks below
the text. **Vertical** shows vertical tracks beside the text. Selecting words
must not move the document to make room for audio controls.

The transcript and waveforms share a playhead and selection. Clicking
either places the playhead and caret without starting playback. Highlight
the current timecode even when paused. Clicking a timecode moves both
the playhead and the caret to the start of the turn, even in the current turn.
Previous and Next centre the target turn where space allows. The editor
should be able to see the exact word or pause at the playhead, even when
the text does not have focus.

Clicking a waveform should make it clear which microphone the editor
can adjust for sync. Dragging across a waveform selects time across all
tracks and highlights the corresponding transcript. A pause must be
selectable even when there are no words to highlight.

The [prototype](research/guigui.md) tests navigation and listening back
without losing the current turn. Keep text correction, muting one voice
and cutting time distinct. Leaving a suggestion alone keeps the audio.
After an edit, offer **Restore** in place of the action.
Give each marker a play button to hear the result in context without
manually winding back or losing a selection. Stop just after the edit.

The [episode 98 review](research/marker-placement.md) tests a step before
editing. Can the producer find the right occurrence on the right microphone
on the first listen? Judge the highlighted range separately. A useful
preview can still include the wrong words in the selection. Keep the
recording intact while testing both questions.

In the [prepared review](research/prepared-review.md), compare the first
and second attempts at a restart without selecting the conversation
between them. A marker points to a passage to check. It does not say
which attempt the producer should keep.

For an interruption such as a telephone call, select the whole passage
across turns and press Delete. Remove that time from every microphone
but leave the words struck through. If the cut would also remove speech
outside the text selection, ask the producer to confirm **Cut all voices**.
Let the producer hear the join and restore that passage after reopening.
Keep the exact selection on every microphone. Do not move the cut to
a quieter spot. The [join comparison](research/passage-joins.md) found
that even a short search usually changed the chosen passage. A shared
cut still removes a reply inside it. The overlap warning can miss a
reply absent from the transcript. Keep the warning for timed words.
Do not interrupt routine cuts for sound alone. The [cut safety trial](research/cut-safety.md)
found that even a check comparing microphone levels asked too often.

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

Words alone do not describe coughs, silence or simultaneous speech. The editor
needs to find and change those moments from the transcript too. A waveform can
help refine a difficult cut without becoming the usual way to edit.

For automatic pause shortening, [calculate the silence threshold](research/silence-truncation.md)
from the recording. Do not use a fixed decibel level or ask the editor
to choose one. Deciding whether a gap is quiet is separate from deciding
how much of it to keep. On [processed Linux Matters tracks](research/processed-pauses.md),
a simple level check found the reference gaps. It also found many
ordinary pauses. Leave noise removal to Jive Vocals. Do not shorten
a pause solely because it is quiet. [Handovers](research/conversational-timing.md)
typically take longer than pauses within a turn. Preserve how a reply
comes across, not just the words.

Keep what the presenters actually said, including "um", "er", hesitations,
repeated words and abandoned starts. Show laughter, coughs and claps where
they happen, including during speech. Show a long pause with its duration.
Recognising a sound is not a recommendation to remove it. The
[transcription study](research/transcription.md) proposes how to test this.

## Local transcription

Start with English. Transcription must run locally on a CPU. Use a GPU
when it works well on the editor's computer. An editor should be able to
open an episode without choosing a model or configuring the hardware.

Take one idea from Handy: offer a small selection of downloadable models
with clear guidance on when to use each one. Recommend one by default.
Fetch the files from their publishers rather than hosting copies. Distinguish
the languages a publisher supports from those we have tested. Base advice
on speed and accuracy on the language, hardware and editing task we measured.

The [episode 98 results](research/transcription-trial.md) show why the
waveform must remain available. A recogniser can miss one presenter's
"four" or assign several seconds of quiet audio to a single word.
Keep the source recording accessible even where the transcript looks complete.
Judge a manual selection by the sound it selects, not just whether the
words match. The editor should not have to fix a transcript to audition
a phrase. Accurate wording still matters for finding material, suggesting
what to remove and publishing captions.

Do not hide a word because another microphone picked up the same sound.
The [independent comparison](research/prepared-benchmark.md) found fewer
duplicates but also lost genuine speech. Keep the source transcript.
If a word has no reliable time, say so rather than guessing where to seek.

## Manual editing and an automatic first cut

Someone who prefers to edit by hand should be able to start with a synchronised,
unedited transcript and finish the episode without accepting any automatic cuts.
Keep technical preparation separate from permission to change the conversation.

For someone who wants an automatic edit, produce a playable first cut rather
than a list of proposed chores. Apply reliable edits, draw attention to uncertain
moments and favour keeping speech when the intended meaning is unclear. The
editor can review just those moments, inspect every change or listen throughout.

After a first cut, the editor should only need to act on edits they disagree
with. Restoring one passage must leave later edits intact, whether Studio or
the editor made them.

Keep the recordings intact. Show what changed and why. Let the editor hear the
original and the edit in context, adjust the boundaries or restore the audio.

The aim is to make good results repeatable for different editors without
requiring sound engineering expertise. Measure active editing time separately
from unattended preparation. For a typical 35-minute Linux Matters episode,
the ambition is a near-final cut in **under ten minutes of active work**.
This is a target to test, not a measured result.

The [first-cut trial](research/first-cut.md) produced separate, reversible
drafts. It made only 14 edits across nine episodes with matching count-ins.
Keep this experimental. Ask producers what they would restore, what they
still had to edit and how long that took. Never count a shorter running
time as time saved by the producer.

## Align the recordings and mark what to keep

Studio works with **one recording per presenter**. For Linux Matters,
use the Jive Vocals outputs for transcription, alignment, playback and
export. Do not ask for a matching set of raw recordings.

For the [first proof of concept](DESIGN.md#proposed-first-proof-of-concept-edit-a-real-conversation),
let the editor mark the same moment once on each presenter track. Studio
then lines up the tracks. Select the start of a word such as "four", or
mark a point on the waveform, such as a clap. Both gestures set the same
sync point. Neither a transcript nor a particular count-in is essential
for alignment. Suggest points when the spoken cue and the sound agree.
The producer can drag one microphone's sync point without moving the
others. Until every microphone has a point,
show individual suggestions but do not infer pauses or interruptions
across presenters.

Use **Start** and **End** to mark the conversation to keep across all
presenters. Start excludes the preamble and End excludes the postamble.
Keep the full conversation until the editor sets a boundary. Linux Matters
usually needs only Start because recording stops after the last segment.
Leave a little quiet around the first and last words when available.
Respect exact waveform choices, including points in silence. Mark the
programme and sync with thin breaks in the transcript, not extra rows.

The sync points belong to the recordings, not the programme. Excluding the
count-in must leave the tracks in sync. The editor can return to the
count-in to check alignment without putting it back in the episode.
Reopening the same recordings should restore the points, programme
and analysis without running the recogniser again.

The proof of concept only corrects different recording start times.
Revisit clock drift if a recording falls out of sync after alignment.

## Reference workflow: Linux Matters

This is how one show works today. Other podcasts need not share its presenter
count, recording format, naming scheme, count-in or programme structure.

### Recording and preparation

- Mark, Martin and Alan talk over a video call on Talky.io. Each records a
  separate microphone locally in Audacity and exports a mono 44.1 kHz FLAC.
- They count themselves in to start recording. One presenter counts "one, two,
  three" and everyone says "four" together. The editor aligns the tracks on
  that word. The team has not noticed drift over an episode.
- They still record about 15 seconds of room tone out of habit. Audacity once
  needed it for noise removal. Jive Vocals analyses the audio automatically.
  Studio should not require a silence sample or assume it marks the start.
- Each presenter uploads `LMP-<nn>-<presenter>.flac` to a private Telegram
  channel. The rotating editor downloads all three files, runs Jive Vocals
  and imports the processed recordings into Audacity.

### What listeners hear

```text
Intro → segment 1 → sting → segment 2 → sting → segment 3 → outro
```

Each presenter leads one 10 to 15 minute conversation about something they
have made, done, played or discovered. The order varies with the showrunner.
The first segment starts straight after the jingle. There are no introductions,
dates or routine greetings. Each subsequent segment starts directly too.

The raw recording includes the count-in, room tone and up to a couple of
minutes of chat before the first segment. Recording stops when the last
segment ends. The count-in tells us how to align the recordings, **not where
the programme starts**.

The fourth Audacity track holds one intro, one outro and either one or two
very similar stings. The music already contains its fades and reductions in
volume. Speech starts over the trailing fade of the intro and each sting.
There is no need to mix that music again every episode.

The [episode mix trial](research/episode-mix.md) uses Start for the intro
and End for the outro. Reuse the music and its voice cues from a previous
episode. For a typical Linux Matters episode, the producer then marks
the first words of the second and third segments. Studio fits each sting
to the incoming speech and keeps it there through earlier edits. Other
shows can use any number of breaks or no music at all.

The trial used generated music and scripted breaks. Listen with the
show's own clips before deciding whether the voice entries feel natural.

### Editing, review and delivery

The team records as live, rarely repeats a take, keeps no edit notes and does
not normally rearrange segments. The editor removes flubs, false starts,
obtrusive ums and ers, coughs and occasional competing speech. Jive Vocals
already handles the noise floor. The editor does not routinely silence idle
microphones or remove breaths.

The editor cuts some pauses by hand, sometimes to remove a hesitation.
After mixing the voices and music, the editor runs Audacity's Truncate
Silence effect. It shortens silent gaps automatically. The team uses the
defaults without measuring or adjusting them. The recollection of about
0.75 to 1 second remaining is not a verified setting for each episode.
Studio should assess pauses across the whole conversation, not the silence
on any one microphone. Do not turn that estimate into a default.

Recordings usually last 30 to 45 minutes. Martin spends about 60 to 90 minutes
editing a typical episode. The editor shares the mix on Telegram for the other
two to check at normal speed, sometimes on headphones or in a car. Not everyone
listens to the whole episode every time. The team needs a consistent process
that any presenter can use, not simultaneous editing.

Studio previews and exports **mono or stereo** in FLAC and WAV. Mono is
common for podcasts, even when the music is stereo. The desktop starts
in mono unless the mix contains stereo music. A producer's choice takes
precedence and stays with the project. Switching channels keeps every cue.

Today the editor exports `LMP<nn>.flac`. Jive Encoder produces the MP3 for Cloudflare R2.
Jive Visualiser produces the MP4 for PeerTube and YouTube and a PNG thumbnail.
The team would like Studio to produce these outputs together. A transcript and
captions timed to the finished edit are further possibilities.
Compare integrating Jive Encoder and Jive Visualiser with reimplementing
the parts Studio needs in Go. Neither approach is settled. Producing files
locally and publishing them are separate tasks.

## What to investigate

Keep the original transcript available. The [context trial](research/transcription-accuracy-trial.md#context-trial)
corrected one misplaced phrase but lost a short reply elsewhere.
[Independent alignment](research/word-alignment.md) located the phrase
without changing the words, but reduced some repetitions to 20 ms.
Check fresh marked and unmarked passages before trusting either method.
Test selective retries separately on fresh recordings.
Count missed distractions as well as unnecessary interruptions. A listener
who hears a hesitation does not necessarily want it removed.

For the [episode 98 edits](research/transcription.md#episode-98-trial),
can we select a hesitation in the transcript, hear a natural join and
preserve a reply on another microphone? Use the [prior-art checks](research/prior-art.md#checks-for-jive-studio)
to judge the complete edit, including listening, repairs and music placement.

| Question | Evidence to look for |
| --- | --- |
| How quickly can an editor align the tracks and mark what to keep? | Time the manual steps. Check that the export starts and ends where intended. Use this baseline to judge whether automatic suggestions would save time. |
| Can an automatic edit preserve the conversation? | Listen to joins in context. Count lost words, lost replies, unnecessary cuts, missed distractions and manual repairs. |
| Can someone review an episode in minutes? | Measure active work, including time spent dismissing poor suggestions. Compare results across editors. |
| How much can run locally on modest hardware? | Measure preparation and playback separately on CPU and GPU. Test whether another computer can review a prepared project without repeating inference. |
| What can Studio reuse from Jive Vocals? | Check whether existing measurements help identify edits without requiring a Vocals report. |

Prefer local processing. A hosted service would exclude at least one of the
current editors. Martin has enough compute to try preparing episodes for others,
but the project should investigate what is possible without a powerful GPU.
Do not assume that every task needs a language model.

Integrated voice preparation is desirable. How to provide it remains open.
Recording local microphones and hosting a group video call are longer-term
possibilities, either in Studio or in a separate Jive recorder. Neither is
necessary to evaluate editing existing recordings.

### Recordings for evaluation

Start with the three processed episode 98 FLACs in `testdata/`. The raw
files are spare test material, not part of this trial. Keep both sets and
the accompanying reports out of Git. Use the [episode 98 trial](research/transcription.md#episode-98-trial)
to compare engines on the same audio.

The [speech edit trial](research/episode-export.md) uses copies of those
tracks to test one producer's workflow from import to a saved project
and a lossless mix. Test the joins by listening before judging the edit.
The ability to reproduce a cut exactly does not tell us whether to make it.

The initial inventory of the local Jive Vocals `testdata/` directory found
19 representative three-presenter source sets: episodes 68 to 85 and 89.
Episodes 68 to 85 also have processed tracks. That gives 57 original and
54 processed presenter recordings.

**Exclude `LMP-81s-*` from evaluation.** These clips exist for the README and
website animations. The regular episode 81 is a separate, valid recording.

The [historical inventory](research/historical-edits-preparation.md) now
pairs all 19 trios with published MP3s. Jive Vocals processed the extra
trio for episode 89. Episode 80 also has a matching FLAC master.
The [historical comparison](research/historical-edits.md) found that
Studio rarely shortened the same pauses as the published edit. Even
when both shortened a pause, they left different amounts of time.
Keep the first cut experimental. The release combines automatic silence
truncation and manual edits. It cannot tell us how many pauses a producer
chose to cut or which version sounds natural.

Use previous edits as examples, not as the only acceptable result. Reserve
some episodes for evaluation rather than tuning. Keep recordings, private
transcripts and generated media out of Git.
