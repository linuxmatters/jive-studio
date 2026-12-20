# Prepare a conversation for review

20 December 2026. Run `just episode` in the development shell to open
the prepared episode 98. Studio restores the analysis, sync points,
Start, End and passage cuts. It never rewrites the original recordings.
Keep the original word times. The independent timing tests did not
justify replacing them or making cuts automatically.

For a blind listening check, [do the original exercise](marker-placement.md#try-it)
before opening either version of the episode. We did not open the
exercise or supply answers.

## Try the desktop

1. The prepared episode opens paused on **Sync**. Press Enter to
   check the count-in. Click a word, timecode or waveform to seek
   without starting playback.
2. Press Alt+Down twice to reach the first possible restart. Use
   Enter for the first attempt and Shift+Enter for the second.
   Check whether each highlight includes the intended words. The
   preview adds context, but a highlight never spans both attempts.
3. Click a word after the count-in. Press Alt+I to set Start. Click
   another word and press Alt+O to set End. A text selection uses the
   first word's start or the last word's end. A waveform selection
   uses the corresponding edge, including in silence.
4. Press Alt+Home and Ctrl+Enter to play the programme. Playback stops
   at End. To check excluded audio, select it or preview a marker.
   Click a saved time to seek. Change a point by setting it again.
   Add Shift to the point shortcut or click the cross to clear it.
5. Close the window and run the same command. Check the count-in
   again. Start and End should still exclude it.

Alt+Up and Alt+Down move between markers. Alt+Left and Alt+Right
move between turns. Scroll over the horizontal waveform to seek.
Switch to **Vertical** for tracks beside the transcript.

Click a presenter's name by the waveform to return to their sync point.
The highlighted band shows which microphone you selected. In the paused
horizontal view, Sync shows two seconds of audio. Drag the blue handle
to the matching sound on that microphone. Release to realign. Clicking
without dragging does not change the point. The handles line up again
because each track now has its own delay. New sessions use a
[refined suggestion](sync-refinement.md). Saved points take precedence.

Thin lines mark Sync, Start and End in the transcript. The green and
pink tabs point towards the programme. When setting Start or End from
words, Studio keeps up to 100 ms of quiet before or 200 ms after them.
For a precise end, click in the silence and press Alt+O.

Select several turns and press Delete. Studio strikes through the words
and skips that time on every microphone. If unselected speech overlaps,
Delete stops. Use **Cut all voices** only if that speech should go too.
Dragging on a waveform selects all voices by time, even in silence.
Press Enter after a cut to hear the join. Choose **Restore** beside the
cut to bring back just that passage. Ctrl+Z and Ctrl+Shift+Z undo and
redo passage changes during this session. Restore also works after reopening.

For other episodes, run `just studio` and drop one file per presenter
from one folder into the window. Alternatively pass paths to the same
command. For example, on this workstation:

```sh
just studio renders/prepared/pair/*.wav
```

This [generated pair](prepared-pair.md) has no spoken count-in.
Click the clap on Fern's waveform at 1.250 s and press Alt+S. Repeat
on Moss at 2.100 s. A word works too if both speakers said it together.
The sync time beside each microphone uses its own recording. After
both points are set, the shared clock shows both claps at 2.100 s.
The mouse resolution depends on window size. Studio displays milliseconds
but saves exact positions on the 22,050 Hz playback clock.

The earlier `just review` opens the [frozen CPU trial](marker-placement.md).
Use `just prototype` for the separate synthetic editing demonstration.
Neither command is needed to prepare recordings.

## What Studio saves

The [session loader](../../internal/review/cache.go) sorts the absolute
paths and hashes each recording. The key includes paths and contents.
Changing the order reopens the session. Replacing a file, moving it or
renaming it starts a different session. This is a local cache, not a
portable project format. Keep the original recordings.

Under `renders/prepared/sessions/<key>/`, each microphone has a numbered
transcript and 10 ms sound measurements. Studio saves the producer's
points, cuts and the last shared origin in `session.json`. It replaces that
file only after a valid change. An interrupted preparation does not
publish a partial session. Studio checks the inputs again after decoding.
Words without times stay in the saved transcript. The desktop reports
their count and omits them from timed selection. It needs some timed
speech across the recordings to open.

A unique spoken count plus one clear onset per microphone can supply
the [initial points](../../internal/review/session.go). Otherwise the
producer supplies missing points. Until every microphone has one, the
tracks use their own starts. Studio withholds shared markers and suspends
programme bounds and cuts. It keeps individual suggestions. Clearing a
point does not lose the programme or the edits.

The latest source point determines the padding for the other microphones.
A change moves words, markers and decoded audio together. Start and End
stay the same distance from the shared cue, as do the cuts. Correcting one microphone
does not change which samples play on another. Studio rejects a change
that puts a boundary outside the recordings or Start at or after End.

## Passage checks

These are the original hard-splice results at `dbd16e0`. See the
[join comparison](passage-joins.md) for the current playback and file
format. Studio reads old sessions without rewriting them. After the
next saved change, use the new build to reopen the session.

On a temporary copy of episode 98, deleting 27 transcript rows from
04:36.150 to 05:46.700 shortened playback by 70.550 s. We compared 2,205
stereo frames on each side of the join with the uncut mix. They matched
byte for byte, including after reopening without the recogniser. Restoring
the first cut kept a later one. We checked Undo, Redo, moving a sync
point, clearing it and setting it again. These were test selections,
not editorial decisions.

In the hidden desktop, Delete stopped when a text selection missed an
overlapping voice. **Cut all voices** removed the passage. Both layouts
allowed a single microphone to move without changing either other cue.
Clicking in silence set End beyond the last word.

## Cost on the Linux workstation

The first opening needs the [cached runtime and weights](prepared-compute.md#reproduce-the-comparison).
The [helper](../../experiments/transcription/prepare.sh) runs Cohere
Transcribe 2 2B locally. It uses the tested Radeon Vulkan driver here
and the AVX-512 CPU path when the driver check fails. It does not fetch
models. The timings below used the original FFmpeg command. The
[desktop export trial](episode-export.md) replaced that command and
opened a moved project with only the installed application and recordings.
This is a Linux x86-64 experiment.
We did not test macOS, Windows or another CPU instruction set.

| Episode 98 operation | Wall time | Peak resident memory |
| --- | ---: | ---: |
| First preparation, including inference, levels and save | 120.50 s | 2,306 MiB |
| Read cache, check identity and rebuild markers | 0.10 s | 26 MiB |
| Reopen including decoded waveforms, player and final identity check | 1.13 s | 322 MiB |

The last two rows are separate measurements, not costs to add together.
We timed the Go session and editor preparation functions, not compilation
of the desktop, window creation or drawing. Linux process peaks do not
sum concurrent child memory or GPU allocations. Other experiments shared
the workstation. A changed cue rebuilt the full mix synchronously in
0.31 to 0.35 s. An unchanged clock reused the player in under 4 ms.
Preparation and decoding run off the UI thread.

For [123.35 seconds of generated input](prepared-compute.md), the helper
took 8.27 s on CPU and 3.62 s on Vulkan. Both returned the same 167
words. Six word edges differed. Do not assume identical timings between
devices or extrapolate these costs to a producer's laptop.

## Did the word times improve?

We used [human word boundaries](timing-corpus.md), not the previous
episode 98 clips. The [benchmark](prepared-benchmark.md) counts a
substitution if the occurrence matches and the time is right. It counts
a missing or untimed word as a miss. Both edges must pass on the same
word. The targets were 95% of starts and 90% of ranges within 100 ms.

| Recogniser | Starts, first comparison | Both, first comparison | Starts, replication | Both, replication |
| --- | ---: | ---: | ---: | ---: |
| Cohere 2B | 216/233 | 205/233 | 418/459 | 387/459 |
| Nano | 221/233 | 214/233 | 408/459 | 373/459 |
| Parakeet | 122/233 | 68/233 | Not run | Not run |
| [Whisper small.en](prepared-alternative.md) | 33/233 | 13/233 | Not run | Not run |

The ranking reversed on eight further speakers. On replication 2B
placed both edges for 292/329 ordinary words but only 33/55 words in
short replies and 5/12 fillers. These are map directions, not a podcast.
The benchmark reports uncertainty, errors and coverage by group.

[Selective retries, model agreement and acoustic refinement](prepared-variants.md)
each lost a previously correct start. None improved the total number of
correct ranges. Filtering likely microphone bleed on a copy cut word
error from 54.9% to 12.0%, then from 60.1% to 22.4% on replication.
It also increased omissions and removed a genuine overlapping word in
development. The scorer paired some words with different occurrences.
No boundary moved. Studio does not suppress these words.

## Did the markers improve?

Keep the existing speaker rules for now. On [six unseen conversations](prepared-events.md),
the broader rules found 45/57 labelled fillers and 23/63 repetitions,
up from 1/57 and 7/63. But unmatched prompts rose from one to 42 in
46 minutes. One speaker accounted for 29 of the 45 filler matches.
On the earlier episode 98 pilot the broader rules recovered four of
eight misses at the cost of 66 more prompts across the recording.
No one has judged which of those prompts would save editing time.

Agreement between detectors is a different question from agreement
with human labels. For each held-out microphone we compared complete
marker records, including kind and both edges. The adaptive level rule
retained all nine original prompts and added 17. The broad rule
retained all 26 and added 84, plus six unscored possible restarts.
This measures the cost of showing more suggestions, not their value.

Lowering the threshold for untranscribed sound found more labelled
laughs, coughs and breaths. Only 247 of 630 prompts coincided with
one of these sounds. A level change cannot name it. The desktop does
not show speculative sound labels. We also kept the original
[shared checks](prepared-pair.md#compare-the-shared-rules) because
adjusting microphone levels attributed an overlap to the wrong person.

## What the original desktop checks established

Before the sync refinement, the three processed tracks yielded 5,709
words. The count aligned at
64.600 s with 0, 10 and 80 ms of padding for Mark, Martin and Popey.
The names come from the filenames. The test session had one sync point,
19 pauses, seven overlaps, 17 hesitations, 33 repetitions and two possible
restarts. The earlier CPU trial has 80 markers.

We kept the new clock, levels and microphone order and substituted the
saved CPU words in memory. Starting the shared checks before sync added
one overlap and changed the pause threshold, leaving 19 rather than
22 pauses. All 78 resulting CPU markers had a Vulkan counterpart of the
same type and speaker, overlapping and starting within 250 ms. Of these,
75 matched exactly. Vulkan added one repetition. This is agreement,
not accuracy.

All 79 previews and the two second attempts fit their ranges. Playing
each once would take 5 minutes 13 seconds before navigation, decisions
or replays. This is not a measured editing time.

- The hidden Ebitengine guest returned 129,654 stereo frames for the
  count-in at 22,050 Hz. The two attempts at 01:55.660 and 02:13.200
  returned 91,728 and 91,508 frames. Repeated previews stopped at the
  requested end. Both layouts produced identical second attempts.
- On a private copy of the generated pair, waveform clicks set the two
  points. Word clicks bounded playback from 3.671 to 11.200 s. The
  166,014 frames matched byte for byte after closing and reopening.
  [Known gaps and overlaps](prepared-pair.md) test the clock separately.
- A copy of the episode cache reopened without a model directory or
  preparation script. It retained a programme from 110 to 200 s with
  the count-in outside it. Moving the latest cue by 50 ms changed the
  display origin but preserved every source sample and word. Clearing
  a cue, reopening and restoring it recovered the programme.
- Linux X11 accepted a real two-file drop and recovered from a folder
  drop. Closing during preparation cancelled the job. The synthetic
  opening frame matched the earlier demonstration. These are software
  checks, not listening judgements.

## What still needs ears

Score the [original blind exercise](marker-placement.md#try-it) separately
from this session. Was the first audition the right event, voice and
occurrence? Did the proposed range capture it without other speech?
The 95% and 90% targets remain unscored. A producer must also mark
distractions throughout uninterrupted passages before we can measure
80% coverage or editorial false alarms per hour.
