# Proposal: mix a complete episode from the transcript

Let the producer choose where the conversation changes and let Studio
place the music. For a regular Linux Matters episode, the aim is to mark
**two segment breaks** once the producer has set Start and End. Export
the result in **mono or stereo** without opening a separate audio editor.

The [desktop trial](../research/episode-mix.md) tested the
[goal](../goals/episode-mix.md) with generated music. The workflow below
is the original proposal. The producer has not judged the voice entries.

## Set up the music once

Use the [Linux Matters running order](../BRIEF.md#what-listeners-hear) as
an example, not a project template that everyone must follow.

1. Choose the local intro, sting and outro recordings. Allow the same
   sting at every break or a different clip for a particular transition.
   A show need not have all three roles, or any music at all.
2. For each intro or sting, mark **Voice starts here** on its waveform.
   This is the point in the music where the incoming voice should enter,
   not necessarily the start or end of a fade. Preview it with speech.
3. Reuse those files and cues on the next episode without copying speech,
   transcripts or edits. Save the actual choices in each project. Changing
   a reusable cue later must not change an old episode.

Test whether the fall in level near the end of a clip gives a useful
starting point. Compare with playing the clip to its end before speech.
A quiet passage in the middle, a false ending or no fade can mislead a
detector. If the evidence is poor, leave a one-time manual cue. Do not
apply another fade, duck the music again or infer the producer's intent.

## Place a transition by ear

With an intro and outro assigned, Start and End already supply the outer
boundaries. Start and End still limit **speech**, not the music. Keep any
breathing room the producer included. Play the intro from its beginning,
bring in the opening words at its cue and let the outro finish after End.
For the first trial, start the outro at End. Do not guess how much of the
last sentence it should cover.

At a segment break, mark the first word of the incoming passage or an
exact point on the waveform. Show a **Segment end** divider before that
passage. Preview from the outgoing voice through the first incoming words.
Remove or move the divider without editing a word. No topic detection,
separate intro and outro buttons or manual shifting of microphones.

For example, a five-second sting has its voice cue at 3.5 seconds. The
next voice starts 0.5 seconds after the previous turn. If that half-second
is clear on every microphone, start the sting there and insert three
seconds before the incoming passage. The last 1.5 seconds of the sting
now play under speech. A second use of the sting needs no new cue.

- With no gap, make room for the full lead-in at a clean break. Move
  all subsequent voices together. Never split an uninterrupted reply
  to make room for music.
- With a longer gap, align the cue to the incoming voice and retain the
  extra time. Shortening the conversation is a separate edit.
- If the break crosses speech or the evidence is uncertain, show the
  affected passage and let the producer move the break. A gap in the
  transcript is not proof of silence.

Keep the anchor on the original conversation, not at a minute and second
in the exported mix. Recalculate placement after an earlier cut or Restore.
If an edit removes the anchor, keep the cue for review rather than moving
it to an unrelated word. Restoring the passage should recover the cue.

## Show where the music plays

Try a single music waveform alongside the voices in both desktop layouts.
Show it when the episode contains music, without a visibility setting.
During music alone, move the playhead through the clip and indicate the
transition in the transcript. Do not invent a spoken word or let the
music lane select a microphone for sync.

The test is whether a producer can find a late voice entry, correct it
and hear the result without losing their place. Compare this with the
same cue shown only in the transcript. Do not ship two display modes.

## Choose the master

Offer one **Mono / Stereo** choice at export. Show the proposed layout
and let the producer hear it. Write one matching 24-bit FLAC and PCM WAV
pair per export, not four files every time.

| Material | Proposed initial choice | Other choice |
| --- | --- | --- |
| Existing speech project or voices alone | Mono, as today | Stereo with the same voices on both sides |
| Voices and mono music | Mono | Stereo with centred voices and music |
| Voices and stereo music | Stereo to preserve the music | Mono with both music channels folded into one |

Remember an explicit choice in the project. In particular, adding a
stereo sting must not override a producer's choice of mono. Changing
layout must not move a single cue or permanently convert an asset.

Keep voices centred. For stereo, add the same voice mix to each side
of the original music. For mono, add the voices once to the average of
the left and right music samples. Identical channels must not double in
level. Opposite polarities can cancel in mono, so check the actual mono
mix rather than playing only the left side. Apply any necessary peak
reduction to the whole chosen mix, equally to both sides in stereo.
This is peak protection, not loudness mastering.

## What would make this useful?

The [speech editor](../research/episode-export.md) originally averaged
stereo recordings and wrote mono. Preserve music channels at
decode. Keep the mono presenter and recognition paths. Extend the
[shared edit plan](../../internal/render/plan.go) so the desktop and
exporter agree about speech, music and inserted time. Music must never
enter transcription, microphone sync or automatic speech edits.

Prove placement, channel content and reversibility on known signals
before trying a full episode. A correct sample count cannot tell us
whether the voice enters naturally. Leave short comparisons for the
producer, including a deliberately misplaced cue. If the original
music is unavailable, demonstrate the workflow with generated signals
and leave the real placement judgement open.

Defer recording, a general music editor, automatic mastering, Jive
Encoder and Jive Visualiser integration, and publishing. The deliverable
is a saved episode and a lossless master that the existing tools can use.
