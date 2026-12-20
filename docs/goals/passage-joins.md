# Goal: make shared passage cuts safer

Completed 20 December 2026. [Results and reproduction](../research/passage-joins.md).

Reduce abrupt changes at a join without changing
what the producer selected or moving one presenter against another.
Prove that preview, playback and the saved edit agree to the sample.

Apply `yagni`. Read the [brief](../BRIEF.md), [editing trial](../DESIGN.md#proposed-first-proof-of-concept-edit-a-real-conversation)
and [controlled pair](../research/prepared-pair.md). Run the Go editing
and playback paths offline, without a window or an audio device. Use
temporary sessions. Leave real sessions, recordings and transcripts intact.
Keep media and private results out of Git. Publish nothing.

## Compare the same cuts

1. Use processed episode 98 for development. Reserve other complete,
   independently recorded episodes before choosing parameters. Exclude
   `LMP-81s-*`. Sample pauses, false starts, short replies, overlaps and
   loud edges. Record the selection rule and freeze the methods before
   scoring the reserved episodes once. Report missing material rather
   than counting another passage from the same episode as independent.
2. Construct examples with known sample positions, unequal starts,
   different sample rates and a second voice crossing a cut. Mark what
   must disappear and what must survive. Test inaccurate word times
   separately from exact waveform selections. Do not guess where to
   edit a telephone call or infer intent from transcript gaps or a mix.
3. Compare a hard splice, the current path if different, short fades
   and a search for a quiet boundary across all microphones. Reject
   changes that move an explicit edge, remove extra speech, reintroduce
   deleted samples or alter duration. Report conflicting replies inside
   a shared cut separately. Do not choose which voice to keep.

## Check the result

Derive expected samples independently from the retained source intervals.
Check repeated and adjacent cuts, seeks across joins, programme limits
and a changed sync point. Compare each track and the mix with the expected
clock, transcript, playhead and waveform peaks. Restore an earlier cut
without losing later edits. Save, close and reopen without inference.
Verify the sync-relative cuts and repeat the checks after reopening.

Report sample jumps, local energy changes and clipping per track and in
the mix. Include worst regressions, unchanged cuts and counts per episode.
Score lost or leaked speech only where the reference establishes it.
Measure edit-to-preview latency, playback cost, peak memory and reopening
against the baseline. Do not equate these with active editing time.

Fix proven clock or restoration defects. Adopt a join change only if it
reduces discontinuities on held-out recordings without breaking the checks.
Otherwise retain the baseline. Record the comparison, reproduction commands
and unresolved listening checks in `docs/research/passage-joins.md`.
Leave naturalness and editorial intent unscored. Finish without waiting
for a listener. Do not add interface controls, transcription or export.
