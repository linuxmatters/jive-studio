# Episode 98: local transcription in Go

**Nano was the initial recommendation for the listening trial.** On this
workstation it prepared all three recordings in 88 seconds on CPU and
43 seconds on the Radeon. Cohere 2B found more count-in words and returned
fewer long word spans. The comparison did not establish which needed
fewer repairs.

19 December 2026. These results compare local builds, not just the
underlying models. See the [prior research](transcription.md) and the
later [human-checked pilot](transcription-accuracy-trial.md) and
[reserved-dialogue benchmark](prepared-benchmark.md).

## Model choices for the desktop

21 December 2026. The [initial desktop catalogue](../decisions/002-curate-the-desktop-model-catalogue.md)
includes Cohere Transcribe 2 2B and Nano. Keep 2B as the provisional
default and offer Nano as the smaller, faster choice. The default is
a recommendation, not an accuracy ranking or a runtime decision.

| Q8_0 model | Download | Episode 98 CPU / Radeon | Both word edges within 100 ms, first comparison / replication |
| --- | ---: | ---: | ---: |
| Cohere Transcribe 2 2B | 2.31 GB | 292 / 84 s | 205/233 and 387/459 |
| Cohere Transcribe 2 Nano | 504 MB | 88 / 43 s | 214/233 and 373/459 |

The times cover three processed tracks on one Ryzen AI Max+ 395
with a Radeon 8060S. The [word edge results](prepared-benchmark.md) use
different English conversations. The lead changed between samples.
Only 2B found the shared count-in on all three episode tracks. The
[listening pilot](transcription-accuracy-trial.md) was too small to grade
spelling accuracy. Parakeet TDT v3 placed both edges on 68/233 words
in the first comparison. Keep it out of the initial editing choices.

The [catalogue](../../internal/transcription/catalogue.go) pins model
sizes, sources, revisions and checksums. It lists 14 languages for both
Cohere models. The files are cstr conversions. The [recogniser](../../internal/transcription/crispasr.go)
requests English. Distinguish the import language from model capabilities.
Use relative speed
on named hardware and separate evidence for wording and timing rather
than importing dictation grades from [Handy](https://handy.computer/).

### What the model picker should explain

At `b334f24` the [Models view](https://github.com/linuxmatters/jive-studio/blob/b334f249bd14815e7d7877cf5dcaf0e32d46386c/experiments/guigui/models.go)
contains fixed trial results. A first-time user sees the same figures
as someone who has edited several episodes. They are not measurements
of the local computer, a forecast or a score for the open project.

- **2B:** recommend it for the first edit. It found the shared count-in
  on all three episode tracks and returned fewer long word spans. That
  does not establish better spelling.
- **Nano:** choose it for a smaller download, less memory and faster
  preparation. On the trial CPU it took 88 s rather than 292 s for the
  [same three tracks](#cost-of-preparing-an-episode).
- **Trial details:** the [119-word pilot](transcription-accuracy-trial.md)
  counted substitutions, omissions and additions. The [timing study](prepared-benchmark.md)
  counted words with both edges within 100 ms of independent labels.
  Neither trial justifies a single accuracy grade. Put the samples,
  hardware and limitations in the details for each model.

Give each model its own list of advertised languages, using full names.
Show the actual recognition language with the import or project, not
in a blanket warning. If verified weights are missing, open the chooser
with the import pending. Resume only after the chosen model verifies.
Do not prompt when opening a prepared project.

### Picker checks after b334f24

The revised dialogue groups installed and available models over the
current screen. Like Handy, it keeps the recommendation and action
beside the model. Each details row names its source, licence and
languages. The trial figures are labelled separately from the English
import setting and the saved project's recognition record.

On Linux x86-64 a local HTTPS mirror supplied the pinned files for both
models. We cancelled a download, retried, tested a corrupt file and
blocked network access. A pending import resumed after verification.
With both models installed, switching and confirming removal left the
prepared project unchanged. In empty profiles with only the selected
weights, the packaged desktop prepared and saved a fresh pair with
each model offline. Both runs confirmed Vulkan compute on the Radeon
8060S. These are workflow checks, not new model scores.

### Production review after f208b6a

22 December 2026. **Transcription models** opens the same local chooser
from the opening dialogue and Show. The waveform icon distinguishes
it from **Podcast profiles**. At 940 × 560, 1150 × 760 and 1640 × 940
closing either dialogue returned focus to the button that opened it.
With network access blocked, the Linux package used Nano to prepare a
new FLAC and WAV pair. A separate configuration with no model opened
the saved edit. This checks the workflow, not recognition accuracy.

### Packaged imports

21 December 2026. The [Nix package](../../nix/package.nix) supplies
CrispASR 0.8.61 and the [preparation command](https://github.com/linuxmatters/jive-studio/blob/b334f249bd14815e7d7877cf5dcaf0e32d46386c/cmd/transcribe/main.go).
The desktop no longer builds the [trial helper](https://github.com/linuxmatters/jive-studio/blob/b334f249bd14815e7d7877cf5dcaf0e32d46386c/experiments/transcription/prepare.sh)
at import. The [cache](../../internal/review/cache.go) identifies recordings,
not the currently selected model.

**Desktop review after `e5fe701`, Linux x86-64:** the installed package
prepared the two synthetic recordings in an empty session cache using
local weights, with network access blocked and no developer tools on the
search path. CrispASR 0.8.61 reported Vulkan compute on the Radeon
8060S with Cohere 2B and Nano. With Vulkan disabled, Nano used the
CPU. All three runs returned 77 and 90 timed words. The editor showed
both microphones awaiting sync and saved the project. Models showed
the active recogniser in Show. This checks the import path, not
recognition accuracy or Apple silicon.

- **Linux x86-64:** the installed desktop ran in clean profiles without
  Go, a checkout or user tools on the search path. Each model prepared
  a synthetic 48 kHz and 44.1 kHz pair on the Ryzen CPU. Both returned
  77 and 90 timed words respectively. Saved records included the model,
  pinned revision, runtime, English language and device. Both played
  through an isolated PulseAudio sink. The monitor captured stereo
  at 44.1 kHz with a peak of -0.6 dB.
- **CPU requirements:** the host supports AVX-512. Under QEMU 11.1.2
  emulating Haswell without AVX-512, Nano processed two 11 s clips
  and 2B processed two 4 s clips. Each returned 12 and 13 timed words.
  Masking AVX2 blocked setup before download. This is not a speed test.
- **Acceleration:** with IP sockets blocked, both models prepared new
  recordings with confirmed Radeon 8060S Vulkan compute. Nano recorded
  1,371,210,823 ns on the compute engine. Device detection alone does
  not count. The helper retries on CPU if acceleration fails.
- **Models:** separate empty profiles downloaded only the selected
  model. Both SHA-256 checks passed. Cancelling 2B left no active
  selection or partial weights. Retry resumed the import. A same-size
  corrupt file failed verification. Switching to Nano and removing 2B
  preserved the saved correction, project and recording hashes.
  The moved project opened offline without weights or a recogniser.
- **Apple silicon and Linux ARM64:** Nix evaluated the package definitions.
  We did not build or run the applications on these platforms.

These checks establish setup and playback, not recognition quality.
The measurements below describe the original trial builds.

## Original comparison protocol

The aim was to use one Go entry point for the editor and development
command, with a small catalogue rather than a plugin loader, model
browser or new controls. The candidates were Cohere Transcribe 2 Nano
(450M, verbatim), NVIDIA Parakeet TDT 0.6B v3 and Cohere Transcribe 2
(2B) through the same Cohere integration. If a baseline could not run,
the comparison was to remain incomplete rather than substitute published
numbers.

The comparison required five to ten minutes of identical samples per
model, then full processed episode 98 tracks, CPU first and a verified
GPU where supported. It required verified model identity and offline
operation after setup, track identity, verbatim words and original
source positions, with unknown times preserved. Audio, model weights,
reference annotations, transcripts and per-word output stayed local
and out of Git. The original [scoring measures](transcription.md#what-to-record-for-each-run)
included fillers, unfinished words, repetitions, quiet replies, overlap,
technical names and invented speech. With no human reference the trial
reported coverage and disagreements, not accuracy. Listening samples
included empty outputs and agreements, not just suspected errors.
Automatic edits, sound detection, synchronisation and the ten edited
joins were outside this comparison.

## What matters to the editor

Keep the waveform handle for refining an existing cue. Around the shared count-in, a transcript
search for "four" does not always find all three presenters. The lead
presenter also says the word earlier. A search result is not a sync point
until the editor checks which occurrence it is. If the recogniser misses
the cue, choose another common spoken word and refine the point by ear.
Without any timed word on a microphone there is no initial sync target.
Studio names that microphone and leaves its cue unset. It does not
substitute silence, the first sample or another presenter's timing.

Keep the original recordings. Even when the runtime supplies a start and
end for every word, a single word can span seconds of quiet audio. Never
interpret the end of a word as the start of a safe cut.

## Cost of preparing an episode

All twelve runs completed offline after setup. Times below are seconds
for all three tracks on the first pass. Load measures opening a fresh
session after verifying the cached weights. Inference excludes decoding
the FLACs. Warm is the portion of inference spent on the second and third
tracks with the model already in use. Total includes verification, loading,
audio decoding, inference and saving the transcripts. It excludes initial
downloads, the build and review.

| Complete recordings | Load | Inference | Warm (tracks 2 and 3) | Total | Peak RSS (MiB) |
| --- | ---: | ---: | ---: | ---: | ---: |
| Nano CPU | 0.269 | 86.84 | 60.21 | 88.37 | 1,552 |
| Parakeet CPU | 0.032 | 434.64 | 282.24 | 436.15 | 1,936 |
| Cohere 2B CPU | 0.983 | 288.78 | 178.93 | 292.20 | 4,459 |
| Nano Vulkan | 0.125 | 42.03 | 30.21 | 43.48 | 1,085 |
| Parakeet Vulkan | 0.181 | 104.21 | 66.12 | 105.77 | 1,045 |
| Cohere 2B Vulkan | 0.431 | 81.53 | 47.73 | 84.08 | 2,307 |

| First six minutes per track | Load | Inference | Warm (tracks 2 and 3) | Total | Peak RSS (MiB) |
| --- | ---: | ---: | ---: | ---: | ---: |
| Nano CPU | 0.258 | 14.92 | 10.60 | 15.71 | 1,007 |
| Parakeet CPU | 0.031 | 65.25 | 38.75 | 65.84 | 1,357 |
| Cohere 2B CPU | 1.038 | 44.33 | 30.38 | 46.73 | 4,459 |
| Nano Vulkan | 0.139 | 7.38 | 5.15 | 8.02 | 580 |
| Parakeet Vulkan | 0.173 | 17.66 | 10.74 | 18.40 | 721 |
| Cohere 2B Vulkan | 0.433 | 11.12 | 8.03 | 12.83 | 2,307 |

Peak resident memory (RSS) is the Linux process high-water mark
(`VmHWM`). It does not include separate FFmpeg processes or all GPU
allocations. Do not use it as a minimum memory requirement. The machine
was in ordinary use, not reserved for benchmarking.

Nano processed 73.7 track minutes per minute on CPU, or about 24.6
minutes of conversation. On the Radeon those figures rose to 149.8
and 50.0. These use the longest recording as a proxy for programme
length, not the sum of simultaneous speakers. The GPU made 2B about
as quick as Nano on CPU. It did not change which model was quickest.

I checked the loaded libraries and restricted Vulkan to the Radeon
driver. The runtime listed one device. The Linux driver reported
compute activity on `amdgpu` at `0000:c9:00.0` in every accelerated
process. For the full runs the compute counters reached 18.88 seconds
for Nano, 31.53 for Parakeet and 53.58 for 2B. This confirms GPU work,
not that every operation ran on it. The CPU build had no Vulkan backend.
The socket filter denied a separate test socket with `EPERM`. Inference
still ran on fresh processes with that filter in force.

### Repeatability

I repeated the complete comparison with `just transcription-trial`. All
36 transcripts matched the first pass on the same device, including
word times and unknowns. All 12 review CSVs had the same rows.
No model run failed. The biggest change in elapsed time was Parakeet
on CPU, from 436.15 to 414.83 seconds for the complete recordings.
Treat the timings as observations on this machine, not model ratings.

The first pass used Go 1.27.4. The project vulnerability check flagged
the HTTP client used to download models. I set the preferred toolchain
to Go 1.27.5 and used it for the repeat. The repeat also included two
checks added during the trial. Reject a native result with no segments
rather than recording a failed encode as empty audio. If the aligned
words omit part of the text, keep the complete text untimed.

## Reproduce the comparison

Run this historical protocol from [revision 34a7284](https://github.com/linuxmatters/jive-studio/tree/34a7284) in a disposable checkout. The three-model trial, including the explicit model fetch command, has been retired. For current checks, see [verification tools](../../wiki/Development.md#verification-tools).

For desktop use, [download models in Studio](../../wiki/Getting-Started.md#choose-a-transcription-model).
This research comparison also needs Parakeet, which is not in the
desktop catalogue. The research command below explicitly requests all
three trial models. It skips verified files. Run it only for this study,
from Bash in the project development shell:

```sh
(
    export CGO_CFLAGS="-I$JIVE_STUDIO_CRISPASR/include ${CGO_CFLAGS-}"
    export CGO_LDFLAGS="-L$JIVE_STUDIO_CRISPASR/lib $(<"$JIVE_STUDIO_CRISPASR/lib/ldflags") ${CGO_LDFLAGS-}"
    go run -tags "$JIVE_STUDIO_TAGS" ./cmd/transcribe fetch
)
```

Run the comparison with the installed weights:

```sh
just transcription-trial
```

The [trial script](https://github.com/linuxmatters/jive-studio/blob/ba9a87748ec7aceffa1f070ea20e126f8cbc5582/experiments/transcription/trial.sh) needs the
three processed episode 98 FLACs in `testdata/`. It uses the Linux x86-64
AVX-512 build and repeats the runs with Vulkan on this machine's Radeon
driver. It uses Go with CGO, Statigo, GitHub CLI, Bash, Python 3 to write
the socket filter, and `setpriv` to apply it. It does not send audio or
transcripts to a service.

The script checks the runtime archives and builds the research command.
It does not download models. The [Go catalogue](../../internal/transcription/catalogue.go)
pins the download URLs, revisions, sizes and SHA-256 digests. It records
the original publishers, licences and advertised languages. We tested
English only. The trial uses the [Studio model directory](../../wiki/Getting-Started.md#choose-a-transcription-model).
It stores the unpacked libraries in `bin/asr/` and prints the private
results directory under `renders/`.

After setup, the following commands use the same entry point. The
`review` command reads the saved transcripts without running inference.

```sh
cpu="$PWD/bin/asr/avx512/libcrispasr-linux-x86_64-avx512"
export CGO_CFLAGS="-I$cpu/include" CGO_LDFLAGS="-L$cpu/lib"
export LD_LIBRARY_PATH="$cpu/lib:$(dirname "$(g++ -print-file-name=libstdc++.so.6)"):${LD_LIBRARY_PATH:-}"
export OMP_NUM_THREADS=8 OPENBLAS_NUM_THREADS=1
out=$(mktemp -d renders/passage-XXXXXXXX)
for id in nano parakeet cohere; do
    bin/transcribe -limit 6m "$id" "$out" testdata/LMP-98-*-LUFS-16-processed.flac
done
bin/transcribe review "$out" testdata/LMP-98-*-LUFS-16-processed.flac
go -C experiments/guigui test -tags crispasr -run TestCountIn -count=1 .
```

The [editor check](https://github.com/linuxmatters/jive-studio/blob/ba9a87748ec7aceffa1f070ea20e126f8cbc5582/experiments/guigui/transcription_test.go) loads
one track through the same Go package and checks where the existing caret
lands at 64.95 seconds. It does not run the synthetic example's automatic
cuts on a real recording. The prototype still opens its original example.

## Inputs and runtime

Use the first six minutes of each track, including the count-in, then
the three complete tracks. The [source inventory](transcription.md#local-check)
gives 108.54 track minutes for about 36 minutes of conversation. The
tracks are independent and not yet synchronised. We do not know the
duration of the final edit.

- **Machine:** AMD Ryzen AI Max+ 395, 16 cores, 32 hardware threads,
  125 GiB of system memory visible to Linux. Radeon 8060S integrated
  graphics, Mesa RADV 26.3.2. Eight inference threads, OpenMP limit
  set to eight and OpenBLAS set to one.
- **Runtime:** [CrispASR 0.8.61](https://github.com/CrispStrobe/CrispASR/releases/tag/v0.8.61),
  C session interface. All three models use cstr's Q8_0 conversions.
  Run one process per model, load once and reuse the session for Mark,
  Martin and Popey in that order. No vocabulary prompts or separate aligner.
- **Audio:** FFmpeg 9.0.2 decodes a mono 16 kHz float copy of each
  44.1 kHz source. Go selects the quietest 100 ms block in the last
  five seconds of each 30-second window and splits at its centre. The
  final window uses the remaining samples. No overlap, skipped gaps or
  removal of sound. Both models receive the same samples.
- **Times:** Read words, not tokens, from the [session interface](https://github.com/CrispStrobe/CrispASR/blob/v0.8.61/src/crispasr_c_api.cpp).
  Convert centiseconds to milliseconds and add the window's start
  sample divided by 16 samples per millisecond, once. Do not add the
  segment offset again. Leave unusable intervals untimed.

| Model | Download | Timing method |
| --- | ---: | --- |
| Cohere Transcribe 2 Nano, 450M | 504,498,240 bytes | Verbatim. [80 ms alignment with 10 ms boundary refinement](https://github.com/CrispStrobe/CrispASR/blob/v0.8.61/src/cohere_v2.cpp#L2269-L2275). |
| NVIDIA Parakeet TDT 0.6B v3 | 674,342,336 bytes | [Group subword emissions and predicted durations into words](https://github.com/CrispStrobe/CrispASR/blob/v0.8.61/src/parakeet.cpp#L4378-L4471) on 80 ms frames. The runtime also retries gaps. |
| Cohere Transcribe 2, 2B | 2,313,732,064 bytes | Same verbatim and boundary settings as Nano. |

Frame spacing describes the runtime output, not its accuracy.

## Check the source clock

I used FFmpeg's `silencedetect` to compare the longest interval below
-60 dBFS on each original and resampled track. The threshold is a
measurement aid, not a proposed setting or a test for speech.

For the current pipeline, use [media.Load](../../internal/media/working.go)
at 44,100 and 16,000 Hz for each processed track. Find the longest run of
at least one second with absolute sample values below 0.001. Divide the
start and exclusive end sample by the rate and compare both edges.
The table records the original trial, before the switch to SoXR.

| Track | Original interval (s) | Length (s) | Larger of the two shifts after resampling (ms) |
| --- | ---: | ---: | ---: |
| Mark | 184.534 to 288.184 | 103.650 | 0.021 |
| Martin | 1,680.337 to 1,722.975 | 42.638 | 0.038 |
| Popey | 1,094.822 to 1,157.191 | 62.369 | 0.049 |

The resampling check tests the audio clock, not the word boundaries.
I also extracted window 13 of Mark's resampled track, after the longest
quiet interval. It spans samples 5,665,600 to 6,103,200 at 16 kHz
(354.10 to 381.45 seconds, end exclusive). I checked that the decoded
float samples were identical and transcribed that window alone on CPU.
Adding 354,100 ms to both ends reproduced the full run's text and times
exactly for Nano (7 words), Parakeet (8) and 2B (7). That checks the
offset, not whether the models heard the right words.

## Listening evidence

The original trial had no checked transcript or hand-timed reference.
The [listening pilot](transcription-accuracy-trial.md) later checked
12 extracts against these saved results. Neither a larger word count
nor two models agreeing establishes what the presenter said.

The development command saves a JSON transcript per track and model.
The review CSV groups timed words by start in five-second windows. It
compares lower-case words without surrounding punctuation. A small time
shift across a window boundary can create two disagreements. Two empty
results mean neither model placed a word there, not that the track is
silent. An untimed word stays in the JSON but has no window.

The first six minutes supplied a useful navigation test. Between 64 and
66 seconds, these were the reported intervals for "four" on CPU, in
seconds from the start of each file:

| Track | Nano | Parakeet | Cohere 2B |
| --- | ---: | ---: | ---: |
| Mark | 64.58 to 65.37 | Not found | 64.66 to 64.74 |
| Martin | 64.75 to 65.16 | 64.60 to 65.72 | 64.55 to 65.17 |
| Popey | Not found | Not found | 64.48 to 65.20 |

Even where both Cohere models found the same word on Mark's track,
one gave it 790 ms and the other 80 ms. Finding the right text and
selecting the right audio are different tests.

### Full recordings

| Run | Words | Untimed | Windows with words | Fillers | Consecutive repeats | Longest word (s) | Words wholly inside quiet intervals | Words spanning at least 1 s of quiet |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Nano CPU | 5,721 | 0 | 489 | 58 | 89 | 25.13 | 5 | 5 |
| Parakeet CPU | 5,759 | 6 | 489 | 68 | 78 | 26.32 | 11 | 29 |
| Cohere 2B CPU | 5,709 | 0 | 482 | 60 | 78 | 5.94 | 1 | 1 |
| Nano Vulkan | 5,720 | 0 | 489 | 58 | 89 | 25.13 | 4 | 5 |
| Parakeet Vulkan | 5,766 | 15 | 488 | 66 | 78 | 27.04 | 10 | 29 |
| Cohere 2B Vulkan | 5,709 | 0 | 482 | 60 | 78 | 5.94 | 1 | 1 |

Fillers count literal "um", "uh", "er" and "erm". A repeat is the
same normalised word twice in succession on one track. Neither count
distinguishes a mistake from an intentional repetition. Quiet intervals
use the original samples and the one-second minimum above. The two
quiet columns can overlap. A word in a quiet interval can indicate a
timing error or invented text. Only a listener can distinguish them.

| Window comparison | Same non-empty words | Different | Both empty |
| --- | ---: | ---: | ---: |
| Nano and Parakeet, CPU | 212 | 290 | 802 |
| Nano and 2B, CPU | 414 | 78 | 812 |
| Nano and Parakeet, Vulkan | 210 | 291 | 803 |
| Nano and 2B, Vulkan | 415 | 77 | 812 |

Changing device changed the normalised words in 3 of 1,304 windows
for Nano, 6 for Parakeet and none for 2B. This comparison does not
require identical timings within a window. Keep the original transcript
with the edit rather than assuming another computer will recreate it.

On the shorter passage the devices agreed on all 216 windows per model.
Nano, Parakeet and 2B returned 799, 798 and 785 words respectively,
none untimed. Nano disagreed with Parakeet in 48 windows and with 2B
in 19. A short trial alone would have missed device differences and
words without usable times.

### What still needs a listener

Use the private review CSVs to sample agreements as well as disagreements.
The original run also has a local `listen.csv` per device. It points
to the count-in, long gaps, suspicious times, likely technical names,
fillers and possible restarts. These are listening prompts, not labels.

On CPU, 13 windows contained a term from a short list of technical
names such as Linux and Ubuntu. Nano and Parakeet disagreed in 7 of
those windows, Nano and 2B in 2. The disagreement can be anywhere in
the window, not necessarily in the name. The same comparison found
42 and 9 disagreements in 63 windows with fillers. In 70 windows with
adjacent repeated words or a trailing dash it found 50 and 18.
These sets overlap. The similar Cohere outputs are not independent
evidence of correctness.

I checked for short, low-level sounds independently of the recognisers.
Between two quiet intervals I looked for 0.2 to 1.5 seconds of audio
whose loudest 100 ms block had a root mean square level from -45 to
below -23 dBFS. I used FFmpeg `asetnsamples=n=4410:p=0` and
`astats=metadata=1:reset=1` on each original track. Of 19 candidates,
Nano placed a word start in two on both devices. Parakeet placed one
in one candidate on Vulkan only. The larger Cohere placed none.
Listen for replies, breaths and other sounds before interpreting this.

Check the overlap on "four", then listen to the candidates for false
starts, missed replies, technical names and invented speech. Without
independent annotations we cannot report word error rate, recall, onset
or end errors, or the number of natural joins. The [ten-edit trial](transcription.md#episode-98-trial)
should measure those last two questions separately: how close the
boundaries are and whether the edit sounds right.
