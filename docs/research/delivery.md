# Finishing a Linux Matters episode in Studio

21 December 2026. **Use one finished mix for the audio, video, transcript
and chapters.** Start with a prepared project that a second presenter
can open offline. Let them correct a name, title the segments, check the
artwork and export without installing another Jive tool.

The original source comparison used Studio `8226cfa`, Jive Encoder
`31ef06c`, Jive Visualiser `69d8c1a` and the Linux Matters website
`2f1453c`. The engineering checks below use the new editor and disposable
projects. They compare local outputs, not published releases.

## Installed desktop checks

**Linux x86-64:** the [packaged recogniser](transcription-trial.md#packaged-imports)
prepared a non-private pair. In a separate handover check we moved an
episode 98 project with three recordings and all its clips to an empty
profile on the same machine. We blocked network access and supplied no
weights, external artwork, developer tools or other Jive applications.
The installed desktop reopened the corrected project, played the animated
preview with sound and exported all 12 files. We also checked the desktop
at 1150 × 760 in mono and 940 × 560 in stereo.

- **Files:** matching recording names suggested Linux Matters. Conflicting
  or unrelated names did not. Saved choices took precedence. A pre-existing
  FLAC survived as a reported failure while WAV succeeded. Previous results
  retained their original folder, filenames and MP3 details.
- **Programme:** the [50-second edit](episode-mix.md#running-order-and-adverts)
  produced 2,614,250 frames at 44.1 kHz in each layout. Independent
  decodes of FLAC and WAV agreed exactly. The MP3, M4A and MP4 decoded
  to the same frame count. The 48 kHz Opus decode differed by one frame
  after conversion back to 44.1 kHz. All stereo outputs retained distinct
  channels through the outro.
- **Text and chapters:** a 65,268-frame cut moved all four later chapters
  by that amount. The shared advert played 132,300 frames. The chapter
  and sting began at frame 1,111,762. The whole-second video link rounded
  forwards to 00:26 to avoid the advert. The corrected phrase appeared
  once in each transcript. Its WebVTT cue at 26.460 s matched speech
  frame 1,166,888. The decoded speech and sting agreed with the expected
  sum within one 24-bit unit over 16,000 frames. Folding did not change
  any of the five documents. Results identified a split range, two
  adverts without captions and short video chapters.

### Full-length comparison

We used a separate 1,944.110062 s master with a six-second outro.
The [audio presets](../../internal/encoder/NOTICE.md) matched Encoder
0.6.0 on channel count, sample rates, tags and artwork. Both MP3 and M4A
carried the original cover. Opus had text tags only. The final eight
seconds correlated above 0.9998 per channel against Encoder. MP3 and
Opus frame counts matched. Studio AAC kept three extra frames (0.068 ms).
Each MP3 was one byte smaller than Encoder's. Studio reported 32:24.110068
and 27,529,262 bytes in mono or 46,970,894 bytes in stereo.

Software libx264 produced 58,324 frames at 30 fps. Video ended 23.27 ms
after the 48 kHz master, less than one frame. AAC matched the master
duration. Both outro channels correlated at 0.999988 with their respective
sources. In the first second of the outro the left and right channels
correlated at 0.832499 in the master, 0.832770 in Studio and 1.0 in
Visualiser. Studio does not duplicate the mono spectrum input.

Five frames across the start, stings and end differed from Visualiser
by 0.668 to 0.785 levels per colour channel on average out of 255.
Three preview frames differed from the MP4 by 0.713 to 0.826.
[Both thumbnails](../../internal/video/README.md) matched Visualiser
byte for byte with 47- and 109-character titles. Studio shrinks a long
video title that Visualiser clips.

### Release and producer checks

Defer release of each setup change (WW-1059, WW-1060), [text correction](guigui.md#correcting-a-transcript)
(WW-1061), export setup (WW-1062), transcripts (WW-1063), chapters
(WW-1064), audio (WW-1065) and video (WW-1066). All are implemented.
Martin has not reviewed the interactions. A second presenter has not
completed a handover. A clean profile is not a second machine.

**Apple silicon:** the package definition evaluated. We did not build,
import, play or export on a Mac. The Linux comparisons do not establish
macOS parity.

## What the producer sees

Keep **Models** on the opening screen and in the project menu. It
controls future imports on this computer. Keep **Correct text** beside
the words. Put chapter names in **Running order** and episode details
in **Export episode**, which replaces **Export mix**. None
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
[gap reductions](episode-mix.md#shortening-the-gaps).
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

Studio adapts the required Go presets, tags, artwork and drawing code.
It keeps [embedded Statigo and SoXR](statigo-audio.md) for the lossless
master. The Nix package supplies FFmpeg headless 9.0.2 and FFprobe as
separate executables for delivery. This gives Studio software x264
without combining incompatible Statigo archives.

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
repositories carry GPLv3 licences. The unchanged cover uses CC BY-NC 4.0.
The show backgrounds are approved for the preset, not for general reuse.
Poppins uses the SIL Open Font License 1.1. Before redistribution, check
the source and notice obligations for both media builds, including x264,
and the separate terms for the show assets, recogniser and weights.
Keep the standalone tools available until the comparison and a presenter
handover succeed.
