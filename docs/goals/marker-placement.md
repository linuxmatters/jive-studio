# Goal: review real episode markers without editing

Completed 20 December 2026. [Open the review and check the results](../research/marker-placement.md).
The listening targets still need human judgements.

Open a real passage from episode 98 in the existing Guigui prototype.
Let the producer jump between a few useful markers and hear each in
context. Keep the audio, transcript and timeline read-only. Do not add
cut, mute, restore, export or automatic editing to this view.

Read the [brief](../BRIEF.md), [design](../DESIGN.md#comparing-local-transcription-models),
[context trial](../research/transcription-accuracy-trial.md#context-trial)
and [acoustic verification review](../research/acoustic-verification.md).
Work on main. Keep the existing synthetic demonstration usable.

## What to measure

- Aim for 95% of shown markers to identify the intended event on the
  right microphone and occurrence on the first audition. A wide preview
  that happens to contain the event does not count. Separately aim for
  90% of shown ranges to include the complete event without unwanted
  neighbouring speech or manual adjustment. These are review targets,
  not evidence that an automatic cut is safe.
- Report counts by type, missed events, unplaced words, false alarms
  per hour and the fraction of eligible events marked. Include unmarked
  passages. Do not achieve precision by returning almost no markers.
- Score only what the references support. Keep the 12 clips and follow-up
  as diagnostic cases. They do not establish exact edges or representative
  success rates. Report agreement with detectors or other models separately.
  Prepare a short private listening exercise with fresh examples, hidden
  predictions and unmarked controls. If listener checks are missing, leave
  the corresponding measures unscored and finish the rest of the work.

## Work in parallel

1. **Timing.** Use the saved full-track transcripts and the three processed
   episode 98 tracks only. Compare original timings with independent
   alignment of the same words using CrispASR and English wav2vec2.
   Verify model provenance and digest. Keep inference local. Check both
   edges, offsets, short replies, repetitions, the displaced phrase
   and the homophone. Keep the original when evidence is insufficient.
   If alignment is unavailable or worse, document why and continue
   with the original timings. Never silently drop text or invent times.
2. **Marker placement.** Identify candidate sync points from the shared
   count-in on each source. Check them against the waveform and retain
   the original offsets. Only after establishing a common clock, identify
   pauses across all tracks and overlapping speech on separate microphones.
   Combine transcript and sound evidence. Prioritise conspicuous hesitations
   and immediate repetitions, not every filler or backchannel. Mark a
   possible restart only when the evidence supports it. Keep uncertain
   timing and sound without text in a private diagnostic report, not a
   stream of warnings. Do not infer intentions, coughs or segment breaks.
3. **Review.** Load saved results without running inference on launch.
   Show the real transcript, waveforms and candidate spans on one clock.
   Use the existing transport, marker navigation and short contextual
   playback of the unmodified mix. Do not apply the synthetic fixture's
   edits. If full-episode display is impractical, show a five to ten
   minute passage and keep the count-in accessible. If sync cannot be
   verified, show per-track evidence and withhold conversation markers.

## Finish

Verify source positions, navigation and playback wherever possible.
Check that neither the controls nor keyboard commands can change the
recording or transcript in review. Keep private files and screenshots
out of Git. Record the comparison, failures, remaining human checks
and repeatable launch command in the research notes. Update the brief
and design. Leave one command to open the review and a short list of
passages worth hearing. Do not claim that an edit sounds natural.
