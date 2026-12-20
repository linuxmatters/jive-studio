# Goal: test whether audio context improves word placement

Completed 20 December 2026. [Results and reproduction commands](../research/transcription-accuracy-trial.md#context-trial).

Can Nano or Cohere 2B put speech on the right sound without losing
hesitations or short contributions? Read the [listening pilot](../research/transcription-accuracy-trial.md),
[proposal](../proposals/transcription-accuracy.md) and [baseline](../research/transcription-trial.md).
Use the existing Go entry point and development command. Do not change
the editor, set a production default or automate cuts.

## Reproduce the listening pilot

- Use only the three processed tracks. Keep recordings, answers, private
  examples, models and per-word output local and outside Git.
- Validate `testdata/episode-98-answers.json` against pack ID
  `episode-98-pilot-1` and `renders/episode-98-reference/manifest.json`.
  Verify clip hashes and sample ranges. Never fill in a human answer.
  If answers are missing, prepare the scoring path and report which
  clips remain unscored. Do not infer accuracy from model agreement.
- Score the saved CPU full-track transcripts for all three models against
  the same checked passages. Report substitutions, deletions, insertions,
  fillers, repeated or unfinished words, names, quiet replies and words
  in confirmed quiet passages. Give denominators. List untimed words,
  unclear speech and ambiguous clip edges separately. Preserve repetitions
  when normalising spelling and punctuation. Do not score timing from text.

## Test the errors found

1. Keep the original full-track outputs. Reproduce the original recognition
   window containing the snigger as a control. Check the words and source
   times against the saved run. Explain any differences before attributing
   changes to context.
2. For each of the 12 clips, take two 28-second windows starting six
   and 14 seconds before the clip. Slice the same decoded track. Run
   Nano and 2B on identical samples on CPU with the original settings.
   Preserve source offsets. Compare positions within each model, then
   models at the same position. Neither window is the original baseline.
3. Check the original clip and the listener's `02-tail.json` together.
   Count the phrase once across both intervals, joining the two initials
   if split. Check that every word starts and ends within seconds 8 to 14
   relative to the original clip. Report early starts, late ends, unknown
   times, duplication and lost speech separately. Do not infer exact
   boundaries. Compare fillers, repetitions, the restart,
   the count-in and the controls. Report newly damaged passages too.
   Do not reuse exclusions tied to particular predictions from the pilot.
   Defer detector, vocabulary, precision and gap repair experiments.
4. Record model revision, precision, runtime, device, context, elapsed
   time and peak memory. If a candidate warrants another trial, specify
   what independent passages and human checks would distinguish it from
   the baseline. An inconclusive or negative result is valid.

## Finish

Provide a repeatable local Go command and verify that rerunning the
scorer needs no inference. Save the method, aggregate comparisons,
regressions and remaining uncertainty in
`docs/research/transcription-accuracy-trial.md` alongside the pilot.
Link the results from the brief and design. State which change, if any,
deserves a larger trial.
Do not claim that an edit sounds natural without listening.
