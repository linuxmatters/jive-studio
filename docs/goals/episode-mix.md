# Goal: mix and export a complete episode in mono or stereo

Completed on Linux. See the [results and listening examples](../research/episode-mix.md).
Use the [episode mix proposal](../proposals/episode-mix.md),
[brief](../BRIEF.md) and [design](../DESIGN.md#music-and-delivery-experiments).
The speech editor and first-cut experiment at `85c09be` are the baseline.

Give one producer a working desktop workflow from a prepared conversation
to a saved episode with an intro, two transitions and an outro. Reuse the
music and voice entry cues on another project. Let the producer audition
and export either mono or stereo. Verify both layouts through the real
desktop, project and rendering paths. Leave local examples for later
listening. Finish without waiting for a producer or judging on their behalf.

## Establish the baseline

1. Work on main in Go. Apply `yagni`. Read the [export results](../research/episode-export.md),
   [Statigo findings](../research/statigo-audio.md), [SoXR comparison](../research/resampler.md)
   and [first-cut results](../research/first-cut.md). Keep the existing
   speech workflow, project compatibility and build version intact.
2. Use fresh copies under a new ignored `renders/` directory. Record
   hashes before and after. Use the processed episode 98 trio, the
   [mixed-rate pair](../research/prepared-pair.md) and generated fixtures.
   Exclude raw recordings and `LMP-81s-*`. Leave existing sessions,
   projects, listening exercises and answers untouched. Do not upload
   recordings, use hosted inference or publish anything.
3. Check for suitable local music supplied for the project. If absent,
   generate original mono and stereo examples locally with known cues,
   different channel content and fades. Do not wait for assets. Record
   which results use substitutes. Capture a speech-only reference export
   before changing the renderer.
4. Review established methods for finding a voice entry in pre-ducked
   music. Compare an estimate from the level envelope with a manual
   cue and waiting until the clip ends. Include a false fade, a quiet
   middle and a clip with no clear cue. Report errors and abstentions
   against known positions. Keep manual placement usable independently.

## Build the shortest working edit

- Let the producer assign local FLAC or WAV clips to intro, sting and
  outro roles. Set and audition a voice entry once per intro or sting.
  Reuse it across episodes. Support repeated and distinct stings,
  missing roles and different numbers of segments. Do not require a
  music setup to edit speech.
- Use Start and End for the opening and closing arrangements. Add,
  move, preview and remove a segment break from the transcript or
  waveform. Keep the first and last music samples even outside speech
  bounds. Preserve the original fades. Never duck a clip twice.
- Anchor the incoming passage to source audio. Reuse a clear gap,
  insert only the missing lead-in and shift all subsequent voices
  together. Check every microphone. Never delete a long gap, split
  overlapping speech or move a cue to a different word silently.
  Flag an unsafe break or a removed anchor for repair before export.
  Recover placement on Restore. Preserve manual cuts, mutes, corrections,
  Undo, Redo and the existing overlap warning.
- Use Guigui controls where available. Try one music waveform in both
  horizontal and vertical layouts. Keep the transcript central. Check
  navigation, seeking into music alone, cue previews and the return to
  speech. Clicking must not start playback. Leave screenshots of the
  same transition with and without the lane for comparison, not a new
  display setting.
- Save relative asset paths, content checks, cue positions, placements
  and the producer's channel choice in the project. Move it with its
  media and reopen without a cache, models or the reusable setup.
  Do not recalculate saved cues. Report missing or changed music by
  name. Protect the last good project and never silently export a mix
  with missing music.

## Render both layouts

1. Offer **Mono** and **Stereo** at export for every episode. Start with
   mono for speech or mono music and stereo for stereo music. Honour an
   explicit choice after changes and reopening. Let the producer hear
   the selected layout. Write one matching pair of 24-bit FLAC and PCM
   WAV files per export. Keep existing files safe on failure or collision.
2. Preserve music channels through embedded Statigo decoding, SoXR
   conversion and mixing. Keep presenter analysis mono. Do not call
   external media tools from Studio or use FFmpeg for rate conversion.
   Use original audio for the master, not the preview. Use the highest
   input rate among the included recordings and music.
3. Use one placement plan for preview and master. Map source frames,
   inserted time and music positions explicitly. Use integer frames
   and the existing absolute rounding rule. Preserve exact clip ends,
   including partial playback frames. Do not apply speech cut ramps
   to a continuous music bed.
4. Centre the voices. In mono add each voice once and average left and
   right music before rounding. In stereo preserve left and right and
   duplicate mono sources. Apply one constant peak reduction only when
   needed for the chosen layout. Link stereo gain. Document the maths
   and distinguish sample peaks from loudness and true peaks.

## Prove the result

- Predict the samples independently of the implementation. Include
  left-only and right-only signals, identical and opposite channels,
  simultaneous peaks, different rates, an off-grid cue and a final
  impulse. Check channel order, cancellation, peak gain, clipping,
  exact frame counts and timing. Require identical decoded samples
  from FLAC and WAV per layout. Require unchanged decoded mono samples
  from the speech-only reference.
- Verify the proposal's five-second sting with a 3.5-second cue and a
  half-second gap. Also test no gap, a longer gap and a quiet reply
  across the break. Check earlier cuts, a one-voice mute, a removed
  anchor, Restore and reopening. Require no lost or duplicated speech,
  no cumulative shift and no premature music cutoff. Compare seeks
  and previews with sequential playback, including the outro.
- Run a full episode 98 mix with two scripted breaks, an earlier cut
  and a mute. Use trial speech bounds of 113 to 2,171 seconds. Record
  the chosen points as test data, not editorial decisions. Render
  both layouts to separate destinations. Reuse the cues on the pair.
  Compare speech placement with the same edits without music.
- Run the project build, tests, race detector and lint checks. Add
  focused regression tests for critical failures. Prioritise Linux
  and macOS. State which platforms and devices were actually tested.

Record evidence, commands, elapsed time, peak memory, discrepancies
and remaining listening questions in `docs/research/episode-mix.md`.
Update the brief and design. Leave private projects, both export pairs,
screenshots and short listening comparisons with exact opening commands.
Keep all media and individual results out of Git.

Do not change the automatic first-cut rules, infer topics, add a general
mixer, expose codec or mastering controls, implement delivery integration,
record calls or publish files.
