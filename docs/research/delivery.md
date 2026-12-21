# Finishing a Linux Matters episode in Studio

21 December 2026. **Use one finished mix for the audio, video, transcript
and chapters.** Start with a prepared project that a second presenter
can open offline. Let them correct a name, title the segments, check the
artwork and export without installing another Jive tool.

This is a source comparison, not a claim of export parity. I checked
Studio `8226cfa`, Jive Encoder `31ef06c`, Jive Visualiser `69d8c1a` and
the Linux Matters website `2f1453c`. I also checked the arrangement on
disposable copies of episode 98. I did not compare encoded releases.

## What the producer sees

Keep **Models** on the opening screen and in the project menu. It
controls future imports on this computer. Keep **Correct text** beside
the words. Put chapter names in **Running order** and episode details
in **Export episode**, an extension of today's **Export mix**. None
needs a permanent transcript toolbar button.

Suggest Linux Matters when the presenter filenames agree on an episode
number such as `LMP-98`. Show the resolved show, number, title, date and
filenames before writing. Keep the confirmed choice with the project
so renaming it or changing computers cannot silently change branding.
Do not apply show branding to unrelated projects.

Use a built-in Linux Matters preset for the approved cover, video and
thumbnail backgrounds, fonts, colours, tags and file naming. Show a
cover and tag preview for audio, the actual thumbnail, and a short
animated preview from the same renderer and mix used for video.
Use the terminal tools' colours where appropriate, but do not confuse
their progress displays with the images they export.

## One clock for every output

The [render plan](../../internal/render/plan.go) retains the audible
microphones in each passage. The [arrangement](../../internal/render/music.go)
positions those passages and clips in the programme. Use these positions,
not transcript timecodes, in every output. The two saved transitions
illustrate why. Times below are minutes and seconds rounded to 0.01 s.

| Segment | Incoming word in source | Bumper in mix | Incoming word in mix |
| --- | ---: | ---: | ---: |
| 2 | 15:23.70 | 10:47.04 | 10:51.23 |
| 3 | 24:10.18 | 19:24.92 | 19:26.81 |

These are calculated placements at 22,050 and 44,100 Hz, before any
proposed [gap reductions](episode-mix.md#episode-98-segment-gaps).
Recalculate on export. Do not store a second, manually maintained set
of chapter timestamps.

* Start the first chapter at zero. For later chapters, default to the
  bumper start, after any shared advert. Without a bumper, use the retained
  segment boundary. Do not create a chapter for an advert alone. Flag a
  removed anchor rather than guessing where the next topic starts.
* Export corrected, speaker-labelled plain text and Markdown for the
  show notes. Exclude the preamble, ending, cuts and muted contributions.
  Keep simultaneous voices separate. A fold has no effect on the result.
* Time WebVTT captions to audible speech, not the bumper start. Keep
  uncertain or partly cut words visible for review. The microphone
  transcripts do not cover a separately supplied advert. Flag that gap
  rather than claiming complete captions.
* Offer [Podcasting 2.0 chapters](https://podcasting2.org/docs/podcast-namespace/tags/chapters)
  as JSON and a timestamp list for video descriptions. [YouTube](https://support.google.com/youtube/answer/9884579?hl=en)
  requires a first entry at 00:00, at least three ascending timestamps
  and chapters of at least ten seconds. Do not invent chapters to qualify.

The website already has a route for plain text. In `../website`,
`themes/podly/layouts/episode/single.html` reads the transcript file and
`list.rss.xml` emits [podcast:transcript](https://podcasting2.org/docs/podcast-namespace/tags/transcript)
as `text/plain`. Check that the same entry resolves both at build time
and as a public URL. The feed template does not emit a chapters link.
Producing files does not require writing to the website or uploading them.

## Reuse the export code

Both tools use Go and FFmpeg Statigo. Their useful packages live under
`internal/`, so Studio cannot import them directly from its own module.
Use the existing commands as comparison tools. Wrapping them for release
would keep two more executables and their terminal interactions. A second
implementation would duplicate the presets and rendering rules.

Prefer moving the required encoding and drawing code behind ordinary Go
functions once reuse terms are clear. Share that code if the tools need
to coexist. If Studio replaces them, retain one maintained implementation.
Do not depend on sibling checkouts at runtime.

### Audio

In `../jive-encoder`, compare `internal/encoder/preset.go`,
`metadata.go`, `output.go` and `internal/artwork/artwork.go`.
Preserve the selected channel layout explicitly. Encoder defaults to
mono, whereas Studio follows the clips unless the producer overrides it.

| Format | Mono / stereo target | Rate | Artwork |
| --- | ---: | ---: | --- |
| MP3 | 112 / 192 kb/s | 44.1 kHz | Embedded PNG |
| AAC-LC in M4A | 64 / 128 kb/s | 44.1 kHz | Embedded PNG |
| Ogg Opus in .opus | About 32 / 48 kb/s | 48 kHz | Text tags only |

Ogg Vorbis would be a new preset. Encoder's `cmd/jive-encoder/hugo.go`
supplies Linux Matters defaults but resolves the cover from metadata
or a supplied path. The website's `content/episode/Template.md` specifies
`img/linuxmatters-3000x3000.png` relative to the site's `static/` directory.
Bundle the approved cover rather than requiring Hugo. If supplying
duration and byte count for show notes, use the actual MP3 enclosure,
not the last file written.

### Video and thumbnail

In `../jive-visualiser`, `internal/renderer/assets.go` embeds two PNGs and
Poppins Regular and Bold. `internal/config/config.go` sets red bars
(`#A40000`) and yellow text and lines (`#F8B31D`). Reuse `Frame.Draw`
and `GetImage` for the video preview. Separate drawing the thumbnail
from writing it in `GenerateThumbnail`. Compare the 1280 × 720 title-only
PNG with the video, which also supports an episode number.

The reference MP4 uses H.264 at 30 frames per second and AAC audio.
`internal/audio/reader.go` mixes the input to mono and
`cmd/jive-visualiser/pass2_orchestration.go` duplicates that signal for
stereo. Downmix only for the spectrum in Studio. Preserve the selected
master channels for the soundtrack. Check with different left and right
signals, not speech alone.

## Before retiring either tool

Compare the same finished master, episode details and artwork on Linux
and macOS. Check filenames, decoded duration, channel separation, tags,
cover, thumbnail, long titles, animation and sound sync through the outro.
Check software video encoding on a machine without a supported GPU.

The three `nix/package.nix` files select different builds. Studio uses
Statigo 8.1.3.0 with embedded OpenH264. Visualiser uses the default
8.1.3.0 build with x264 available. Encoder pins 8.1.2.1. Both application
repositories carry GPLv3 licences. Check the rights to reuse the code
and assets and the distribution obligations of the chosen media build.
Keep the standalone tools available until the comparison and a presenter
handover succeed.
