# Can Studio shorten pauses without a fixed level?

Keep the calculated threshold for research. Do not use this detector to
authorise edits. Across six annotated conversations, the checks stopped
all eight proposals that touched speech. Three remaining cuts touched
other sounds. On recordings with planted pauses, the detector shortened
only one of 48 long gaps.

Neither failure rate describes Linux Matters. The planted gaps used
amplified loops. The annotated conversations used original Map Task
audio, not Jive Vocals outputs. The ten Linux Matters programmes had
no independent labels for which pauses to shorten.

## Which inputs went through Jive Vocals?

All 30 presenter FLACs in the ten Linux Matters projects matched both
their project hashes and the processed outputs byte for byte. We checked
27 against `../jive-vocals/testdata/corpus-0.6.1/out/` and the three
episode 98 tracks against `testdata/`. All 30 processing reports record
noise removal and an enabled soft speech gate. It reduces quiet sounds
rather than forcing every gap to digital silence.

The [first trial](silence-truncation.md) used synthetic noise for its
controls. Neither those controls nor the stress test below establish a
need for another noise removal stage in Studio.

## What the checks protected

We tested the centre of each proposed cut against the
[Map Task annotations](timing-corpus.md#sources-and-terms) on both
microphones. The detector saw only audio and automatic word times.
We used two complete dialogues for development and six for evaluation
(`q3ec1` to `q8ec1`, 2,760.338 seconds). Earlier studies used the same
corpus. These were new predictions, not six previously unseen recordings.

| Rule on the six evaluation dialogues | Cuts | Entirely labelled silence | Touched sound | Touched speech | Seconds removed |
| --- | ---: | ---: | ---: | ---: | ---: |
| Context, before checking the proposed interval | 71 | 37 | 34 | 8 | 85.32 |
| Context, check words and microphone levels | 42 | 28 | 14 | 0 | 47.92 |
| Context, also check four frequency bands | 21 | 18 | 3 | 0 | 23.14 |
| Halfway, all checks | 33 | 25 | 8 | 0 | 18.57 |
| Leave one second, all checks | 88 | 74 | 14 | 0 | 46.53 |

The first three rows follow the same proposals. Five touched short
speech runs of one or two units, a proxy for brief replies. The band
check rejected 11 more cuts that touched sound and ten that fell entirely
in labelled silence. A shorter removal exposes less audio to the checks.
That is why the halfway rule allowed more cuts, not fewer.

All three failures with the full context rule occurred within a turn.
Two cuts crossed three breaths, totalling 880.1 ms across microphones.
The third crossed 63.9 ms of a sound labelled `nonvocal`. The 11 cuts
at handovers stayed in labelled silence. This does not establish that
the handovers still sounded natural. On the development pair, all four
cuts stayed in labelled silence.

The scorer required explicit silence throughout on both channels.
It counted neither missing labels nor rounding gaps as silence.
Speech is a subset of sound. A cut counts once even if it touches
several sounds. Labels do not describe every audible detail or tell
us whether a producer wanted to change a pause.

## Why the detector missed planted gaps

Four constructed three-microphone recordings contained 576 gaps.
The generator looped three quiet 3.5 second excerpts from the same
processed episode 70 microphone. It multiplied their amplitudes by
7, 20 and 38 respectively before further gain changes, then added
speech separately. No listener verified that the loops contained
only room tone.
The words do not form a conversation. One recording repeats another
at -18 dB before quantisation. The others vary background and voice
levels separately or gate idle microphones. These are not four
independent episodes.

The test required no cuts in protected material and recovery of more
than half the long gaps in each context. Only the 1.5 to 2.2 second
gaps without planted sounds were targets.

| Gap type | Planted | Context proposals | Passed all checks |
| --- | ---: | ---: | ---: |
| Long, same speaker | 24 | 5 | 1 |
| Long, handover | 24 | 11 | 0 |
| Ordinary | 432 | 0 | 0 |
| Fragments that cancel in the mix | 16 | 8 | 0 |
| Quiet fragments without word times | 32 | 2 | 0 |
| Quiet replies with word times | 16 | 2 | 0 |
| Marked music fades | 16 | 0 | 0 |
| Waits over three seconds | 16 | 0 | 0 |

The checks protected all 12 threatened sounds. The detector flagged
14 waits for review and left two unmarked. All three timing rules
shortened the same single target. The context rule left 678 ms of
that 1,608 ms gap. The one-second control left 1,068 ms because it
measured a shorter quiet interval than the planted gap.

We traced the 47 misses after scoring. For each gap we inspected the
longest overlapping quiet run:

- 14 had no continuous run of at least 200 ms.
- 17 lacked a supported speaker on one or both sides.
- One lacked enough comparable pauses.
- 15 reached the microphone checks. All failed the level check, even
  without the band check.

In 13 of those 15 cases, at least one microphone exceeded its threshold
in more than half the checked blocks. Ignoring an occasional spike
would not resolve those cases. Removing the microphone check would
risk losing sounds that cancel in the mix.

## How much time to leave

We measured ten Linux Matters programmes, nearly six hours in total.
Episodes 70 and 98 informed development. The other eight were 71, 77,
79 and 81 to 85. Nine inputs summed the aligned, processed presenters
within the trial programme bounds. The [episode 98 master](episode-mix.md)
included the trial cuts, two mutes and four generated music clips.
The other inputs were not release mixes. No published edit supplied
the desired timing.

The context rule accepted 100 of 222 proposals, removing 73.16 seconds
in simulation. The eight evaluation episodes accounted for 86 cuts
and 61.94 seconds. Another 49 long waits across all ten went to review.
None of the accepted cuts crossed known music or a timed word.
Episode 98 had nine cuts, all within turns, and none across the intro.

These medians compare the **same 100 gaps** under both timing rules.
The halfway rule accepted 11 additional gaps outside this comparison.

| Context | Gaps | Original | Leave upper quartile | Remove half the excess |
| --- | ---: | ---: | ---: | ---: |
| Same speaker | 90 | 1,160 ms | 535 ms | 860 ms |
| Handover | 10 | 1,570 ms | 750 ms | 1,167.5 ms |

These are measured quiet intervals, not times between transcript words.
Do not turn either median into a default. The private listening page
compares the original and both edits in shuffled order. It has two
within-turn pauses from episode 98 and two handovers from episode 70.
It asks about naturalness and meaning separately. No listener has rated
them. Playback tests checked the 12 renders, not preference.

## Method and sensitivity

We froze the Go detector, protocol, independent scorers and planted
answers before evaluation. We hashed predictions before scoring.
The trial did not change Studio or the [first cut](first-cut.md).

1. Measure root mean square level every 10 ms on the mix and each
   microphone. Exclude marked music from both estimation and search.
   Exact zeros count as quiet but do not set the threshold.
2. Apply the [limited Otsu split](silence-truncation.md#a-controlled-comparison)
   to eight-second windows every 250 ms. Require 200 ms in each group.
   The gap between their central halves must exceed their average
   interquartile range. Use the lower median of up to four estimates.
   With fewer than two, use the recording-wide split. Without either,
   do not classify non-zero audio as quiet.
3. Find continuous quiet runs of at least 200 ms. Exclude programme
   edges and runs within 150 ms of music. Identify the nearest word
   on each side within 300 ms with at least 30 ms of microphone activity.
   Group pauses by continuing speaker and pool handovers separately.
4. For the context rules, require at least eight other eligible gaps
   in that group. Exclude waits over three seconds and flag them for
   review. Shorten only above the upper quartile plus 1.5 interquartile
   ranges. Leave the upper quartile or 300 ms, whichever is longer.
   The halfway rule removes half the excess. The one-second control
   uses a fixed duration instead of the outlier test.
5. Remove at least 100 ms from the centre or do nothing. Check the
   removal plus 100 ms on each side against every microphone. Reject
   timed words, activity, uncertain non-zero levels or a block above
   its calculated threshold in at least two of four bands. The bands
   use sums and differences of four samples, not a speech classifier.

Subtracting 18 dB from measured levels preserved every cut. This tests
arithmetic. The quieter recording also preserved all 13 raw proposals
after quantisation. Shifting the analysis grid by 130 ms changed the
programme count from 100 to 101. Only 86 cuts retained both boundaries,
although 96 overlapped a new cut. On the six evaluation dialogues the
shift increased cuts touching sound from three to four.

During development, converting the episode 98 master to 16 kHz changed
the recording-wide split from -44.69 to -117.57 dBFS. The cause remains
unverified. We used the 48 kHz master, 16 kHz presenter copies, 20 kHz
Map Task microphones and 48 kHz planted recordings for evaluation.

## Follow-up on processed recordings

The [simpler trial](processed-pauses.md) compared one threshold per
programme with additional checks on each microphone. It found the
reference gaps without another noise removal stage. The unresolved
question is which pauses to shorten. Keep amplified loops as a stress
test, not the basis for adding processing.

## Local evidence

20 December 2026, `7c21ebe`. From the repository root on the study machine:

```sh
D=renders/adaptive-OzHPG99A
sha256sum --quiet -c "$D"/{freeze,inputs,pred,shift,gain,evidence}.sha256
python3 -B "$D/analysis.py"
PYTHONHASHSEED=0 python3 -B "$D/diagnose.py"
xdg-open "$PWD/$D/Listen.html"
```

The freeze and evidence manifests start with `888b5949cbac79e5` and
`9c0c7d3a6cf3de05`. The ignored directory holds the inputs, scripts,
predictions, scores, `occupancy.txt` and private listening examples.
For proposals use `RawB > RawA`. The scorer's `candidate` row also
includes reviews. Only `Action == "cut"` removes time.
