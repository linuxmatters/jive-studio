# Podcast audio and artwork

Studio adapts [Jive Encoder](https://github.com/linuxmatters/jive-encoder/tree/31ef06c/internal/encoder)
under the [GNU GPL version 3](../../LICENSE). On 22 December 2026 we
adapted the decode, filter and encode loops, format presets, tag builder,
cover packets and integration tests. Studio uses Statigo's Go helpers for
native resource management, reads its private WAV master and adds chapters
before writing the header. It uses the saved episode and profile instead
of a website checkout and measures the finished MP3 after closing it.

The [Linux Matters cover](https://linuxmatters.sh/img/linuxmatters-3000x3000.png)
is copyright © 2023-2026 Linux Matters. The website supplies it under
[Creative Commons Attribution-NonCommercial 4.0 International](https://creativecommons.org/licenses/by-nc/4.0/).
Studio includes the original PNG unchanged from `static/img/` at website
revision `2f1453c`. The code licence does not apply to the artwork.
