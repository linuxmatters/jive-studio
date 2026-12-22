# Engineering documentation

For everyday use and development setup, start with the [Studio manual](../wiki/Home.md)
or [development and testing](../wiki/Development.md). This index records
the product intent, engineering decisions and evidence behind Studio.

- [Product brief](BRIEF.md): producer goals, reference workflow, acceptance criteria and open questions.
- [Technical design](DESIGN.md): current contracts, proposals and trade-offs.
- [Original assessment](ORIGINAL-ASSESSMENT.md): historical starting point for the design.

## Decisions

- [001: Build Jive Studio](decisions/001-build-jive-studio.md)
- [002: Curate the desktop model catalogue](decisions/002-curate-the-desktop-model-catalogue.md)
- [003: Use horizontal waveforms](decisions/003-use-horizontal-waveforms.md)
- [004: Reuse Encoder and Visualiser through the Statigo Go bindings](decisions/004-use-statigo-for-all-media.md)
- [005: Separate Studio from research tools](decisions/005-separate-studio-from-research.md)

## Research

The studies record methods and results against earlier revisions.
Engineering checks do not establish producer acceptance. Some of the
controls and proposals have since changed.

### Product and interface

- [Prior art](research/prior-art.md): other approaches to multi-presenter editing.
- [Guigui](research/guigui.md): interface experiments, producer reviews and desktop comparison protocol.
- [Desktop runtime](research/desktop-runtime.md): package contents, commands and measured dependencies behind the [single executable design](DESIGN.md#desktop-runtime).

### Recognition and timing

- [Transcription](research/transcription.md): local recognition candidates.
- [Transcription trial](research/transcription-trial.md): pinned runtime and model comparisons.
- [Transcription accuracy](research/transcription-accuracy.md): methods for improving recognition.
- [Accuracy trial](research/transcription-accuracy-trial.md): listening pilot.
- [Acoustic verification](research/acoustic-verification.md): word timing when recognition gets the text wrong.
- [Word alignment](research/word-alignment.md): independent timing checks.
- [Timing corpus](research/timing-corpus.md): human-labelled reference words.
- [Prepared variants](research/prepared-variants.md): alternative processing of saved transcripts.
- [Prepared benchmark](research/prepared-benchmark.md): scoring protocol, comparisons and replication.
- [Prepared alternative](research/prepared-alternative.md): independent Whisper comparison and weights.

### Preparation and review

- [Prepared pair](research/prepared-pair.md): generated mixed-rate recordings and reference cues.
- [Prepared compute](research/prepared-compute.md): preparation runtime and CPU/GPU measurements.
- [Prepared events](research/prepared-events.md): detection of speech events.
- [Prepared review](research/prepared-review.md): preparation, alignment and reopening trials.
- [Marker placement](research/marker-placement.md): read-only review and blind listening protocol.
- [Sync refinement](research/sync-refinement.md): aligning the spoken count-in.

### Safe edits and pauses

- [Cut safety](research/cut-safety.md): unlabelled replies at cut boundaries.
- [Passage joins](research/passage-joins.md): shared cuts and splice checks.
- [First cut](research/first-cut.md): reversible automatic draft.
- [Historical edits](research/historical-edits.md): comparison with published edits.
- [Silence truncation](research/silence-truncation.md): deriving silence from recordings.
- [Adaptive pauses](research/adaptive-pauses.md): pause detection without a fixed silence threshold.
- [Processed pauses](research/processed-pauses.md): pauses in processed microphone recordings.
- [Conversational timing](research/conversational-timing.md): pause treatment across speakers.

### Audio and delivery

- [Episode export](research/episode-export.md): speech edits and lossless rendering.
- [Episode mix](research/episode-mix.md): arrangement, music cues and joins.
- [Delivery](research/delivery.md): desktop export, media formats, publication templates and [bindings-only verification](research/delivery.md#bindings-only-delivery).
- [Resampler](research/resampler.md): sample rate conversion.
- [Statigo audio](research/statigo-audio.md): decoding and encoding through ffmpeg-statigo.

## Experiment protocols

These protocols describe the revisions used for the studies. Use the
linked revisions in a disposable checkout to run retired commands.
Git contains the source, not private recordings, labels or generated data.
For current commands, see [development and testing](../wiki/Development.md#verification-tools)
and the [package boundaries](DESIGN.md#application-and-verification-tools).

- [Generate a synthetic pair](research/prepared-pair.md#reproduce-the-recordings)
  and [prepare it with the research helper](research/prepared-compute.md#reproduce-the-comparison).
- [Score word timing](research/prepared-benchmark.md#reproduce-locally)
  and [reproduce the Whisper comparison](research/prepared-alternative.md#reproduce-the-independent-comparison).
- [Compare editor interactions](research/guigui.md#comparing-an-interaction)
  and [reproduce the passage joins](research/passage-joins.md#reproduce).
- [Run the first-cut experiment](https://github.com/linuxmatters/jive-studio/blob/7c21ebe/experiments/firstcut/README.md)
  and [score recognition across edits](https://github.com/linuxmatters/jive-studio/blob/62933a0/experiments/exportstudy/README.md).

Keep recordings, generated media, transcripts, listening answers and
episode screenshots outside Git and Linear.
