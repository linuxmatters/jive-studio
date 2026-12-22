# Video and thumbnail sources

Adapted from Jive Visualiser `69d8c1a` under
[GPLv3](../../LICENSE). The sources are `internal/renderer`,
`internal/config`, `internal/audio`, `cmd/jive-visualiser/pass2.go`
and `internal/encoder`. Studio draws directly into the preview and encoder
and fits long video titles.

Studio adapts Visualiser's H.264 and AAC setup, hardware uploads, packet
writes, drains and tests. Its swscale conversion comes from Visualiser's
`internal/encoder/sws_benchmark_test.go`, with full-range BT.601 colour
for both YUV420P and NV12. Studio decodes the master into separate channels
and copies each directly into the AAC frame. Only spectrum analysis mixes
them. The sample position replaces Visualiser's queue and preserves the
exact length of the final partial frame.

The approved Linux Matters backgrounds `bg.png` and `thumb.png` are
unchanged from Visualiser's `internal/renderer/assets`. Use them only
for the Linux Matters preset. This does not grant a separate licence to
use the show's branding.

Poppins Regular and Bold come from the same directory, unmodified.
Copyright 2020 The Poppins Project Authors.
Distribute the fonts with the [SIL Open Font License 1.1](assets/OFL.txt).
