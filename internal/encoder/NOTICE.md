# Podcast audio and artwork

Studio adapts [Jive Encoder](https://github.com/linuxmatters/jive-encoder/tree/31ef06c/internal/encoder)
under the [GNU GPL version 3](../../LICENSE). On 22 December 2026 we
adapted the decode, filter and encode loops, format presets, tag builder,
cover packets and integration tests. Studio uses Statigo's Go helpers for
native resource management, reads its private WAV master and adds chapters
before writing the header. It uses the saved episode and profile instead
of a website checkout and measures the finished MP3 after closing it.
