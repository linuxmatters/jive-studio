# Proposal: can we put the words on the right sound?

The [completed trial](../research/transcription-accuracy-trial.md#context-trial)
supports testing selective retries, not changing every window.

Test Nano and Cohere 2B with the same speech at different positions in
a fixed-length window. The [listening pilot](../research/transcription-accuracy-trial.md)
found words on a quiet snigger, missed count-in words and lost repetitions.
The [evidence review](../research/transcription-accuracy.md) explains why
changing the recogniser and changing the alignment are different tests.

## The completed reference

Martin labelled all 12 clips in `renders/episode-98-reference/index.html`.
His answers are in `testdata/episode-98-answers.json`. Keep the original
answers unchanged. Use the separate `results.html` to compare the saved
transcripts. Martin also checked `02-tail.wav`, the six seconds after
the original clip. Keep his answer in `02-tail.json` separate from
the original word counts.

For a fresh sample, hide model predictions and use the same instructions:

1. Write what you hear, including fillers, repeated words and mistakes.
   Mark an abandoned word with a trailing hyphen. Do not complete it.
2. Use `[quiet]` for no audible sound, `[unclear]` for uncertain speech
   and descriptions such as `[laugh]` or `[cough]` for other sounds.
   A blank is unfinished. Do not enter timestamps or suggest edits.
3. Choose **Save answers**. Keep each pack and its answers separate.
   Do not commit or upload them.

Each extract preserves the original 44.1 kHz samples. The manifest links
its ID to the source file, sample range (end exclusive) and clip checksum.
The pack intentionally includes suspected problems, agreements, no-word
windows and the familiar count-in. It is a diagnostic sample, not a blind
estimate of performance across the show. The count-in is a navigation
check, not independent evidence of recognition quality.

## First comparison

Keep the saved full-track results. As a separate experiment, give both
models 28 seconds of the same track. Start the eight-second excerpt
at six seconds in one window and at 14 seconds in the other. Both versions
include the next six seconds, enough to check the later phrase. Only
the balance of preceding and following audio changes. Compare each
model with itself before comparing models on identical samples.

Check that the whole phrase occurs once and fits inside the six-second
extension. Report missing times separately. A blank transcript over
both the snigger and the later phrase is not a fix. Check for lost
fillers, lost repetitions and missed count-in words. Keep the quiet,
mouth noise and ordinary speech examples as controls.

## What would justify another experiment?

Compare the human answers to the original full-track outputs first.
Recognising an eight-second extract afresh changes the context and is
an experiment, not a baseline. Check the edges against neighbouring
audio. Exclude ambiguous fragments from word scoring and list them.
Report unplaced words separately rather than assigning them to a clip
by guesswork. Keep `[unclear]` separate from both errors and silence.

| What the answers show | First controlled test | What would count against it |
| --- | --- | --- |
| Missing speech or words in quiet audio | Compare Parakeet's existing gap repair on and off. Retry Nano with more surrounding audio. | More invented speech, lost replies or repetitions. |
| Errors near window boundaries | Change the split points using speech evidence. Keep all original samples. | Clipped contributions, duplicated words or shifted source positions. |
| Wrong technical names | Try a vocabulary fixed independently of the answers, including absent terms. | Inserting a preferred name that nobody said. |
| Right words, wrong times | Mark a few word edges by ear and waveform. Hold the words fixed and compare alignments. | Better average error obtained by dropping hard words or boundaries. |
| Different output across builds | Change Q8_0 to F16 for the same model and passages. | Extra memory or time without fewer verified errors. |

Start acoustic checks with relative energy per track. Compare WebRTC
and Silero via the existing runtime if speech and non-speech need to be
distinguished. Keep detections separate from the words. A detector must
not suppress a quiet reply simply because it disagrees with a recogniser.

## Recommendation

The [experiment](../goals/transcription-accuracy.md) tested context first.
Defer vocabulary changes, detector selection and Parakeet gap repair.
The pilot found no missed names or verified quiet replies. Check any
proposed default on fresh passages chosen without looking at model output.
The later [ten-edit trial](../research/transcription.md#episode-98-trial)
will still need someone to listen to the joins.
