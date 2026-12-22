# Sample rate conversion for speech and mixed recordings

20 December 2026. Use standalone [SoXR](https://sourceforge.net/projects/soxr/)
0.1.3 for transcription, preview and mixing different rates. The
[Go wrapper](../../internal/media/resample.go) uses the high-quality
linear-phase filter with one thread. It returns the original samples at
equal rates. For compressed podcast audio only, [Encoder's filter
graph](delivery.md#bindings-only-delivery) converts the private master
to the delivery preset. It does not change the mix or the preview.

For the [episode 98 trial](episode-export.md), opening the saved project
took 2.64 seconds with SoXR instead of 24.10 with libsamplerate's medium
filter. In the signal tests SoXR also kept more of the high frequencies
and rejected the measured aliases more strongly than either that filter
or the default FFmpeg converter.

## Timing and final samples

Convert each absolute position once. Multiply its magnitude by the target
rate, add half the source rate, divide by the source rate using integer
division, then restore the sign. Halfway cases round away from zero.
Do not sum rounded clip lengths.

Use one converter per recording and feed up to 16,384 samples per call.
Supply one output period of silence (`ceil(source / target)` input samples)
before draining, then stop at the rounded length. This lets the filter
calculate the final value rather than filling a missing sample with zero.

For each rate pair, I put a unit impulse at the end of recordings with
0 to 150 extra samples after lengths 0, 16,376 and one source second.
The empty case had no impulse. All 2,718 results had the expected
length and matched the same prefix after extending the input with
2,048 zeros, sample for sample.

The longer trial used 180 seconds plus 137 samples. I placed unit
impulses 331 source samples after seconds 1 and 179, and on the final
sample. Both converters put the first two peaks within half an output
sample of their exact positions. The errors were identical early and
late. The final impulse peaked on the last output sample in all cases.
Statigo's default `libswresample` (SWR) returned 16 to 18 samples on
drain. At 44,100 to 48,000 Hz it returned one more sample overall than
Studio's nearest integer rule. The other five lengths agreed.

## Static and shared SoXR

On 22 December 2026, the shared and static builds of SoXR 0.1.3 gave
identical samples on Linux x86-64. I compared Ubuntu 24.04's shared
library with the static library from the native build, then repeated
the comparison in the Nix development shell. All four outputs matched.
The static builds disable OpenMP. Studio still uses one resampling thread.

I passed the longer mono signal above to `media.Resample` and hashed
the raw little-endian float32 output without a file header. For the
1 kHz sine, I used `0.5 * sin(2π * 1000 * (i % rate) / rate)` at
sample index `i`, then cleared the first and last two seconds before
adding the impulses. These checksums apply to Linux x86-64.

| Source Hz | Target Hz | Samples | SHA-256 |
| ---: | ---: | ---: | --- |
| 44100 | 16000 | 2880050 | `61f10b80233e50d3684d203a8ae2d1fd0698e0dc81a28d5962be6baf2a5c1c55` |
| 44100 | 22050 | 3969069 | `c43ec2d224776fa75e2ca48ac431ee3365069fe5aa0e174de0f744866b27310a` |
| 44100 | 48000 | 8640149 | `814b5929fb887e9ce3c3dd8ae2251ec9f540ac72e887a6e8837f93ac8ab12b18` |
| 48000 | 16000 | 2880046 | `d3c58f4dc2da472ebcfe872b081d2f266361bfb5742025cdf5504286b3c9d1ff` |
| 48000 | 22050 | 3969063 | `77a21255cf6c188ce81fb72d4dc97b36185ef4f2ceebfabe0cbf79c8c5b5edf0` |
| 48000 | 44100 | 7938126 | `fa576df4a39229bb26e427a817fb013aba04008c33782261a85d6972fe55e8da` |

## Cost and alias rejection

Each pair of figures gives **SoXR / SWR**. Time is the median of
three runs in separate processes. Peak resident memory is the highest
of the three, including the process and both complete float32 buffers.
The timing includes converter setup, output allocation and drain, but
not signal generation, file access or decoding.

| Source Hz | Target Hz | SoXR samples | Time (ms) | Peak (MiB) | Test tone to measured frequency (Hz) | Relative level (dB) |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 44,100 | 16,000 | 2,880,050 | 22.14 / 16.15 | 49.27 / 50.80 | 9,000 to 7,000 | -150.18 / -61.67 |
| 44,100 | 22,050 | 3,969,069 | 15.99 / 16.49 | 53.45 / 54.78 | 12,025 to 10,025 | -166.09 / -37.45 |
| 44,100 | 48,000 | 8,640,149 | 46.98 / 24.09 | 72.06 / 72.93 | 21,000 to 23,100 | -141.58 / -13.40 |
| 48,000 | 16,000 | 2,880,046 | 20.09 / 15.35 | 52.46 / 53.73 | 9,000 to 7,000 | -147.50 / -61.47 |
| 48,000 | 22,050 | 3,969,063 | 25.42 / 17.66 | 56.73 / 57.80 | 12,025 to 10,025 | -145.49 / -37.58 |
| 48,000 | 44,100 | 7,938,126 | 46.15 / 23.90 | 71.45 / 72.21 | 23,000 to 21,100 | -137.69 / -19.93 |

For each test tone I converted a separate half-amplitude sine lasting
three seconds plus 137 samples. I measured the sine and cosine components
at the indicated frequency from 1 to 2 seconds in the output. The level
is `20 log10(measured amplitude / 0.5)`. The upsampling row measures
an image, not a folded alias. These are individual frequencies, not
worst-case rejection across the band.

At 1 kHz the gain error was below 0.0001 dB for both converters. At
90% of the lower Nyquist frequency, rounded down to whole Hz, SoXR
lost at most 0.0081 dB and SWR lost 0.38 to 1.03 dB.

## Repeating the trial

Linux amd64, AMD Ryzen AI Max+ 395, CGO, [Statigo](statigo-audio.md)
v8.1.3.0 with embedded FFmpeg reporting `n8.1.3`. I did not test macOS
or Windows. The disposable Go probe and logs are local to `renders/soxr/`,
outside Git. The probe calls Studio's converter `src`. From the repository
root in the development shell:

```sh
go build -o renders/soxr/compare ./renders/soxr/_src/main.go
env PATH=/nonexistent renders/soxr/compare
for trial in 1 2 3; do
  for src in 44100 48000; do
    for dst in 16000 22050 $((92100-src)); do
      for method in src swr; do
        env PATH=/nonexistent renders/soxr/compare "$method" "$src" "$dst"
      done
    done
  done
done
```

To reconstruct the longer trial, generate a 1 kHz sine at amplitude
0.5 and clear the first and last two seconds before placing impulses.
Compare `media.Resample` with mono `AVSampleFmtFlt` input and output
through `SwrConvert`, using the same block size. Preallocate both
outputs, drain SWR with nil input until empty and record peak memory
with `getrusage(RUSAGE_SELF)`.

## Why not libsamplerate?

[libsamplerate](https://libsndfile.github.io/libsamplerate/) 0.2.2 took
608 to 791 ms with `SRC_SINC_MEDIUM_QUALITY`. At 90% of the lower Nyquist
frequency it lost 2.13 to 2.14 dB. With `SRC_SINC_BEST_QUALITY` the error
fell below 0.0001 dB but the time rose to 1,932 to 2,655 ms. With the
same padding rule both passed all 2,718 tail checks.

The medium filter run missed one of three spoken sync cues. Retrying
with the longer filter recovered it. SoXR also found all three. One
episode cannot show which converter gives better speech recognition.
