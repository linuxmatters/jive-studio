# Proposal: learn from the edits that listeners heard

Find out which **repeatable changes** the first cut misses. Recover the
published timeline independently, then compare it with Studio. Do not
train a model to imitate every past decision. A producer who left a
hesitation in one episode did not set a rule for the next episode.

The [first-cut trial](../research/first-cut.md) applied 14 edits in nine
episodes with matching count-ins. It did not measure how many useful
edits Studio missed. The [prepared corpus](../research/historical-edits-preparation.md)
and [goal](../goals/historical-edits.md) let us investigate that question
without waiting for Audacity projects or new producer labels.

## Keep the questions separate

1. **What survived?** Find matching audio on the original microphones
   and in the release. Where do source and release clocks diverge?
2. **What does that tell us?** Measure the change and its uncertainty.
   If the evidence supports several explanations, keep all of them open.
3. **What did Studio do?** After fixing the evidence, compare the frozen
   draft. Distinguish a missing marker from a deliberate decision not to cut.
4. **Would a different rule help?** Test one explanation on other episodes.
   Only a producer can judge the result or time saved.

For example, the same two phrases occur 2.4 seconds apart in the sources
and 0.8 seconds apart in the mix. If the gap is quiet on every microphone
and there is no added sound, that supports 1.6 seconds of pause shortening.
It cannot identify which 1.6 seconds of silence the producer removed.

## Find the same sound, not necessarily the same text

Build a disposable local Go experiment. Use the existing decoder and
[SoXR](../research/resampler.md). Start with a simple control: compare
short patterns of band energy from the summed voices against the mix.
Compare that with sparse pairs of spectral peaks from each microphone.
Match independently of the transcript, especially in the gaps.

Group distinctive matches into ordered runs. Keep competing matches
for repeated phrases. Allow unmatched spans on either clock. A forced
path through every frame will find spurious correspondences in music.
Fit local offsets and measure their spread. Check each presenter for
a consistent sync error before interpreting a speaker change as a cut.
Check for a gradual slope before calling a series of jumps.

Refine promising offsets by normalised cross-correlation on retained
speech on each side separately. Use the original rate for that check.
Approach the join from both sides and record the last trustworthy
match and first trustworthy recovery. Record the supported interval
on both clocks, the contributing microphones and the reason for doubt.
Do not equate offset accuracy with boundary accuracy.

With offset defined as source time minus release time:

| Observation | Supported inference | Do not infer |
| --- | --- | --- |
| Offset increases between reliable runs | Net time removed | That all removed material was a pause |
| Offset decreases | Net time added | That the new audio was a sting |
| Offset stays constant but the audio stops matching | Possible replacement or processing change | That everything survived |
| One voice disappears while another stays aligned | Possible loss of that contribution | Which control the editor used |
| Only one reliable side | Trim or unsupported interval | A bounded internal edit |

A cut followed by an insertion can cancel in the offset. Keep those
regions separate from ordinary deletions. Exclude programme trims,
music transitions and unresolved replacements from the primary score.
Use the full tracks to find reliable context before restricting the score
to the common programme. Do not mistake Studio's trial bounds for the
producer's intro and outro points.

For a possible mute, estimate local gains for all the active microphones
together. Compare the fit with and without the target microphone.
Check nearby retained passages for the same voice. Require a distinct,
audible source and continuing evidence from another microphone.
Treat shared sound, uncertain alignment, attenuation, masking and
insufficient signal as unresolved. Report these observations separately.
Do not propose automatic mutes from this study.

## Prove the measuring method first

These are proposed acceptance criteria for this experiment, not published
accuracy claims. Fix the cases and the scoring code before running the
qualification set. Use different passages for tuning and qualification.
Keep the edit recipe out of the matcher. Predict times independently
of Studio's renderer.

- Include at least 24 isolated speech deletions and 24 shortened pauses
  with known flanking speech. Remove at least 250 ms in each case.
  Vary presenter, overlap, gain, delay and rate. Repeat through a lossy
  encode. Score each format separately, not as extra conversations.
- Include at least 30 minutes of retained conversation with natural
  handovers. Challenge the matcher with stings, replacement audio,
  gradual timing changes, identical phrases, overlapping replies,
  a quiet speaker, microphone bleed, single-track mutes and reduced gain.
  Report shorter edits, closely spaced changes and ambiguous cases
  separately. A correct unknown is preferable to the wrong attribution.
- In each positive class and format require at least 95% precision and
  90% recall. Match one prediction to one true event. Require the correct
  flanking passages and a net duration error of at most 50 ms. Where
  speech edges are observable, require both within 100 ms. For silence
  measure the reduction between the same sounds, not a guessed splice.
  An abstention on a known positive counts against recall.
- Require no confident shared cuts on the unchanged control, across a
  protected reply or from an isolated gain change, mute or music addition.
  A wrong presenter attribution rules out scoring that class. Record
  actual counts and failures. These small samples cannot certify safety.
- Check the [episode 98 scripted mix](../research/episode-mix.md) against
  its known cuts, mutes and music. Compare the two episode 80 formats.
  Differences reveal measurement limits. Neither test supplies labels
  for human preferences.

If a class fails, withhold its historical score. Keep the failures and
examples. Do not relax the criteria after seeing the results.

## Keep whole episodes apart

| Role | Episodes | Permitted use |
| --- | --- | --- |
| Development | 70, 80 | Establish feasibility on real audio, including the lossless comparison on 80 |
| Discovery | 71, 77, 79, 81 | Diagnose recurring differences after freezing the reconstruction |
| Final comparison | 82, 83, 84, 85 | Compare the baseline and at most one frozen alternative once |
| Sync sensitivity | 68, 69, 72, 74, 76, 78 | Move one microphone at a time by ±90 ms and report unstable conclusions separately |
| No shared sync | 73, 75 | Check that missing sync prevents a shared score |
| Additional trial | 89 | After the final comparison, check the newly processed trio with inferred sync. Keep it out of the original results |

The split follows the [count-in evidence](../research/passage-joins.md#individual-episodes).
These episodes appeared in earlier work. The final four are reserved
for this comparison, not unseen shows. Do not replace a failed episode
or choose new windows after looking at the results.

Episode 89 uses newer Jive Vocals processing. The automatic sync check
declined it. Use only the separate inferred project to test sensitivity,
including the ±90 ms check. Do not use the published mix to choose sync.
If the conclusion changes with sync, leave it unscored. There is no
archived decision log. Generate one from the frozen rules only after
sealing the map.

## Compare decisions without leaking the answers

Run the matcher without access to candidate lists, Studio drafts or
producer answers. Save and hash its evidence before joining the clocks
to the [frozen decisions](../../experiments/firstcut/README.md).
Use half-open intervals. At 22,050 Hz, add `OriginFrame - CueFrames[i]`
to a microphone frame. Add `OriginFrame` to a saved project cut,
but not to a decision in `Draft`, which already uses aligned frames.

Use the same flanking passage and event class for a one-to-one match.
For speech, compare both edges and surrounding words. For a pause, compare
the remaining duration. Report partial coverage and competing matches.
A filler inside a removed conversation is not a successful passage cut.

Count confirmed matches, different boundaries, deferrals, kept candidates,
misses without candidates and cuts in demonstrably retained audio.
Report confirmed agreement per assessable Studio edit and coverage per
recoverable historical change. Give numerators and denominators. If a
denominator is zero, report no estimate. Show unknown candidate counts,
unmatched time, eligible minutes and the worst episode alongside averages.
Sample continuous passages independently of the candidates for listening.

Only try a different rule if the same kind of miss occurs in at least
two discovery episodes. Use information available before publication.
Freeze that rule and its scope before the final comparison. Reject it
if it harms protected speech or introduces new cuts in confirmed retained
passages. Report both gains and losses, including extra review prompts.
If no rule qualifies, the useful result is a measured failure and a
short set of examples, not a change to the desktop.
