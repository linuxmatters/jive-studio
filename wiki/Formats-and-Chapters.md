# Formats, chapters and captions

Studio uses one finished mix for its audio, video and text outputs. Select the formats in Export to produce the files needed for your publication. See [Preview and export](https://github.com/linuxmatters/jive-studio/wiki/Preview-and-Export) for destinations and file protection.

## Format settings

Names are as on the Export screen. The programme rate is the highest sample rate among your recordings and music clips. Bit rates are for mono or stereo.

| Format | File | Ticked by default | Settings |
| --- | --- | --- | --- |
| FLAC | `.flac` | Yes | FLAC, 24-bit, programme rate |
| MP3 | `.mp3` | Yes | MP3, constant 112 or 192 kb/s, 44.1 kHz |
| MP4 video | `.mp4` | Yes | H.264 video, 1280 × 720, 30 frames per second. AAC audio at 192 kb/s, at the standard AAC rate nearest to the programme rate |
| Thumbnail | `.png` | With MP4 video | PNG. Not selectable on its own |
| Transcript | `.md` | Yes | Markdown text |
| WAV | `.wav` | No | PCM, 24-bit, programme rate |
| AAC in M4A | `.m4a` | No | AAC-LC, constant 64 or 128 kb/s, 44.1 kHz |
| Ogg Opus | `.opus` | No | Opus, variable 32 or 48 kb/s, 48 kHz |
| WebVTT | `.vtt` | No | Timed captions |
| Feed chapters | `.chapters.json` | No | Podcasting 2.0 chapter JSON |

Studio keeps the level of the recordings and does not normalise loudness. When presenters are loud together, it clips the few samples that pass full scale. It fades each voice for 2.5 ms at every cut and mute.

## What each format contains

The metadata below describes Studio's exports, not every feature of each file format. Profile artwork and non-empty episode tags are included only where supported. Use **Cover & tags** to inspect the resolved values for your episode.

| Format | Artwork | Episode tags | Chapters | Transcript or captions |
| --- | --- | --- | --- | --- |
| FLAC | None | None | Xiph comments | None |
| WAV | None | None | None | None |
| MP3 | Embedded PNG | Up to six | ID3 CHAP and CTOC | None |
| AAC in M4A | Embedded PNG | Up to six | QuickTime and Nero | None |
| Ogg Opus | None | Up to six | Xiph comments | None |
| MP4 video | Video artwork and separate PNG thumbnail | Title without episode number | QuickTime and Nero | Optional selectable captions (`mov_text`) |
| Transcript | None | None | None | Corrected speaker-labelled Markdown text |
| WebVTT | None | None | None | Separate timed captions |
| Feed chapters | None | None | Podcasting 2.0 JSON | None |

The six possible audio episode tags are title, artist, album, date, comment and track. The title includes the episode number when both fields are set. Studio omits empty tags. Artist and album default to the show name where the profile supplies no override. The date is the publication date, not the recording date, so Studio omits it until you set the publication time. If the tag changes after an MP3 export, Studio marks that MP3 as out of date.

MP4 video always creates its companion PNG thumbnail, and nothing creates the thumbnail without it. Select Transcript for Markdown text. For chapter text, use **Copy timestamps** in Cover & tags instead of a file.

## Name and check chapters

In [Order](https://github.com/linuxmatters/jive-studio/wiki/Order-the-Programme), enter a **Chapter title** for Segment 1 and each later segment you want listeners to navigate to. Chapters use finished programme time, including music and calls to action, rather than recording time.

- A named Segment 1 starts at zero, including any intro.
- A later named segment starts at its bumper, after any call to action at that point. Without a bumper, it starts at the retained segment boundary.
- Unnamed segments and calls to action alone do not create chapters.
- If an edit removes a chapter anchor, restore the incoming passage or move the marker. Studio reports the problem rather than guessing a time.

Name Segment 1 for the widest player support. When the opening is unnamed, M4A and MP4 use Nero chapters alone to preserve the first later chapter's actual start. This mode permits up to 255 chapters and 255 UTF-8 bytes per title. Studio warns and omits the chapters if it cannot write them without shifting or truncating the titles. Playback support varies by player.

Choose **Feed chapters** to create a separate chapter JSON file for a feed that supports Podcasting 2.0. Select **Copy timestamps** in Cover & tags to copy named chapters for a video description instead of creating another file. For YouTube, check that the first chapter starts at 00:00, at least three timestamps appear in ascending order and every chapter lasts at least ten seconds. Studio warns when the programme does not meet these timing requirements. It does not invent chapters to meet them.

## Review the transcript and captions

The Markdown transcript contains the corrected, speaker-labelled conversation, not the Show Notes draft. The transcript, WebVTT and embedded captions use the project language for spacing and line breaks, and so does the thumbnail title. Studio excludes the preamble, excluded ending, cuts and muted contributions. Folding the transcript in Edit has no effect on the export.

Select **WebVTT** for a separate caption file. Studio times captions to audible speech in the finished programme and preserves overlapping speakers as separate cues. To add a selectable caption track to the video, select **Embed reviewed captions** beneath MP4 video. Studio resets this choice each time you open Export. Embedded captions show simultaneous speakers together during overlaps.

Review the warnings for untimed words and words or corrected phrases split by edits. Studio omits these from the exported text. Calls to action have no captions because the transcripts of the recordings do not contain their dialogue.

## Supply the files to your host

| Destination | Files and text to prepare |
| --- | --- |
| [Apple Podcasts](https://podcasters.apple.com/support/5482-using-chapters-on-apple-podcasts) | Audio with embedded chapters where supported, or chapters through the feed or description. |
| [Podcasting 2.0](https://podcasting2.org/docs/podcast-namespace/tags/chapters) | Feed chapter JSON and optionally a separate WebVTT transcript. |
| [PeerTube](https://docs.joinpeertube.org/use/create-upload-video#chapters) | MP4 with chapters or chapter lines in the description, separate WebVTT captions and custom PNG thumbnail. |
| [YouTube](https://support.google.com/youtube/answer/9884579) | MP4, chapter lines in the description, separate WebVTT captions and custom PNG thumbnail. |

Do not rely on video services to import ordinary MP4 subtitle tracks. Studio's checks cover local media and players, not live uploads. Use the separate caption and thumbnail uploads supported by your destination.

See [Prepare publication text](https://github.com/linuxmatters/jive-studio/wiki/Publication-Text) for the description and Show Notes drafts.
