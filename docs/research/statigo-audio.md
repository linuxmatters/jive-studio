# Audio input and export with ffmpeg-statigo

20 December 2026. This study recommended the `embedded` build of
`ffmpeg-statigo` for reading presenter recordings and writing the final
mix. Both builds preserved every sample in the FLAC and WAV trials on
Linux. The smaller build needs no
video acceleration for this work. The [subsequent desktop trial](episode-export.md)
used this profile with [standalone SoXR](resampler.md).

**22 December 2026.** [Decision 004](../decisions/004-use-statigo-for-all-media.md)
settles the use of the Go bindings for all FFmpeg work. Studio now links
the default 8.1.3.0 archive. The [delivery checks](delivery.md#bindings-only-delivery)
cover both lossless comparisons and compressed outputs. The commands
below describe the earlier two-profile experiment, not the Studio build.

Statigo links FFmpeg libraries into the Go process. Linking Statigo does **not** make `libswresample` a
non-FFmpeg resampler. The separate converter trial used
`libswresample` as the control. When all recordings share a sample
rate, keep that rate for the master and avoid conversion altogether.

## What Studio needs

The original prototype ran `ffmpeg` separately for [transcription](../../internal/transcription/track.go)
(16 kHz), [sound measurements](../../internal/review/sound.go) (44.1 kHz)
and [playback](https://github.com/linuxmatters/jive-studio/blob/149cc0fb3e862f1a543420c999b80211579dbc5a/experiments/guigui/review.go) (22.05 kHz). These are
working copies. None should determine the quality of the master.

Keep the edit decisions in Go. Map each absolute boundary to a sample
once, accounting for each microphone's sync point. Do not add rounded
clip durations. A saved 22,050 Hz frame maps to exactly two samples at
44,100 Hz, but not at 48,000 Hz. Check late edits as well as the first.
Keep the [existing join duration](passage-joins.md), not a fixed number
of samples at every rate.

## What the other Jive tools demonstrate

- [Jive Visualiser](https://github.com/linuxmatters/jive-visualiser/blob/69d8c1aa670dbc129179af7856307a9a420fb433/internal/audio/reader.go)
  reads blocks, converts to mono floating point, drains the decoder and
  then drains the resampler. It keeps the input rate. It does not test
  the conversion to 16 kHz.
- [Jive Encoder](https://github.com/linuxmatters/jive-encoder/blob/31ef06c3b605c2235a080765c9ac8bcdbd8c2440/internal/encoder/filter.go)
  changes sample rates with FFmpeg audio filters. Do not use automatic
  timestamp compensation to stretch a recording to fit the edit.
- [Jive Vocals](https://github.com/linuxmatters/jive-vocals/blob/2a624c3384b52a6177d5f03688b299a27d01b3e1/internal/processor/encoder.go)
  writes FLAC and finishes the stream. Studio needs to prove the length
  of the final partial block rather than assume a padded frame is harmless.

The [Statigo av package](https://github.com/linuxmatters/ffmpeg-statigo/tree/v8.1.3.0/av)
covers opening a file, choosing its audio stream, decoding packets and
draining the decoder. Consume or copy borrowed samples inside the callback.
A seek lands at a stream timestamp, not necessarily at the requested sample.
After a seek, reset decoder and converter state, decode from an earlier
position and compare the result with a sequential read. Draining a decoder
at the end of a file is not the same as resetting it after a seek.

For output, select the container with `av.CreateOutput` and the codec with
`av.NewEncoderByID`. Count samples per channel for frame timestamps.
Rescale packet timestamps to the stream clock. Send the final short
block, flush the encoder and write the trailer before closing the file.

## Measured results

I tested [Go bindings v8.1.3.0](https://github.com/linuxmatters/ffmpeg-statigo/tree/v8.1.3.0)
with the matching [lib-8.1.3.0 archives](https://github.com/linuxmatters/ffmpeg-statigo/releases/tag/lib-8.1.3.0)
on Linux amd64 with Go 1.27.4 and CGO. Both probes reported FFmpeg 8.1.3.
They ran offline with no executable on their search path. The unstripped
probes were 61,947,776 bytes (default) and 26,875,344 bytes (embedded).
These are not estimates of Studio's size.

For each profile and rate, I wrote one second plus 137 samples of mono
24-bit audio to FLAC and linear PCM WAV. All eight decodes matched the
input sample for sample. I also checked the files with libsndfile 1.2.2
and a separate FFmpeg 9.0.2 installation.

| Rate (Hz) | Samples in and out | Last FLAC block of 4,608 | Last WAV input block of 1,009 |
| ---: | ---: | ---: | ---: |
| 44,100 | 44,237 | 2,765 | 850 |
| 48,000 | 48,137 | 2,057 | 714 |

Separately, I converted the same input to mono 32-bit floating point with
[SwrConvert](https://github.com/linuxmatters/ffmpeg-statigo/blob/v8.1.3.0/swresample_test.go).
Feeding 1,009 samples at a time gave the same samples as one large block
in each profile. The totals include the final drain. Stopping at the last
input block would have lost the samples in the last column.

| Source (Hz) | Target (Hz) | Total output samples | Samples returned on drain |
| ---: | ---: | ---: | ---: |
| 44,100 | 16,000 | 16,050 | 16 |
| 44,100 | 22,050 | 22,119 | 17 |
| 44,100 | 48,000 | 48,150 | 18 |
| 48,000 | 16,000 | 16,046 | 17 |
| 48,000 | 22,050 | 22,113 | 16 |
| 48,000 | 44,100 | 44,226 | 16 |

These short tests cover file integrity and buffering. They do not establish
resampling quality, speech accuracy, seek precision, mixing headroom or
performance on an episode. No presenter recordings were needed.

## Repeating the checks

Use a clean checkout of the binding tag. Verify both Linux archives against
the release's `SHA256SUMS` and extract each under `lib/`. Run the following
with and without `-tags=embedded`. Six upstream tests passed per profile.

```sh
go test -tags=embedded -count=1 -run 'Test(Versions|SwrConvert|AVAudioFifoRoundTrip.*|AVCodecIterate_FindsExpectedCodecs|FilterGraphAudio)$' . ./av
```

The file trial was a separate disposable Go program. A local copy is in
`renders/statigo-audio-tbrlDtBo/probe.go.txt`, outside Git. Copy it to
`probe/main.go` in the clean checkout. Use a new output directory per run.

```sh
work=$(mktemp -d)
go build -tags=embedded -o "$work/check" ./probe
(cd "$work" && env PATH=/nonexistent ./check)
```

To reconstruct the input, generate signed samples from zero-based index
`i` as `((i * 137901 + 413) % 14000001) - 7000000`. Shift left eight bits
in signed 32-bit storage. Set 24 significant bits for `AVCodecIdFlac` and
`AVCodecIdPcmS24Le`. Compare all decoded integers, including the length.
For conversion, [drain with zero input](https://ffmpeg.org/doxygen/8.0/swresample_8h_source.html)
until the converter returns no more samples.

## Build and distribution

Pin the bindings, native release, platform and profile together. The
[downloader](https://github.com/linuxmatters/ffmpeg-statigo/blob/v8.1.3.0/lib/fetch.go)
checks new downloads but accepts a library already on disk. Both local
Linux archives still contained `n8.1.2`. I used fresh verified archives in
a separate directory and left the sibling checkout untouched. Check the
linked version with `AVVersionInfo`, not only the Go module version.

Studio already enables CGO. The other Jive tools use a pinned submodule
and Go `replace`. [Visualiser's Nix package](https://github.com/linuxmatters/jive-visualiser/blob/69d8c1aa670dbc129179af7856307a9a420fb433/nix/package.nix)
shows how to supply the source when the flake omits submodules. Use the
same archive profile for download, local builds, tests and packaging.

The [current platform list](https://github.com/linuxmatters/ffmpeg-statigo/blob/3cf820eb6d947d4f2e740cb90e44d720c35ca5aa/lib/README.md)
covers Linux amd64 and arm64, Apple silicon and Windows amd64. Older
release assets do not imply continuing Intel Mac or 32-bit Windows
support. I did not test the other platforms.

The [licence terms](https://github.com/linuxmatters/ffmpeg-statigo/blob/v8.1.3.0/README.md#licensing)
differ between the MIT bindings, the default GPLv3 library and the
embedded LGPLv2.1 library. Before distribution, check the default
library's notices and corresponding source obligations.
Neither video codec support nor hardware video encoding accelerates
Studio's speech recogniser.
