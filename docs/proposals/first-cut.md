# Proposal: can Studio make a useful first cut?

Produce a playable draft in a **new project**, not a list of cuts for
the producer to approve. Start with unusually long pauses. Test isolated
hesitations and accidental repeats separately. Keep uncertain speech
intact and make it easy to hear what Studio left alone and why.

The [unattended trial](../research/first-cut.md) completed the
[goal](../goals/first-cut.md). Keep the draft separate from the manual
editor until producers have assessed both the changes and the missed edits.

## What we know

- The [episode 98 export](../research/episode-export.md) reproduced
  ten scripted edits exactly. Those choices are not editorial labels.
  The unedited mix transcript missed all eight words spoken by another
  presenter during the two mutes.
- The [event comparison](../research/prepared-events.md) found many
  more fillers and repetitions with broader rules, but unmatched prompts
  rose from one to 42 in 46 minutes. A longer review queue defeats the aim.
- The [cut safety trial](../research/cut-safety.md) showed that sound
  checks can miss a quiet reply. For manual Delete another warning costs
  the producer time. For an automatic edit, Studio can leave the passage
  alone without interrupting anyone.

## What to compare

Keep an unedited baseline and count the current markers. Compare each
method on its own before combining methods. Use existing transcripts,
per-microphone sound and the current edit engine first. Investigate
established alternatives where a measured failure warrants it.

| Event | Experiment | Reason to keep the original |
| --- | --- | --- |
| Long pause | Compare a fixed one-second remainder as a control with a duration learnt from similar gaps in that conversation. Shorten only the quiet middle. | Another microphone is active, there is too little context, or the gap contains a reaction. |
| Long hesitation | Compare the current marker range with a range supported by the sound on both sides. | A neighbouring syllable, reply or breath crosses the proposed edge. |
| Repetition or restart | Distinguish an immediate duplicate from a later second attempt. Check both occurrences and the intervening audio. | Repetition can express emphasis. Keep both attempts if the choice changes meaning or is unclear. |
| Cough or interruption | Test detection and attribution separately. Compare a one-microphone mute with leaving the sound in place on labelled examples. | The sound could be speech, laughter or an ordinary breath. Never choose a winner in overlapping speech. |

Compare pauses within one speaker's turn separately from handovers.
The old Audacity duration is a comparison, not a setting or a target.
Do not infer a cut from missing text. Check every microphone, including
ones without timed words. Keep the count-in, room tone and preamble out
of the pause statistics. Do not try to recognise the telephone call from
episode 98 or infer programme boundaries.

## Evidence for a draft

Use processed episode 98 and controlled examples for development. Reserve
the historical trios before tuning. The [earlier cue table](../research/passage-joins.md#individual-episodes)
offers three distinct tests. It does not supply verified alignment.

| Historical episodes | Count-in evidence | Use |
| --- | --- | --- |
| 70, 71, 77, 79, 81, 82, 83, 84, 85 | Matching words on all three tracks | Main comparison. Check the proposed intervals under small changes to the offsets. |
| 68, 69, 72, 74, 76, 78, 80 | One cue inferred from sound | Separate sensitivity check. Report where a cue change would expose speech. |
| 73, 75 | No usable count | Check that Studio declines shared edits without sync. Zero delay is not evidence of alignment. |

These episodes appeared in earlier experiments. They test a new editing
policy on the same show, not general accuracy on unseen podcasts. Use
the [timed conversations](../research/timing-corpus.md) to count damage
to known speech, not to decide whether a real producer wanted a cut.
Count independent conversations, not three separate examples per episode.

For each decision record the source interval, affected microphones,
evidence, action and reason. Distinguish **applied**, **review** and
**kept**. An uncertain case need not create a prompt. A private report
can explain the decisions without adding controls to the editor.

## What would change our minds?

Reject a method for the combined draft if it removes protected speech
in the controlled or independently labelled checks. A less aggressive
method that makes no edits has shown no benefit. Report both coverage
and harm, including the worst episode. Do not lower the standard to
produce an impressive example.

For later listening, include originals and edits with context, deferred
cases and continuous passages chosen independently of the markers.
Listening only to joins misses lost replies. Listening only to flagged
events misses distractions Studio never found. Ask which changes to
restore, which cuts need repair and what the producer still had to do.
Measure active review and repair time separately from computation. Only
that review can test the [ten-minute ambition](../BRIEF.md#manual-editing-and-an-automatic-first-cut).
