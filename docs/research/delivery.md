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

**Linux x86-64 at b334f24:** the [packaged recogniser](transcription-trial.md#packaged-imports)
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

### Revised desktop after b334f24

We repeated the handover with a clean profile, no model weights,
no IP sockets and only the package's own tools on the search path.
At 1150 × 760 and 940 × 560 the prepared project played through a
private PulseAudio sink. The exported stereo files kept their original
layout. The four default selections produced five files in mono.
Selecting all current formats produced ten files. A saved PNG-only
choice selected nothing. An existing PNG survived while the MP4 and
other three default outputs succeeded. An invalid destination reported
five unsaved files, not a completed job.

The same cut, advert and sting produced the same speech and music
positions as before. Stereo audio in each format and all 1,779 decoded
video frames matched the control. The MP4 ended 19.955 ms after the
audio. Both outro channels correlated at 0.999999 with the master.
MP3 tags and cover survived. The MP3s measured 1,142,160 bytes in mono
and 1,735,755 bytes in stereo, both 59.280045 s. Studio showed the
actual sizes and duration to the nearest millisecond.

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

The initial engineering recommendation was to defer release of each
setup change (WW-1059, WW-1060), [text correction](guigui.md#correcting-a-transcript)
(WW-1061), export setup (WW-1062), transcripts (WW-1063), chapters
(WW-1064), audio (WW-1065) and video (WW-1066). All are implemented.
Martin has since [reviewed the desktop](guigui.md#producer-feedback-on-b334f24)
and requested changes. A second presenter has not
completed a handover. A clean profile is not a second machine.

**Apple silicon:** the package definition evaluated. We did not build,
import, play or export on a Mac. The Linux comparisons do not establish
macOS parity.

## What the producer sees

At `e5fe701`, **Models** opens from the opening screen and project menu.
It controls future imports on this computer. Chapter names belong in
**Running order**. The [proposed navigation](../DESIGN.md#proposed-workspace-navigation)
moves episode details from Export to Show.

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

### Linux Matters show profile

**Assessment, not implemented.** The [project metadata](../../internal/review/publication.go)
already holds the show, episode number, title, date and outputs. The
[encoder](../../internal/encoder/encoder.go) already titles the audio
as `number: title`. Keep the bare title for the website and thumbnail.

The supplied website template matches `../website/content/episode/Template.md`.
The site and upload scripts establish the following contract:

- The producer pastes the complete draft into `content/episode/N.md`.
  A Save as dialogue should suggest the same filename. The producer
  wants one editable Markdown document and no suggested release date.
  Keep `draft: true`. The release scheduler ignores drafts. Give the
  publication picker an explicit time zone and emit an offset in
  `Date`. The recording date is a separate fact.
- The feed uses `summary` for iTunes. Check the supplied template's
  plain-text rule, including no single quotes, and show a 240-character
  counter. Preserve Markdown in the notes, not in the summary. Flag
  HTML and relative links. Do not rewrite the producer's prose.
- Default to `apope`, `mjohnson` and `mwimpress`. Use website identifiers
  for hosts, guests and sponsors, not microphone names. Leave guests
  and sponsors empty unless selected. Preserve the cover and banner
  paths, image list, clean rating and feedback footer.
- Derive `https://audio.linuxmatters.net/LMPN.mp3` from the episode number.
  Use the final MP3's integer byte count and whole seconds formatted as
  `HH:MM:SS`, as in `../website/scripts/mp3-upload.sh`. Do not fill in
  zeroes or use another format's measurements when the MP3 is missing.
- The video template shares the title, summary and episode number.
  Insert named [programme timestamps](../../internal/render/text.go)
  after the show notes link, before the feeds. Keep warnings outside
  the copied text. Leave the section out if there are no names.
  Keep both service IDs optional until upload. The website embeds
  the YouTube ID and the PeerTube short ID, not full links.

The four WAV masters under `../assets/Audio/` are 16-bit stereo at
44.1 kHz. A trial FLAC conversion of the intro, both bumpers and the
outro totalled 3,971,230 bytes. The [two measured joins](episode-mix.md#episode-98-segment-gaps)
used different voice entries. Check the preferred cue for each bumper
by ear before making it a default. Keep adverts episode-specific.
Retain the [cover attribution](../../internal/encoder/NOTICE.md),
[background and font conditions](../../internal/video/README.md) and
music credits. A local PIN does not change redistribution rights.

#### Supplied templates

These are the source texts for the built-in profile, not episode data.
The example date, number, byte count and duration are placeholders.
Do not use them as defaults. Studio must work without the website checkout.

Website draft:

```markdown
---
draft: true
title: "Five word title goes here"
summary: "No single quotes or HTML or Markdown. Will be truncated by iTunes, so keep it 240 chars or under"
Date: 2099-01-28T15:30:00+00:00
podcast_file: "https://audio.linuxmatters.net/LMP0.mp3"
podcast_duration: 0:00:00
podcast_bytes: 0
episode: "0"
#youtube: "The ID of the YouTube video (not the full URL)."
#peertube: "The ID of the PeerTube video (not the full URL)."
hosts:
 - apope
 - mjohnson
 - mwimpress
guests: []
sponsors: []
episode_image: "img/linuxmatters-3000x3000.png"
episode_banner: "img/episode/linuxmatters-banner-3000x750.webp"
explicit: "clean"
images:
 - "img/linuxmatters-3000x3000.png"
---
In this episode:
- Person... Markdown only! No HTML! **No relative links!**
- Other person... Markdown only! No HTML! **No relative links!**
- Third person... Markdown only! No HTML! **No relative links!**

You can send your feedback via `show@linuxmatters.sh` or the [**Contact Form**](https://linuxmatters.sh/contact/). If you'd like to hang out with other listeners and share your feedback with the community, you can join us on:

- The [**Linux Matters Chatters**](https://linuxmatters.sh/telegram) on Telegram.
- The [**Linux Matters Subreddit**](https://www.reddit.com/r/LinuxMatters/).

If you enjoy the show, please [**consider supporting us**](https://linuxmatters.sh/support/).
```

Video title: `<nn>: <title>`. Use the following description for both
YouTube and PeerTube. Insert the timestamp lines after the episode link
when the finished programme has named chapters.

```text
*Summary*
<episode_summary>

_Show Notes_
✪ https://linuxmatters.sh/<nn>/

*Podcast Feeds*

⊚ *Apple Podcasts:* https://geo.itunes.apple.com/podcast/feed/id1682797246
⊚ *Spotify:* https://open.spotify.com/show/388W00MbvHGI69accqEHQK
⊚ *RSS:* https://linuxmatters.sh/episode/index.xml

*Community*

• *Linux Matters Chatters:* https://linuxmatters.sh/telegram
• *Linux Matters Subreddit:* https://www.reddit.com/r/LinuxMatters

*Feedback Loop 🎔*

• *Contact Us:* https://linuxmatters.sh/contact/
• *Support Us:* https://linuxmatters.sh/support/

#Linux #OpenSource #SelfHosted #Desktop #Terminal
```

### Export review of e5fe701

Martin's review supersedes the separate PNG row, automatic refusal to
replace files, terminal-style audio animation and software-only video
in the original checks below. These changes await implementation.

We captured the installed Linux desktop at 1150 × 760 and 940 × 560
on copies of the same prepared edit. We recorded progress at 210 ms
intervals, reopened the panel, repeated the export and restarted Studio.

- **Setup:** the [layout](../../experiments/guigui/export_panel.go)
  divides spare height among all rows and puts Status at the far edge.
  At the larger size the row spacing grew from 50 to 56 pixels when
  MP4 was unticked. The MP4 checkbox moved down 15 pixels. The thumbnail,
  playback action and caption control remained. Use compact, stable rows.
  Label the actions **Cover art**, **Video thumbnail** and **Preview**
  with icons. Hide the video actions when MP4 is off. Keep the tags
  under Cover art. Keep the automatic thumbnail out of the selection
  and progress lists. Report a thumbnail failure against the video.
- **Files:** the previous job listed ten outputs as saved or needing
  review while the form called them ready. A repeat export mixed the
  programme before reporting ten separate conflicts. On restart all
  ten files remained but Results disappeared. The [preview](../../experiments/guigui/export_preview.go)
  also drops its play icon when Results appears. A proposed **Exported
  files** view would use the full width for name, size, modified date
  and time, warnings and a delete action. Give it a folder icon and
  enable it only for real outputs. Group the thumbnail with its video.
  Name it explicitly when asking to delete or replace it. Compare an
  empty destination, a partial export, a restart and a repeated export.
- **Progress:** the MP3 capture showed 61% on one bar and four of eight
  segments on another. The animated star conveyed no measurement.
  Video used a speed trace about 54 × 17 pixels at both window sizes.
  Keep video's four gauges for both jobs and enlarge the trace.
  Use one gradient bar, without the star or the segmented copy.
- **Hardware:** [Studio](../../internal/video/video.go) forces
  `libx264`. Visualiser checks NVENC, QSV, VA-API and Vulkan on Linux,
  and VideoToolbox on macOS, before software. On this AMD system
  Studio's packaged FFmpeg 9.0.2 encoded synthetic RGBA through both
  `h264_vaapi` and `h264_vulkan`. FFprobe confirmed 30 H.264 Main
  frames at 1280 × 720 with AAC. Keeping Studio's output colour flags
  caused filter negotiation to fail on both paths. The working trial
  applied the following filters after scaling, before encoding:
  `format=nv12,setparams=range=full:colorspace=smpte170m:color_primaries=smpte170m:color_trc=smpte170m,hwupload`.
  This establishes local encoder support, not a Studio hardware export
  or a macOS result. Check decoded colours as well as stream tags.

### Live export progress

The following records the earlier brief and checks at `e5fe701`.
The [later review](#export-review-of-e5fe701) replaces the software-only
assumption and the Encoder animation below. Keep its measurements.

Use Jive Visualiser as the main reference for the running export.
The original comparison checked the finished video but missed the
display that the producer watches while making it. Draw the gauges,
bars, icons, spectrum and image natively. Do not reproduce a terminal
with text characters or loop the eight-second preview.

We inspected the animated `../jive-visualiser/pages/demo.webp` at
`69d8c1a` against `internal/ui/{progress,spectrum,widgets}.go`,
`internal/theme/theme.go` and `cmd/jive-visualiser/pass2.go` in that
repository. The demo shows analysis at 3.75 s and the wait for the first
render frame at 4.125 s. Between 6.75 s and 9 s, progress rises from
41% to 78%. The gauges stay still while their values, speed trace,
spectrum and picture change. Use that sequence to judge the result.

1. **Analysis:** name the pass and show activity immediately. When the
   total is unknown, show elapsed time and any measured frame count.
   With a total, animate a crimson to yellow bar and align the percentage
   at its right edge. Reset the bar when rendering starts.
2. **Rendering and encoding:** keep the bar above four aligned gauges.
   Use clear icons, readable units and fixed digit widths. The gauges
   describe the current pass, not the whole export queue.

   | Gauge | Measurement |
   | --- | --- |
   | Time | Elapsed wall time and estimated total time (elapsed divided by the completed fraction). |
   | Speed | Programme time rendered divided by elapsed time, as a multiple of real time. Plot the last 12 samples beside it. |
   | Size | Bytes written to the current output, displayed in readable units. |
   | Time remaining | Estimated total minus elapsed. Withhold estimates until there is enough measured work. |

3. **Frame and codecs:** put the current and total frame count opposite
   the video codec, encoder, audio codec and actual sample rate. Add an
   explicit CPU or GPU label for the encoder in use. The demo names
   `h264_vulkan`. Studio currently uses H.264 via `libx264` on the CPU
   with AAC audio. Do not infer GPU encoding from a detected device,
   transcription acceleration or the desktop renderer. This change
   does not require a new encoder.
4. **Spectrum and picture:** mirror 32 measured bands into 64 columns
   with bass at the centre. Smooth each height towards the latest sample
   and colour it from crimson through orange to yellow by level. Draw
   the spectrum above a scaled sample of the actual frame being rendered.
   Keep the last image between updates. Visualiser animates at 60 ms
   intervals and samples the picture no more than once per 100 ms.
   Check silence as well as changing speech and music.
5. **Completion:** replace the live estimates with per-file results,
   warnings, failures and the actual MP3 size and duration. Omit the
   chart of time spent on each stage.

- **Encoder:** see `../jive-encoder/internal/ui/{encode,views,styles}.go`.
  The cyan shimmer cycles through a dot, a solid star, an outline and a
  burst every 133 ms per step. The bar reveals a fixed indigo to light
  grey gradient from left to right. Eight slanted segments reflect the
  same fraction. Draw the forms, not font characters. Keep the shimmer
  moving while the master is being prepared. Show elapsed and remaining
  time, speed, input and output formats, rates and channels. Show the
  bitrate and mode when they apply.
- **Studio:** at `b334f24`, [audio](../../internal/encoder/encoder.go)
  waits for completion and [video](../../internal/video/video.go)
  reports a fraction every third frame sent to FFmpeg. That is not
  confirmation of encoding. Expose measured work during mixing, analysis
  and encoding. Reuse the [spectrum](../../internal/video/spectrum.go)
  for the current frame. Animate independently of progress reports.
  Never block encoding on a repaint, invent levels or advance a failed
  job to 100%. Keep the job running when the panel closes and restore
  its live state or results on return.

**Timed Linux checks:** we played the animated reference and ran both
reference tools on disposable material. We compared successive captures
of the old and revised desktops at both window sizes. The revised
[display](../../experiments/guigui/export_live.go) replaced the form
during master preparation. The audio shimmer continued between reports.
Closing the panel and reopening it returned to the active encoder with
the file states intact.

- In a 399.28 s export the analysis capture read 6,559 of 11,979 frames.
  The render pass started at zero. The live picture and mirrored
  spectrum fell flat during 83 s of silence and resumed with sound.
  FFprobe counted 11,979 frames and identified 44.1 kHz AAC.
- In a 2,016.280045 s stereo export Studio showed 33,292 of 60,489
  encoded frames, 86.5 MB and 18.3 times real time. The corresponding
  FFmpeg report counted 33,292 frames, 86,507,681 bytes and 18.4 times
  real time. Studio includes the start of the pass in elapsed time.
  All four audio decodes (FLAC, WAV, MP3 and MP4) returned 88,917,950
  frames per channel. FLAC and WAV matched exactly. The finished MP3
  measured 48,703,500 bytes.

### Where chapters and captions go

**Revised exporter:** write chapter titles and times into
the selected media where supported. Use one set of named segments
from the finished mix. A chapter is a navigation point. A timestamp
list is the same information formatted for a description. A caption
is a piece of dialogue with a start and end time for on-screen reading.
Markdown is for editing and reading the transcript, not timed playback.

We tested two chapters and overlapping captions in three seconds of
synthetic media with FFmpeg and FFprobe 9.0.2. mpv 0.42.0 read the
chapters and subtitle tracks using the same FFmpeg version. This checks
the containers, not every player or the Studio exporter at `b334f24`.

| Media | Chapter representation that worked | Caption result |
| --- | --- | --- |
| MP3 | [ID3 CHAP and CTOC](https://id3.org/id3v2-chapters-1.0) | No WebVTT track |
| M4A and MP4 | QuickTime chapter track and Nero `chpl` | Selectable `mov_text`, not direct WebVTT |
| Ogg Opus | [Xiph chapter comments](https://wiki.xiph.org/Chapter_Extension) | No WebVTT track |
| FLAC | Explicit Xiph comments, timestamp before name | No WebVTT track |

Mapping chapters alone silently lost them in FLAC. Reordering its
comments lost a title. Keep the lossless master intact unless the
chapter tags survive readback. Do not assume that WAV carries them.
In MP4 and M4A, converting WebVTT directly dropped the speaker markup
and cut a cue short at the next speaker's start. Use literal names and
split the timeline at cue edges to display both speakers during an
overlap. Preserve the original overlapping cues in the WebVTT export.
Never embed an unreviewed transcript by default.

**Player checks after the change:** FFprobe and mpv read five named
chapters from the prepared edit. MP3's ID3 times were correct, but
mpv 0.42.0 subtracted the 1,105-sample encoder delay (25.056 ms).
`--rebase-start-time=no` restored the stored times. We did not shift
the tags for one player. The clipboard rounded the shared transition
forwards to 00:26 and warned about short chapters.

- FFmpeg's automatic Opus mapping shifted some starts by a second.
  Studio now writes explicit timestamp and name pairs for Opus and
  FLAC. Before keeping the FLAC comments, Studio reads the titles and
  times back and compares audio packet hashes with the original.
- When Segment 1 had no name, the QuickTime track moved the first later
  chapter to zero. With Nero chapters alone, both MP4 and M4A kept all
  four later titles. The first started at 25.210023 s. This path needs
  a final movie box ending in user data and permits up to 255 chapters
  and 255 UTF-8 bytes per title. Otherwise Studio warns rather than
  shifting a marker or truncating a title.
- The MP4 movie clock uses the AAC sample rate. Combining the original
  clocks had corrupted the opening title with captions enabled. Both
  versions now keep all 2,614,250 audio frames. In mpv, 16 WebVTT cues
  became 18 selectable MP4 intervals. Both overlaps and the correction
  remained visible at the right times. Neither advert carried captions.
  Results flagged the adverts and the phrase split by an edit.

| Destination | What to supply |
| --- | --- |
| [Apple Podcasts](https://podcasters.apple.com/support/5482-using-chapters-on-apple-podcasts) | Supports chapters in file metadata, feeds or descriptions. Other players vary. |
| [Podcasting 2.0](https://podcasting2.org/docs/podcast-namespace/tags/chapters) | A feed can link to external chapter JSON and a [transcript such as WebVTT](https://podcasting2.org/docs/podcast-namespace/tags/transcript). Keep these available on request. |
| [PeerTube](https://docs.joinpeertube.org/use/create-upload-video#chapters) | Supports chapters from the media container or description. Supply WebVTT for manual captions and the PNG for a custom thumbnail. |
| [YouTube](https://support.google.com/youtube/answer/9884579?hl=en) | Copy chapter lines into the description. Supply [timed captions](https://support.google.com/youtube/answer/2734698?hl=en) and the custom PNG separately. Do not rely on MP4 chapter import. |

No live upload was tested. Neither service documents ordinary MP4
subtitle tracks as a replacement for uploading captions. Keep **Copy
timestamps** available separately from the video file. Keep a single
caption export for both services rather than exporting multiple subtitle
formats. The four default selections produce five files: FLAC, MP3,
MP4, its PNG thumbnail and the corrected Markdown transcript.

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

* Start a named opening at zero. Skip unnamed segments. For later chapters, default to the
  bumper start, after any shared advert. Without a bumper, use the retained
  segment boundary. Do not create a chapter for an advert alone. Flag a
  removed anchor rather than guessing where the next topic starts.
* Select corrected, speaker-labelled Markdown by default for the transcript.
  Exclude the preamble, ending, cuts and muted contributions.
  Keep simultaneous voices separate. A fold has no effect on the result.
* Time WebVTT captions to audible speech, not the bumper start. Keep
  uncertain or partly cut words visible for review. The microphone
  transcripts do not cover a separately supplied advert. Flag that gap
  rather than claiming complete captions.
* Offer [Podcasting 2.0 chapters](https://podcasting2.org/docs/podcast-namespace/tags/chapters)
  as JSON and a timestamp list for video descriptions. [YouTube](https://support.google.com/youtube/answer/9884579?hl=en)
  requires a first entry at 00:00, at least three ascending timestamps
  and chapters of at least ten seconds. Do not invent chapters to qualify.

The Linux Matters site at `2f1453c` supplies the MP3 URL to MediaElement.js
7.0.7 without chapter or caption controls. Embedding chapters alone will
not add a chapter menu. Under `../website/themes/podly/layouts/`,
`episode/single.html` and `partials/episode-latest.html` render a separate
transcript through `readFile` and `markdownify`. The feed in
`episode/list.rss.xml` declares `text/plain` and has no chapter link.
Do not relabel Markdown as plain text. In the local build, episodes
1 to 13 advertise `/static/transcripts/` but the files are under
`/transcripts/`. We did not check production redirects. Website and
feed changes are separate from Studio.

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
