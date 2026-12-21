# Local transcription for prepared review

On this Linux workstation the Radeon prepared the two synthetic microphones
in 3.62 seconds. The CPU took 8.27 seconds. Use the Radeon here when the
driver check passes. Keep the saved transcript rather than regenerating
it on another device. The two runs returned identical text for all 167
words, but two starts and four ends differed by 10 to 40 ms.

The [synthetic pair study](prepared-pair.md) records the exact source
cue positions and the review markers both runs produced.

## What the timings cover

On 20 December 2026 I ran the [preparation helper](../../experiments/transcription/prepare.sh)
first on Vulkan and then CPU, using the same [generated pair](../../experiments/transcription/pair.go).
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

Use the development shell with Go 1.27.5, CGO, FFmpeg 9.0.2, Python 3
and `setpriv`. Put `espeak-ng` 1.52.0.1 on the path to generate the
speech. The helper needs the
[trial's cached CrispASR 0.8.61 runtime](transcription-trial.md#reproduce-the-comparison)
under `bin/asr/avx512/` and Cohere Transcribe 2 2B Q8_0 weights under
`models/`. It verifies those weights locally and uses eight threads.
It does not run the trial or download anything. The Vulkan path also
needs `bin/asr/vulkan/` and the workstation's RADV driver. The development
shell now supplies `vulkaninfo` and the loader path directly through
`JIVE_STUDIO_VULKAN_LIB`. A missing driver, failed probe or absent Vulkan
build leaves the CPU path selected.

From the repository root in Bash:

```sh
umask 077
mkdir -p renders/prepared
out=$(mktemp -d "$PWD/renders/prepared/compute-XXXXXXXX")
go run experiments/transcription/pair.go "$out/pair" >"$out/turns"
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
