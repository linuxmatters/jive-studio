# Goal: catch speech at risk before a transcript cut

Completed 20 December 2026. [Results and reproduction](../research/cut-safety.md).

Can Studio catch a reply missing from the transcript
without asking the producer to confirm routine cuts? Measure that first.
Use the existing **Cut all voices** confirmation only if the evidence
supports it. Never move a selected edge or choose which voice to keep.

Apply `yagni`. Start from `1c1f652`. Read the [brief](../BRIEF.md),
[passage checks](../research/passage-joins.md#speech-with-known-positions),
[word timing comparison](../research/prepared-benchmark.md) and
[event study](../research/prepared-events.md). Keep the original words,
timestamps, waveform selections, saved edits and playback behaviour.
Run Go offline on temporary sessions without a window or audio device.
Keep recordings, transcripts and individual results out of Git. Publish nothing.

## Establish what Delete misses

1. Exercise the actual transcript selection and Delete path. Compare the
   current [overlap check](../../experiments/guigui/selection.go) with a
   check for unexplained sound on another microphone. Test whether the
   relative levels on both microphones help distinguish a second speaker
   from the first speaker leaking into the other recording. Do not equate
   sound with speech or suppress an existing warning.
2. Use the [scripted pair](../research/prepared-pair.md) and controlled
   three-microphone examples. Place short replies inside the cut, across
   either edge and just outside it. Include quiet replies, laughter,
   noise, microphone bleed and silence. Repeat with missing words and
   shifted word times. Compare the same cases with exact waveform cuts.
   Treat a misplaced edge on the selected voice separately from another
   voice at risk. Neither a warning nor a fade fixes a misplaced edge.
3. Use processed episode 98 and the first two complete Map Task dialogues
   for development. The cached recordings and hypotheses are under
   `renders/prepared/events/`. Use the [human word intervals](../research/timing-corpus.md)
   for scoring only. Exclude `LMP-81s-*`. Do not infer editorial intent
   from a transcript gap, a finished mix or a prior edit.

## Decide whether to change the editor

Before scoring, record the selection rule, candidate thresholds and the
maximum acceptable cost in extra confirmations. Include ordinary passages
and multi-turn selections, not only suspected problems. Freeze the methods
before one comparison on q3ec1 through q8ec1. These conversations have
appeared in earlier studies. They are reserved for this comparison, not
fresh evidence of podcast accuracy. Report unavailable labels separately.

For each conversation, count missed replies, additional replies caught,
unnecessary confirmations and correct cuts still possible with one Delete.
Report rates per 100 selections, denominators and worst regressions.
Separate naturally missing words from deliberately removed labels.
Compare against both today's behaviour and confirming every cut. Measure
the delay from selection to decision on a full episode. Do not count a
warning as proof that a producer would have made a mistake.

Adopt a check only if it catches more genuine conflicts within the frozen
confirmation budget and preserves every existing protection. Otherwise
leave the editor unchanged. Verify that a blocked Delete changes neither
audio nor saved state. Confirmed cuts, waveform cuts, Undo, Restore and
reopening must retain their exact frames. Add no settings, new controls,
automatic cuts, model downloads or export.

Record results, reproduction commands and remaining listening questions
in `docs/research/cut-safety.md`. Update the brief and design where the
evidence changes them. Finish without waiting for a listener.
