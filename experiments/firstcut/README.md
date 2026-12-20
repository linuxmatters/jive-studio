# Reversible first-cut experiment

Use a prepared, synchronised project with Start and End set to exclude
setup. In the development shell, choose a **new** directory:

```sh
go run ./experiments/firstcut/cmd recordings/Baseline.jive recordings/trial
just studio recordings/trial/Draft.jive
```

This does not modify the baseline or rerun recognition. The draft refers
to the same recordings using relative paths. It contains ordinary cuts.
**Restore** beside a cut brings that passage back. Reopening never reruns
the experiment. For another comparison start from the original, not a
draft where somebody has already reviewed the edits.

Keep the neighbouring `decisions.json` private. `Trials` compares methods
independently. **Only** the `apply` entries under `Draft` were added to
the project. `review` leaves audio intact and flags a passage to audition
in the private log, not as a new desktop marker.
`keep` needs no action. Divide Start and End by 22,050 for seconds on
the aligned recording clock, not the shorter export. Speaker is zero-based
or -1 for all microphones. MuteTrack uses the project's one-based numbering,
where zero removes time from all microphones.

## Protocol fixed before the historical comparison

The trial used the [episode groups](../../docs/research/first-cut.md#evidence-for-a-draft)
and [cue table](../../docs/research/passage-joins.md#individual-episodes).
Episode 98 is development only, from 113 to 2,171 seconds. For every
historical trio with cues, start 120 seconds after the common cue and
stop 10 ms before the shortest aligned track ends. This is a consistent
test window, not a prediction of programme boundaries. Do not infer
zero offsets where cues are missing. Run the following comparisons once
after development on episode 98, controls and Map Task q1ec1 and q2ec1.

1. Count existing markers inside the bounds. Compare leaving everything
   alone with removing the exact range of each hesitation (`marker`) and
   with reducing clear pauses to one second (`fixed`). Neither control
   can add a cut to the draft.
2. For pauses, merge all timed word intervals. Count gaps over one second.
   Require speech at both sides reaching -35 dBFS within 400 ms. Apart
   from 50 ms at each edge, every microphone must stay below -50 dBFS.
   Review clear waits over three seconds. For `context`, group clear gaps
   of 200 ms to three seconds by speaker within a turn and pool handovers
   separately. Require eight observations. Shorten gaps above the upper
   quartile plus 1.5 times the interquartile range. Keep the upper quartile
   duration or 400 ms, whichever is longer. Both methods take the middle
   only if it and 150 ms on each side stay below -70 dBFS on every track.
3. For `isolated`, require a marked hesitation with a single continuous
   sound of at least 400 ms at or above -60 dBFS. Both edges must agree
   within 40 ms. Include 30 ms of quiet either side. Require measurements
   and no neighbouring words within 140 ms of the marker. On all other
   microphones require no words and levels below -70 dBFS within 230 ms.
   Missing word times veto this edit.
4. Never remove a repetition, choose an attempt, or mute a reaction.
   Review separated three-word immediate repeats without competing sound
   and valid later restarts of at least six words. Keep other repeats.
   Compare short untranscribed bursts separately against human labels.
   No burst changes the podcast. Keep 100 ms around producer edits,
   corrections and earlier automatic decisions.
5. Require correct positive controls. Disqualify a method that cuts any
   protected word, breath, laugh or reply on known cases or the six
   reserved Map Task dialogues. Allow only the intended filler on its
   own microphone. Report partial targets and gaps in annotation. Zero
   applications do not confirm safety. Do not tune on reserved results.

In the historical trial, check each proposed deletion against other
microphones at the recorded offsets and with each cue shifted by 90 ms
either way. Count competing timed words and sound at or above -70 dBFS
separately. For pauses check all microphones. For a hesitation also
report what happens if its own cue moves without recalculating the cut.
Do not treat levels or recogniser words as independent human labels.

Check determinism, saved state and source hashes across the corpus.
Render paired FLAC and WAV mixes and repeat local recognition on episode
98, matched episodes 70, 71 and 77, and inferred episode 68. Compare
with the [export scorer](../exportstudy/README.md) and independent sample
reconstruction. Check Restore and late seeks in the desktop. A bad sample
or a changed manual decision fails the trial. Report coverage, failures
and listening questions even if there is no qualifying method.
