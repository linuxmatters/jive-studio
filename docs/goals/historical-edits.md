# Goal: find the historical edits that Studio misses

Completed on 20 December 2026. See the [results and listening examples](../research/historical-edits.md).

Compare the processed presenter tracks with the published mixes.
Where can we reliably infer that a producer changed the timeline? Which
of those changes did Studio's first cut miss? A mix is evidence of what
listeners heard, not a record of intent or the only acceptable edit.

Start with the [brief](../BRIEF.md), the [proposal](../proposals/historical-edits.md)
and the [prepared inputs](../research/historical-edits-preparation.md).
Use the frozen [first cut](../../experiments/firstcut/README.md) at
`7c21ebe` on main. Apply `yagni`. Build and run a disposable Go experiment
locally in a fresh ignored directory under `renders/`. Do not change
Studio or its defaults.

## Reconstruct the timeline without Studio's answers

1. Treat `renders/history-prep-k6B9yg6K/` as read-only. Check
   `inputs.sha256`. For episode N, use the three processed FLACs and
   sync in `voices/N/Baseline.jive` with `reference/LMPN.wav` decoded
   from the published MP3. Exclude raw audio, `LMP-81s-*`, previous
   listening packs and answers. Keep scoring files out of reconstruction.
2. Develop on episodes 70 and 80. Compare `control/LMP80.flac` with
   the MP3 of the same mix to isolate codec effects. Use the
   [scripted episode 98 mix](../research/episode-mix.md) and signals
   with known edits. Include mixed rates, overlapping voices, mutes
   versus attenuation, music, MP3 encoding and unchanged controls.
3. Map retained speech between the aligned recordings and the mix.
   Distinguish shared cuts from inserted time, programme boundaries,
   music and changes to one voice. Show uncertainty at both edges.
   Leave ambiguous passages unknown. Never use candidates to find,
   refine or select the passages to measure.
4. Apply the proposal's quantitative checks. Report failures and withhold
   scores for any inference they invalidate. Before discovery, freeze
   the reconstruction code, thresholds, exclusions and matching rules.
   For each group, save and hash the complete reference maps before
   reading any corresponding scores. Never revise a map after scoring.

## Compare whole episodes

1. Use matched episodes 71, 77, 79 and 81 for discovery. Only after
   sealing their maps, verify the relevant entries in `scoring.sha256`
   and open `scoring/N/decisions.json` and `markers.json`. Repeat this
   separation for each later group. Count only `Draft` entries marked
   `apply` as edits. Separate review, keep, markers and trial variants.
2. Compare in sync-relative source time within the common programme.
   Report by episode and event type what Studio matched, partly covered,
   missed or changed where the mix retained audio. Give denominators,
   boundary errors, unknowns and excluded coverage. Do not count missing
   evidence as agreement or a miss. Explain repeated misses using the
   frozen rules, not guesses about the producer.
3. If a miss recurs across discovery episodes, test at most one narrow
   alternative offline. Use only inputs available to Studio. Require
   positive controls and reject changes that damage protected speech,
   replies, laughter or breaths. Freeze the alternative or record why
   none qualifies before opening the final group.
4. Run matched episodes 82 to 85 once, comparing the frozen first cut
   and any qualifying alternative on the same maps. Report regressions
   without retuning. Separately test inferred sync on 68, 69, 72, 74,
   76 and 78 at the saved offsets and ±90 ms for sensitivity only.
   Do not score unaligned episodes 73 and 75.
5. After the main comparison, test episode 89 separately for sensitivity
   with the frozen methods. Check `extra.sha256` and `inferred.sha256`.
   Jive Vocals 0.8.0 processed private copies. Automatic sync declined,
   so `extra/voices/89/Baseline.jive` is unaligned. Use only the unverified
   count-in cues from the recordings in `extra/voices/89/Inferred.jive`.
   Never fit sync to the published mix in `extra/reference/LMP89.wav`.
   Test the saved offsets and ±90 ms. If unstable, report without scoring.
   Episode 89 has no archived decisions. Only after sealing the map,
   run the frozen `experiments/firstcut/cmd` on a fresh copy of the
   inferred project and its tracks. Never pool these results.

## Leave the evidence

Recheck input hashes. Keep maps, individual results and short listening
examples private. Give exact local commands to compare the original,
published and Studio passages in context. Record methods, commands,
aggregate results, limitations and listening questions in
`docs/research/historical-edits.md`, even if the controls fail. Update
the [brief](../BRIEF.md) and [design](../DESIGN.md) where the evidence
changes them. Finish without waiting for a listener. Do not infer
editorial quality, producer preferences or active editing time saved.
