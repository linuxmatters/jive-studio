# Goal: edit, reopen and export a real episode

Completed on Linux x86-64. See the [episode results](../research/episode-export.md),
[resampler comparison](../research/resampler.md) and [Statigo trials](../research/statigo-audio.md).

Give one producer a complete speech edit in `jive-studio`. Open the
presenter recordings, act on transcript markers, save a project, reopen
it without inference and export the same edit to FLAC and WAV. Prove that
the files contain the intended samples. Then check what a local recogniser
hears across the joins. Do not wait for a producer or supply listening
judgements.

Read the [brief](../BRIEF.md), [prepared review](../research/prepared-review.md),
[join results](../research/passage-joins.md) and [cut safeguards](../research/cut-safety.md).
Apply `yagni`. Work in Go. Build on the existing desktop and session code,
not a second editor. Keep `--version` and `main.version` working. Run the
same editing and rendering code from the desktop and the automated checks.

## Open the recordings without an external media process

- Keep dropping files and passing paths. Open one FLAC or WAV per
  presenter. Use only the three processed files for episode 98. Also
  exercise a pair with different rates, names and no spoken count-in.
- Try Statigo's embedded profile for decoding and encoding. Pin the
  matching native archive. Verify the linked version. Test the installed
  application without `ffmpeg` or `ffprobe` on its search path.
- Keep the original rate for a same-rate mix. For analysis, playback and
  mixed rates, test an established non-FFmpeg resampler against
  `libswresample` as a control. Measure timing, alias rejection, tail
  loss, processing time and memory. Use one non-FFmpeg converter in the
  application. Report any shortfall rather than silently changing back.
- Use integer positions and one documented rounding rule for absolute
  boundaries. Preserve the existing 22,050 Hz session positions and
  microphone offsets. Check seeks after silence against sequential
  decoding. Do not use the preview audio to make the master.

## Make the edit portable and reversible

1. Save a named project with relative recording references, content
   checks, transcript, analysis, sync points, Start, End and edit
   decisions. Move the project and recordings together. Reopen without
   the original cache or models. Reject missing or changed audio clearly.
   Preserve the last good save if writing fails.
2. Turn a real suggestion into an explicit action. Cut a selected
   hesitation or false start across all tracks. Mute one microphone
   during an overlap without shortening the programme. Let the producer
   hear the relevant passage before and after the action. Leave other
   suggestions alone. Do not decide which restart to keep.
3. Keep transcript correction separate from audio changes. Preserve
   **Cut all voices** for speech outside the text selection. Keep exact
   waveform cuts and multi-turn Delete. Check Undo, Redo and restoring
   one edit after reopening without losing the others.

## Export and verify the result

Render the retained intervals and microphone gains from one edit plan.
Use the existing ramps only on retained samples. Write 24-bit FLAC and
PCM WAV from the same mix. Use one documented default for output rate
and headroom. Check peak levels and clipping. Never overwrite a recording
or leave a failed export looking complete.

First use controlled signals with known positions. Check independent
sync offsets, boundaries in silence, overlapping voices, adjacent cuts,
a late seek and a partial final frame. Predict the expected samples
independently of the renderer. Require exact output length, no cumulative
shift, no contribution from a muted voice in its mute and identical
decoded samples in both files. Repeat after reopening and after Restore.

Then exercise ten scripted edits on a five to ten minute passage and
render a full-length trial from a temporary episode 98 project. Include
a multi-turn interruption and a one-voice mute. Use trial boundaries,
not the producer's saved session. Compare the output with the unedited
mix from the same aligned tracks. Verify source hashes before and after.

Transcribe both mixes locally with the same model and settings. Use the
edit decisions to predict which distinctive words should disappear and
where retained speech should move. Count missing neighbours, unexpected
survivors, time errors and ambiguous matches with denominators. Report
overlaps and words already missed in the unedited mix separately. A
recognition error is not proof of a bad cut. Matching words do not prove
that a join sounds natural.

Record commands, hardware, preparation and export times, peak memory,
results, regressions and untested platforms in `docs/research/`. Prioritise
Linux and macOS. Leave a private project and exports ready for later
review. Keep recordings, transcripts, models and renders out of Git.
Do not touch the blind study or change the warning policy.

## Out of scope

- No automatic editorial decisions or tuning against unanswered listening tests.
- No music placement, recording, mastering controls, video or publishing.
- No resampler, codec profile or quality settings in the interface.
