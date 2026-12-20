# Goal: produce and evaluate a reversible first cut

Completed the [unattended trial](../research/first-cut.md). Producer listening
remains open. Use the [proposal](../proposals/first-cut.md) and
[brief](../BRIEF.md). The manual editor at `62933a0` is the baseline.

Build a local Go experiment that turns a prepared conversation into a
separate, playable `.jive` draft. Open it in the existing desktop, hear
each change in context, restore one change and export the result. Run
the experiment across complete episodes, not just selected clips. Leave
the producer with private projects and a short listening exercise.
Finish without waiting for a listener or answering on their behalf.

## Establish the comparison

1. Work on main. Apply `yagni`. Use private copies under a new ignored
   `renders/` directory. Record source hashes and preserve the original
   recordings, sessions, projects and previous studies. Do not open or
   change the blind listening exercises. Use local inference only.
2. Develop on the three processed episode 98 tracks in `testdata/`, the
   [scripted pair](../research/prepared-pair.md) and controlled signals.
   Use the [export trial](../research/episode-export.md) bounds of 113
   to 2,171 seconds for episode 98. Start without its scripted decisions.
   Do not use those decisions as targets. Exclude raw recordings and
   `LMP-81s-*` throughout.
3. Inventory the processed trios under
   `../jive-vocals/testdata/corpus-0.6.1/out/`. Follow the
   [three groups](../proposals/first-cut.md#evidence-for-a-draft).
   Prepare each complete conversation once. Use identical analysis,
   sync and bounds across variants. Where producer bounds are absent,
   declare a reproducible trial window before scoring. Exclude setup
   from the measurements. Report missing inputs and uncertain sync.
4. Before the historical comparison, record the methods, thresholds,
   cases to leave for review, protected intervals and failure criteria.
   Freeze the rules and run the comparison once. Use independent work
   in parallel where practical. Do not tune on the comparison results.

## Generate the draft

- Review established methods and the [event](../research/prepared-events.md)
  and [cut safety](../research/cut-safety.md) results. Compare the
  unedited mix and current suggestions with the individual experiments
  in the proposal. Start with contextual pause shortening. Test isolated
  hesitations, repeats, restarts and non-speech interruptions separately.
  Combine only methods that pass the protected-speech checks.
- Check the full proposed interval and both edges on every microphone.
  Test the effect of uncertain timing and competing edits. Never assume
  missing words mean silence. Preserve replies, laughter, breaths and
  ambiguous restarts. Never remove intervening conversation to join two
  attempts. If only one microphone should fall silent, keep time intact.
- Use existing sync-relative cuts, mutes, ramps and project storage.
  Do not overwrite manual choices, corrections or bounds. Run a draft
  twice from the same input and compare decisions. Ensure reopening or
  previewing it never reapplies a restored change. Keep normal import,
  manual Delete and **Cut all voices** unchanged.
- Save reasons and source times for applied, deferred and rejected
  candidates privately. Give the producer a short route to the uncertain
  passages, not a request to approve every marker. Do not add an automatic
  default, settings panel, music placement, delivery or publishing.

## Prove what survived

1. Construct positive cases with known removable intervals and negative
   cases with quiet replies, laughter, emphasis, microphone bleed, noise,
   staggered overlaps and missing or shifted word times. Require at least
   one correct positive example for each method proposed for use. Verify
   the expected samples independently. Reject any method that cuts a
   protected word, mutes the wrong voice or shifts retained speech
   beyond the planned cuts. Use [human timings](../research/timing-corpus.md)
   for scoring only. Report failures separately from missing labels.
2. Exercise the real playback, project and export paths. Check adjacent
   decisions, late seeks, the final sample and Restore after reopening
   without inference. Verify that later edits stay on their original
   passages. Require identical decoded 24-bit FLAC and WAV samples for
   the same edit. Check the original hashes again.
3. Leave baseline and draft projects and listening mixes for episode 98
   and multiple historical episodes. Re-transcribe paired mixes with
   identical local settings. Use the [export scorer](../../experiments/exportstudy/README.md)
   to count neighbours lost, unexpected survivors, timing errors,
   overlaps, ambiguity and baseline misses. Investigate discrepancies
   against the source audio. A transcript match is not a listening verdict.
4. Report by episode and event type: candidates, changes, deferrals,
   unchanged cases, review prompts per hour, time removed, known speech
   lost, compute time and peak memory. Give denominators and the worst
   regressions. If no method qualifies, retain the baseline and show
   the failed comparisons rather than forcing a cut.

Record methods, commands, aggregate results, limits and the next listening
questions in `docs/research/first-cut.md`. Update the brief and design
where the evidence changes them. Provide exact local commands for opening
the drafts and comparing original and edited passages. Keep individual
results and media out of Git. Leave editorial quality and active editing
time unscored until a producer reviews the drafts.
