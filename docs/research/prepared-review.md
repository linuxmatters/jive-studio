# Prepare a conversation for review

20 December 2026. This experiment tested local preparation, sync,
programme bounds and reopening on episode 98 and an unrelated
two-presenter example without a count-in. The independent timing tests
did not justify replacing the original word times or making cuts
automatically. See [Edit the conversation](../../wiki/Edit-the-Conversation.md)
for current editing and project saving. The cache and controls below describe the trial,
not the current project workflow.

For a blind listening check, [do the original exercise](marker-placement.md#try-it)
before opening either version of the episode. We did not open the
exercise or supply answers.

## Try the desktop

At [revision dbd16e0](https://github.com/linuxmatters/jive-studio/tree/dbd16e0),
the trial opened episode 98 in the development shell with `just episode`.
That recipe has been retired. The following was the trial's check sequence.

1. Open paused on **Sync**. Press Enter to check the count-in. Click a
   word, timecode or waveform to seek without starting playback.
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

The original sync control highlighted the selected microphone. In the
paused horizontal view, Sync showed two seconds of audio. Dragging its
blue handle realigned that microphone on release, while a click alone
left the point unchanged. The handles lined up again on the new clock.
New sessions use a [refined suggestion](sync-refinement.md), but saved
points take precedence. Setting Start or End from words kept up to
100 ms of quiet before or 200 ms after them. Clicking in silence set
an exact End instead.

The later passage test exercised Delete, **Cut all voices**, explicit
waveform cuts, join preview, Restore, Undo and Redo. See the
[passage checks](#passage-checks) for results.

To reproduce the trial with unrelated material on the historical checkout:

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

The earlier `just review` opened the [read-only CPU trial](marker-placement.md)
with the original sync detector. Both that trial and the separate
synthetic demonstration (`just prototype`) have been retired.

## What Studio saves

The trial used a local analysis cache. The
[later export trial](episode-export.md) added portable projects. See
the [project handover guide](../../wiki/Project-Handover.md) for the
distinction between cached analysis and an explicit `.jive` project save.

The original [session loader](../../internal/review/cache.go) sorted the
absolute paths and hashed each recording. The key included paths and
contents. Changing the order reopened the session. Replacing, moving or
renaming a file started a different session.

Under `renders/prepared/sessions/<key>/`, each microphone had a numbered
transcript and 10 ms sound measurements. Studio saved the producer's
points, cuts and the last shared origin in `session.json`. It replaced that
file only after a valid change. An interrupted preparation did not
publish a partial session. Studio checked the inputs again after decoding.
Words without times remained in the saved transcript. The desktop reported
their count and omitted them from timed selection. It needed some timed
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

The first opening needed the [cached runtime and weights](prepared-compute.md#reproduce-the-comparison).
The [helper](https://github.com/linuxmatters/jive-studio/blob/dbd16e058314efd0458c454eb0c64f148785645a/experiments/transcription/prepare.sh) ran Cohere
Transcribe 2 2B locally. It used the tested Radeon Vulkan driver here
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

The frozen comparison criteria required identical audio for baseline
and candidate. The original 12 clips and follow-up were for diagnosis,
not validation. Controlled recordings with known gaps, offsets and
overlaps tested clocks and playback, not natural speech accuracy.
The protocol called for counts, denominators and uncertainty by event
type, with missing or unplaced words, word errors and false alarms per
reviewed hour. When a method abstained, it had to report the change in
coverage. Detector agreement was separate from listener agreement.
Unsupported measures remained unscored. The final comparison was not
a tuning set, and inconclusive results retained the baseline.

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

Neither recogniser met both timing targets on replication. The ranking
reversed on eight further speakers. On replication 2B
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

While editing episode 98, Martin heard hesitations, repetitions and brief
overlapping replies such as "yes" that Studio did not mark. These are
producer observations, not measured miss rates. For the
[marker review](https://linear.app/wimpress/issue/WW-1035), distinguish
speech missing from the transcript from speech present but not marked.
Score whether the voices overlap separately from whether the producer
would mute the reply. A short agreement can belong in the conversation.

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

The [original blind exercise and scoring criteria](marker-placement.md#what-still-needs-a-listener)
remain separate from this session. The same first-audition and range
targets apply, with no scores yet. The preparation trial also targeted
80% coverage of conspicuous editorial distractions. That requires a
producer to label uninterrupted passages before seeing the predictions.
Neither that target nor editorial false alarms per hour has been scored.
