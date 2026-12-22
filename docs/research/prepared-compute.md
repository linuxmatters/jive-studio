# Local transcription for prepared review

On this Linux workstation the Radeon prepared the two synthetic microphones
in 3.62 seconds. The CPU took 8.27 seconds. Use the Radeon here when the
driver check passes. Keep the saved transcript rather than regenerating
it on another device. The two runs returned identical text for all 167
words, but two starts and four ends differed by 10 to 40 ms.

The [synthetic pair study](prepared-pair.md) records the exact source
cue positions and the review markers both runs produced.

## What the timings cover

On 20 December 2026 I ran the [preparation helper](https://github.com/linuxmatters/jive-studio/blob/dbd16e058314efd0458c454eb0c64f148785645a/experiments/transcription/prepare.sh)
first on Vulkan and then CPU, using the same
[generated pair](prepared-pair.md#reproduce-the-recordings).
The 61.25 and 62.10 second recordings contain 123.35 seconds of audio in
total. They test the preparation path, not accuracy on natural speech.

| Device | Model load (s) | Inference (s) | Helper wall time (s) | Peak RSS (MiB) |
| --- | ---: | ---: | ---: | ---: |
| Ryzen AI Max+ 395, AVX-512 | 1.105 | 5.671 | 8.266 | 4,459 |
| Radeon 8060S, Vulkan | 0.508 | 1.720 | 3.622 | 2,308 |

Wall time includes the cached Go build, device selection, verification
of the local weights, one model load, decoding both tracks, inference
and saving both transcripts. It excludes waveform and marker analysis
and opening the desktop. Peak RSS is the recogniser's Linux `VmHWM`,
not the sum of child processes or GPU allocations. Other experiments
shared the workstation. In a second pass, wall times rose to 4.97 seconds
on Vulkan and 9.60 seconds on CPU. Both regenerated recordings and all
four transcripts matched their first passes byte for byte on each device.

The Vulkan run found one device. The recogniser's `amdgpu` file descriptor
at `0000:c9:00.0` recorded 1,071,226,290 ns of compute work. This confirms
GPU use, not that the entire pipeline ran on the GPU. Hiding the driver
selected the CPU libraries, which have no Vulkan backend.

## Reproduce the comparison

Run this historical protocol from [revision 34a7284](https://github.com/linuxmatters/jive-studio/tree/34a7284) in a disposable checkout. The current [offline helper](../../wiki/Development.md#synthetic-recordings-and-offline-preparation) uses the pinned static runtime instead of the cached trial archives.

Use the development shell with Go 1.27.5, CGO, Python 3
and `setpriv`. The research helper needs the
[trial's cached CrispASR 0.8.61 runtime](transcription-trial.md#reproduce-the-comparison)
under `bin/asr/avx512/` and Cohere Transcribe 2 2B Q8_0 weights in the
[Studio model directory](../../wiki/Getting-Started.md#choose-a-transcription-model).
It verifies those weights locally and uses eight threads.
It does not run the trial or download anything. The Vulkan path also
needs `bin/asr/vulkan/` and the workstation's RADV driver. The development
shell now supplies `vulkaninfo` and the loader path directly through
`JIVE_STUDIO_VULKAN_LIB`. A missing driver, failed probe or absent Vulkan
build leaves the CPU path selected.

To repeat the device measurements, first
[generate the recordings](prepared-pair.md#reproduce-the-recordings)
from the repository root in Bash, keeping the same `out` variable.
Then run:

```sh
mkdir "$out/auto" "$out/cpu"
tracks=("$out/pair/fern.wav" "$out/pair/moss.wav")
time bash experiments/transcription/prepare.sh "$out/auto" "${tracks[@]}" 2>"$out/auto.log"
time VK_DRIVER_FILES=/dev/null bash experiments/transcription/prepare.sh "$out/cpu" "${tracks[@]}" 2>"$out/cpu.log"
```

The helper needs a new empty directory. It writes `0.json`, `1.json`
and so on in input order, keeping the original basename in `Track`.
It prints the index after saving each file. Diagnostics go to stderr.
Two different extracts with the same basename and spaces in their
paths kept their distinct durations and produced two progress lines.
A missing input returned a non-zero status without reporting completion.
The Linux x86-64 socket filter in `offline.bpf` denied a separate test
socket with `EPERM`. The build, probe and transcription ran under that filter.

## Static recognition comparison for 0.1.0

The earlier AVX-512 comparison above is not the release baseline. The
Linux release archive from Builder run 51094553828 (Studio `b6b2f57`)
contains the AVX2 CPU recogniser. The Nix development shell at that
revision supplied the shared Radeon build. Both use CrispASR 0.8.61.
The static study uses the pinned [CrispASR and GGML sources](../../packaging/crispasr.sources)
and the same AVX2, FMA and F16C instructions on every Linux candidate.

The workstation has an AMD Ryzen AI Max+ 395 (16 cores, 32 threads) and
Radeon 8060S with the Mesa 26.3.2 RADV driver and Vulkan loader 1.4.363.0.
The local kernel is Linux 7.3.7.
We used Go 1.27.5 and GCC 16.2.0 for the static builds. The upstream
shared CrispASR files report GCC 11.4.0. Disassembling
`ggml_cpu_has_bmi2` confirms BMI2 in both shared builds, which the
static candidates disable to avoid requiring BMI2 on the desktop.
The comparison to the distribution includes these two changes. The
static omission comparisons hold the compiler and CPU features constant.
GGML BLAS was off in the shared CPU and
Vulkan distributions and in the static candidates. CrispASR uses BLAS
independently of GGML.

Each run starts a fresh process for one model, loads it once and prepares
both source tracks (123.35 seconds of audio). The catalogue verifies the
Q8_0 weights from disk before each load. Both weight files also matched
the size and SHA-256 in the [model catalogue](../../internal/transcription/catalogue.go).
The inputs and weights are unchanged. Recognition uses eight threads,
`OMP_NUM_THREADS=8` and
`OPENBLAS_NUM_THREADS=1`. Run the CPU configurations with
`GGML_DISABLE_VULKAN=1` and `VK_DRIVER_FILES=/dev/null`. Run the GPU
configurations with only the system RADV ICD selected. The comparison
uses the existing socket filter, not the installed launcher.

The full CPU static build keeps the shared CPU baseline's OpenBLAS
0.3.20 and OpenMP runtimes. OpenBLAS runs with one thread in this
comparison. The full Vulkan static build keeps the shared Nix
Vulkan baseline's reference `libblas.so.3` and OpenMP runtime, not the
CPU baseline's OpenBLAS. The Vulkan candidates resolve the loader only
on first use. Besides removing `CRISPASR_MEL_BLAS` and
`CRISPASR_CPU_BLAS`, the no-BLAS builds isolate `cblas.h` discovery.
Removing OpenMP sets `GGML_OPENMP=OFF` and
`CMAKE_DISABLE_FIND_PACKAGE_OpenMP=ON` together.

Measure model load and summed inference from `transcribe prepare` and
wall time and peak resident size with GNU `time -v`. Use `benchstat`
on the per-process samples. Build activity and memory pressure changed
the machine's available resources during the study. Timing runs paused
during the builds and low-memory period. The comparison records the
earlier samples as well as the later ones, rather than silently discarding
the slow runs. The Radeon compute counters are from
`/proc/self/fdinfo` for `amdgpu` device `0000:c9:00.0`; a non-zero
compute counter confirms use of the GPU. Peak resident size is process
memory, not GPU allocations.

For word scoring, convert the existing 168 synthesiser word labels from
`renders/prepared/pair-study/labels/` into a disposable `wordbench` manifest.
Retain each microphone's original source clock. Copy the indexed output
files from every run into the matching `hypotheses/` directories, then
use the [benchmark](../../wiki/Development.md#word-timing-benchmark)
with `wordbench score DIRECTORY test MODEL [MODEL ...]` to compare reference errors, starts and
both word edges within 100 ms. These are aggregate synthetic scores;
they do not establish accuracy on natural speech. For each candidate,
compare raw word text and both timestamps against the shared baseline
on the same device.

### Apple silicon runner

[Builder 51151783176](https://github.com/linuxmatters/jive-studio/actions/runs/51151783176/job/157973933889)
ran Nano on a macOS 15 arm64 runner with Apple Clang 17 and Go 1.27.5.
The job generated the pair with eSpeak NG and requested eight threads.
The CPU runs set `GGML_METAL_DEVICES=0`. The installed worker returned
77 and 90 words on both backends. Direct CPU output matched the research
command and Launch Services output, including all timestamps.

| Single run | Load (s) | Inference (s) | Worker total (s) |
| --- | ---: | ---: | ---: |
| Static research command, CPU | 0.618 | 200.949 | 201.892 |
| Relocated app, CPU | 0.546 | 199.816 | 200.960 |
| Relocated app, virtual Metal | 14.921 | 510.135 | 525.526 |

GGML selected `MTL0 (Apple Paravirtual device)`. With
`CRISPASR_METAL_PROFILE=1` the runner reported 14,946 graphs with
positive waits for command buffers to complete. The waits totalled
15.398 seconds. These are host waits, not GPU hardware counters.
Do not select a physical Mac backend from these timings. The virtual
device was slower than CPU and the profiler synchronises execution.
Repeat both models against the shared build on the same physical Mac.
Check peak memory, word edges, timings and actual GPU activity.

### Measured results and backend choice

Use the minimal static CPU recogniser for the Linux distribution and the
minimal static Vulkan recogniser with CPU fallback for Nix. Both omit BLAS
and OpenMP. The full static CPU build is slightly faster in the later,
quieter measurements, but the minimal build is comparable to the shipped
shared build and avoids the extra numerical libraries. The Radeon remains
available on the Vulkan build. This is an engineering recommendation for
the tested Linux hardware, not an Apple silicon or producer acceptance result.

We completed 180 fresh processes, ten per configuration and catalogue model,
without a recognition failure. The variants ran sequentially, in interleaved
order once the binaries were available. The figures below are medians with
minimum and maximum in parentheses. CPU paths report no GPU compute;
all 60 Vulkan runs reported positive compute on the Radeon. The full
collection includes two exceptional delays during memory and build pressure:
CPU OpenMP-only took 66.05 s and shared Vulkan took 78.93 s. Both completed
successfully with unchanged words. The latter spent 74.34 s loading its model.

| Model | Build | Load (s) | Inference (s) | Wall (s) | Peak RSS (MiB) | GPU compute (s) |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| Nano | Shared CPU | 0.295 (0.232-0.761) | 2.423 (2.223-4.603) | 3.075 (2.85-5.77) | 1009 (1006-1011) | 0 |
| Nano | Static CPU, BLAS and OpenMP | 0.193 (0.145-0.279) | 2.382 (2.178-3.598) | 2.930 (2.62-4.51) | 1002 (999-1004) | 0 |
| Nano | Static CPU, OpenMP only | 0.201 (0.174-0.264) | 2.605 (2.303-7.663) | 3.155 (2.80-8.69) | 1000 (996-1001) | 0 |
| Nano | Static CPU, BLAS only | 0.195 (0.173-0.223) | 2.480 (2.392-3.487) | 3.020 (2.90-4.11) | 1001 (997-1003) | 0 |
| Nano | Static CPU, neither | 0.195 (0.173-0.221) | 2.478 (2.308-3.322) | 3.010 (2.85-4.00) | 999 (995-1000) | 0 |
| Nano | Shared Vulkan | 0.158 (0.146-1.315) | 1.285 (1.055-3.603) | 1.770 (1.51-4.60) | 581 (575-582) | 0.443 (0.418-1.404) |
| Nano | Static Vulkan, BLAS and OpenMP | 0.152 (0.136-0.833) | 1.361 (1.060-2.371) | 1.825 (1.53-3.27) | 575 (572-576) | 0.424 (0.420-1.064) |
| Nano | Static Vulkan, neither | 0.154 (0.143-0.518) | 1.014 (0.933-2.931) | 1.490 (1.38-3.93) | 574 (572-575) | 0.455 (0.421-0.908) |
| Nano | Static Vulkan, CPU fallback | 0.186 (0.176-0.216) | 2.378 (2.325-3.109) | 2.900 (2.84-3.72) | 1006 (1001-1007) | 0 |
| Cohere | Shared CPU | 1.203 (0.921-4.143) | 8.233 (6.949-18.423) | 11.010 (9.36-26.88) | 4459 (4427-4461) | 0 |
| Cohere | Static CPU, BLAS and OpenMP | 0.708 (0.518-2.682) | 7.152 (6.920-11.619) | 9.210 (8.67-16.87) | 4452 (4401-4455) | 0 |
| Cohere | Static CPU, OpenMP only | 0.711 (0.584-2.160) | 7.239 (7.042-61.586) | 9.275 (8.84-66.05) | 4450 (4335-4452) | 0 |
| Cohere | Static CPU, BLAS only | 0.708 (0.571-1.543) | 7.207 (7.115-13.626) | 9.260 (8.99-17.39) | 4452 (4449-4455) | 0 |
| Cohere | Static CPU, neither | 0.704 (0.599-4.441) | 8.338 (7.121-26.794) | 10.395 (9.14-35.17) | 4450 (2550-4453) | 0 |
| Cohere | Shared Vulkan | 0.903 (0.555-74.339) | 2.432 (1.682-4.798) | 4.535 (3.61-78.93) | 2307 (2278-2310) | 1.181 (0.996-2.614) |
| Cohere | Static Vulkan, BLAS and OpenMP | 0.696 (0.504-1.320) | 1.972 (1.680-3.166) | 3.805 (3.58-5.73) | 2300 (2297-2301) | 1.090 (0.988-1.805) |
| Cohere | Static Vulkan, neither | 0.792 (0.606-3.788) | 1.846 (1.556-3.320) | 3.930 (3.45-7.90) | 2300 (2298-2301) | 1.008 (0.993-1.763) |
| Cohere | Static Vulkan, CPU fallback | 0.699 (0.682-0.776) | 7.169 (7.093-9.322) | 9.190 (9.10-11.54) | 4457 (4455-4459) | 0 |

The first 72 samples ran while other work shared the machine. The last
108 ran after the virtual machines stopped, with an available-memory
check before each process. This later subset helps distinguish backend
differences from system contention. It has five to seven samples for
each configuration and model. Some configurations became available
later than others, so the complete set also has uneven exposure to early
contention. Here are the wall-time medians for the later subset:

| Build | Nano (s, n) | Cohere (s, n) |
| --- | ---: | ---: |
| Shared CPU | 2.970 (6) | 9.490 (5) |
| Static CPU, BLAS and OpenMP | 2.770 (5) | 8.990 (6) |
| Static CPU, OpenMP only | 2.880 (5) | 9.130 (6) |
| Static CPU, BLAS only | 2.945 (6) | 9.220 (7) |
| Static CPU, neither | 2.950 (5) | 9.220 (5) |
| Shared Vulkan | 1.580 (6) | 3.620 (5) |
| Static Vulkan, BLAS and OpenMP | 1.620 (7) | 3.710 (6) |
| Static Vulkan, neither | 1.430 (7) | 3.750 (7) |
| Static Vulkan, CPU fallback | 2.880 (7) | 9.170 (7) |

Go `benchstat` reports the following wall-time comparisons at a significance
level of 0.05. The p-values below are from the tool. `~` means it did not
detect a statistically significant difference. It does not prove equivalence.

| Candidate and baseline | Nano, all 10 | Cohere, all 10 | Nano, later subset | Cohere, later subset |
| --- | ---: | ---: | ---: | ---: |
| Static CPU, both vs shared | ~ (p=0.159) | ~ (p=0.149) | -6.73% (p=0.026) | -5.27% (p=0.004) |
| Static CPU, OpenMP only vs full static | ~ (p=0.197) | ~ (p=0.436) | ~ (p=0.095) | ~ (p=0.240) |
| Static CPU, BLAS only vs full static | ~ (p=0.184) | ~ (p=0.481) | ~ (p=0.052) | ~ (p=0.073) |
| Static CPU, neither vs shared | ~ (p=0.516) | ~ (p=0.631) | ~ (p=0.602) | ~ (p=0.151) |
| Static CPU, neither vs full static | ~ (p=0.352) | ~ (p=0.190) | ~ (p=0.063) | +2.56% (p=0.030) |
| Static Vulkan, both vs shared | ~ (p=0.870) | ~ (p=0.528) | ~ (p=0.314) | ~ (p=0.654) |
| Static Vulkan, neither vs shared | ~ (p=0.072) | ~ (p=0.305) | -9.49% (p=0.020) | ~ (p=0.843) |
| Static Vulkan, neither vs full static | ~ (p=0.093) | ~ (p=0.868) | -11.73% (p=0.008) | ~ (p=0.920) |
| Static Vulkan, CPU fallback vs shared CPU | ~ (p=0.148) | -16.53% (p=0.007) | ~ (p=0.148) | -3.37% (p=0.003) |

In the later subset, the CPU-only build without both libraries increased
inference time by 9.06% for Nano (p=0.032, five samples each) and 3.14%
for Cohere (p=0.030, six and five samples) compared with full static.
Neither increase was significant against the actual shared CPU baseline
(p=0.247 and 0.310). The modest difference does not justify keeping
OpenBLAS and its additional libraries for this release. The earliest
samples explain much of the larger spread in the complete set. We did
not test an OpenBLAS CBLAS-only build because the measured omission
cost did not warrant retaining it. The GPU-enabled candidate's CPU
fallback stayed comparable to CPU-only recognition.

### Word accuracy and timing

Every run returned 167 words (77 on Fern, 90 on Moss), with no unplaced
word. Within each model and device, the raw word text and both timestamps
matched the shared baseline exactly, including every repeat across the
static variants. The existing `wordbench` scorer returned these aggregate
results on the 168 source labels for every sample:

| Model | Word error rate | Substitutions / deletions / insertions | Starts within 100 ms | Both edges within 100 ms |
| --- | ---: | ---: | ---: | ---: |
| Nano | 4.2% | 6 / 1 / 0 | 166/168 (98.8%) | 155/168 (92.3%) |
| Cohere | 2.4% | 3 / 1 / 0 | 167/168 (99.4%) | 156/168 (92.9%) |

Across CPU and Radeon, both models also returned identical raw word text.
For Nano, one start and two ends differed by 10 ms. For Cohere, two starts
and four ends differed by at most 30 ms. The reference scores were
unchanged. Keep the saved transcript rather than regenerating it on another
device. This is not evidence of parity on natural speech or other GPUs.

The disposable run logs, `wordbench` output and `benchstat` samples are
in `/tmp/studio-bench.GvzA2H/`. Generated audio, transcripts and the
local models stay outside Git.

### Recognition runtime size

The baseline tarball is 80.50 MiB, the Debian archive is 62.06 MiB and
the Apple silicon ZIP is 58.23 MiB. The table below compares the stripped
recognition executable and actual non-system library files in the
disposable builds, excluding symbolic links and notices. These are
uncompressed recognition components, not complete release archives.
The Vulkan shared row uses the tarball's recogniser and the Nix shared
Vulkan libraries. The installed Linux candidate also removes the separate
recognition executable.

| Build | Executable (MiB) | Recogniser libraries (MiB) | Total (MiB) |
| --- | ---: | ---: | ---: |
| Shared CPU | 60.09 | 70.83 | 130.92 |
| Static CPU, BLAS and OpenMP | 84.58 | 40.82 | 125.41 |
| Static CPU, OpenMP only | 84.56 | 0.32 | 84.88 |
| Static CPU, BLAS only | 84.76 | 40.51 | 125.27 |
| Static CPU, neither | 84.73 | 0 | 84.73 |
| Shared Vulkan | 60.09 | 73.78 | 133.87 |
| Static Vulkan, BLAS and OpenMP | 127.87 | 0.98 | 128.85 |
| Static Vulkan, neither | 128.01 | 0 | 128.01 |

`ldd` confirms the CPU OpenBLAS build brings in `libgfortran.so.5` and
`libquadmath.so.0`. Removing OpenBLAS removes both dependencies.
OpenMP alone retains `libgomp.so.1`. The full Vulkan build instead
uses `libblas.so.3` and `libgomp.so.1`, without either Fortran library.
The minimal builds have no dependency on these numerical libraries.
They retain the system C and C++ runtimes. The minimal Vulkan executable
has no `DT_NEEDED` entry for `libvulkan.so.1`; it loads the system Vulkan
loader on demand when acceleration is enabled. These measurements do
not replace the [desktop runtime inventory](desktop-runtime.md).
