# Goal: compare local transcription models in Go

Build the first usable part of Jive Studio's Go transcription engine.
Use it to find out which model best preserves the words and timings an
editor needs on English podcasts, at what cost on a CPU and a GPU.

Read the [brief](../BRIEF.md#local-transcription), [design](../DESIGN.md#comparing-local-transcription-models)
and [transcription study](../research/transcription.md#how-to-run-the-trial-from-go).
Treat the published results as hypotheses, not scores for Jive Studio.

## Build the comparison into Studio

- Give the editor and a small development command the same Go entry
  point for transcribing one presenter track. Run both model families
  through it. Keep runtime-specific code out of the caller. Do not build
  a plugin loader, model browser or new editor controls.
- Compare **Cohere Transcribe 2 Nano (450M)** in verbatim mode with
  **NVIDIA Parakeet TDT 0.6B v3**. Then try **Cohere Transcribe 2 (2B)**
  through the Cohere integration. If the runtime or machine cannot run
  it, record why and what would be needed to test it.
- Keep a small catalogue in Go. Record the publisher, download source,
  revision, licence, size and supported languages for each model. Fetch
  weights directly from the source, verify their identity and reuse them
  locally. Demonstrate that a new transcription works offline after setup.
- Return the track identity, verbatim words and start and end positions
  in the original recording. Preserve missing times as unknown. Check the
  units, resampling and chunk offsets against known positions, including
  after a long gap. Do not treat tokens as words or fill a pause by
  extending the previous word. Report the timing method each runtime used.

## Run a fair comparison

Use only the three processed `testdata/LMP-98-*-LUFS-16-processed.flac`
files. Keep the tracks separate. Never upload recordings or transcripts.
Keep models, transcripts, per-word results and private references out of Git.

1. Use the same five to ten minutes for each model, then run the full
   recordings. Keep the count-in available to check navigation. Save
   the results locally so that reviewing them does not repeat inference.
2. Run on CPU first. Repeat on a supported GPU where available. Verify
   the device used rather than trusting a requested setting. Record
   hardware, threads, runtime version, weights, precision and chunking.
   Report model load time separately from warm inference, peak memory
   and total elapsed time to prepare all three tracks. Distinguish
   minutes of input audio from minutes of programme.
3. Use the [trial measures](../research/transcription.md#what-to-record-for-each-run)
   where a checked reference exists. Score word errors, missed fillers,
   repetitions, false starts and boundary errors separately. Check quiet
   replies, overlapping speech, technical names and invented words during
   quiet passages. Count untimed words even when the text is correct.
4. Without a human reference, report coverage and disagreements, not
   accuracy. Save a private list of passages with track and source times
   for listening. Include passages where both models agree or return
   nothing. Mark unverified results as unscored. Do not infer silence
   from missing text or claim that an edit sounds natural without listening.

## Evidence of completion

Provide a repeatable command for the comparison and show that changing
models needs no change to the caller. Record which runs completed, which
failed and why. If either baseline model cannot run, report the comparison
as incomplete rather than substituting published numbers.

Write the commands, aggregate results, limitations and lessons in
`docs/research/transcription-trial.md`. Link it from the brief and design.
Recommend a provisional English default only if the evidence supports
one. Explain whether acceleration or the larger model changes that advice
and what still needs a listener. Leave automatic editing, sound detection,
synchronisation and the ten-edit listening trial for later work.
