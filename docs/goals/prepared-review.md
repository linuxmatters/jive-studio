# Goal: prepare a podcast for review from local recordings

Completed 20 December 2026. [Open the prepared review and check the results](../research/prepared-review.md).
The word timing targets did not hold on replication. The editorial
targets still need listener judgements.

Give a producer one workflow: open one recording per presenter, check sync,
mark the programme boundaries, audition likely distractions and reopen the
session without running inference. Show which changes improve detection
and timing on material we did not use to tune them.

Read the [brief](../BRIEF.md), [sync design](../DESIGN.md#sync-points-and-programme-boundaries),
[marker results](../research/marker-placement.md) and [alignment results](../research/word-alignment.md).
Keep the working episode 98 review, its saved results and the unopened
listening exercise as the baseline. Write new results separately. Work in
Go on main. Keep recordings, transcripts, models and screenshots private.
Do not wait for a producer to listen. Do not answer on their behalf.

## Establish a comparison before tuning

Run independent investigations in parallel. Start the desktop work while
the measurement work proceeds. Once the baseline is repeatable, compare
methods, integrate the best supported changes and verify the complete
workflow. A literature review or a single run is not the outcome.

1. Find English conversational speech with independently checked word
   boundaries or disfluency labels. Verify terms, annotation method and
   provenance before use. Distinguish human timings from forced alignment.
   Reserve unseen speakers or recordings for the final comparison. Keep
   the original 12 clips and follow-up for diagnosis, not validation.
2. Build a repeatable local benchmark. Include ordinary uninterrupted
   speech, short replies, repetitions, fillers and competing voices.
   Use controlled examples with known offsets, gaps and overlaps to test
   the clock and playback. Do not treat constructed examples as evidence
   of natural speech accuracy. If a corpus is unavailable, try another
   and continue the work that does not depend on its labels.
3. Compare the existing recognisers with at least one credible alternative
   where local weights and runtime support permit. Test selective retries,
   agreement between recognisers and acoustic boundary refinement separately
   before combining them. Measure extra compute and regressions. Preserve
   source words and times when evidence for a replacement is weak.
4. Compare event detection with the current rules. Investigate the eight
   pilot misses without fitting thresholds to them. Separate finding a sound
   from judging it distracting. Evaluate laughter, coughs and breaths where
   labels permit. Keep unsupported classifications out of the interface.

## What counts as an improvement

Report baseline and candidate on identical audio. Give counts, denominators
and uncertainty by event type. Treat these figures as targets, not claims.

| Question | Target | Evidence needed |
| --- | ---: | --- |
| Does the word start fall within 100 ms? | 95% | Independently timed words |
| Do both edges of the same word fall within 100 ms? | 90% | Independently timed starts and ends |
| Does the first audition identify the intended event, microphone and occurrence? | 95% | Listener judgements |
| Does the proposed range contain the whole event without unwanted speech? | 90% | Listener judgements |
| How many conspicuous events did Studio find? | 80% | Continuous passages labelled for editorial relevance |

Match occurrences in order. Score timing independently of spelling where
the reference identifies the sound. Report missing and unplaced words,
word errors and false alarms per reviewed hour. Show how much coverage
changes when a method abstains. Report detector agreement separately.
Leave unsupported measures unscored. Do not use the final comparison to
tune another candidate. Retain the baseline if the evidence is inconclusive.

## Deliver a usable desktop session

- Remove dependencies on episode numbers, presenter names, a fixed track
  count and a particular count-in. Demonstrate both episode 98 and an
  unrelated two-presenter example with different filenames and no count-in.
  Use only the processed set for episode 98. Do not require a Vocals report.
- Prepare transcripts and analysis locally. Support CPU preparation and
  measure GPU acceleration where available. Keep the interface responsive.
  Save results so a second opening needs neither models nor inference.
  Do not silently reuse old timings for a changed recording.
- Suggest sync when evidence supports it. Let the producer set or replace
  a point on each microphone from a word or waveform. Withhold shared
  markers until the tracks share a clock. Moving a point must update the
  mix, words and markers together without repeating transcription.
- Let the producer set, move and clear Start and End for the programme.
  Preserve excluded audio and sync points. Keep both waveform layouts,
  marker navigation and short previews. Make both occurrences of a
  possible restart easy to hear without selecting the speech in between.
- Verify save, close and reopen with the count-in outside the programme.
  Check sample positions, selections, keyboard controls, contextual playback
  and the synthetic demonstration. Measure preparation, peak memory and
  reopening separately. Test on Linux and report other platforms only
  where tested.

Do not add cuts, mutes, recording, export, clock drift correction or a
model settings panel. Changes to session metadata must leave the recordings
and transcript intact.

## Finish

Leave one launch command and a prepared example. Record comparisons,
failures, reproduction steps and remaining listener checks in
`docs/research/`. Update the brief and design where the findings change
them. Report what improved, what regressed and what remains unknown.
Do not stop at an attractive demonstration without the comparison, or at
a benchmark without the working desktop session.
