# Finishing a Linux Matters episode in Studio

21 December 2026. **Use one finished mix for the audio, video, transcript
and chapters.** Start with a prepared project that a second presenter
can open offline. Let them correct a name, title the segments, check the
artwork and export without installing another Jive tool.

The original source comparison used Studio `8226cfa`, Jive Encoder
`31ef06c`, Jive Visualiser `69d8c1a` and the Linux Matters website
`2f1453c`. The engineering checks below use the new editor and disposable
projects. They compare local outputs, not published releases.

For current instructions, see [Preview and export](../../wiki/Preview-and-Export.md),
[Formats, chapters and captions](../../wiki/Formats-and-Chapters.md) and
[publication text](../../wiki/Publication-Text.md). The proposals and
checks below record earlier revisions and do not replace those guides.

## Bindings-only delivery

22 December 2026. The Linux x86-64 desktop exported and replayed a
complete episode without media programs. The Linux packages are ready
for private testing. This is not a listening review, an Apple silicon
result or approval to replace either standalone tool.

### Library and source checks

We traced [both sibling implementations](#reuse-the-export-code) again
at Encoder `31ef06c` and Visualiser `69d8c1a`. Compared with `8a5a4c4`,
Studio `21532fd` and `fad1adf` added native packaging but also built a
second media toolchain. We kept the native runners, launchers, model
support and isolated recogniser. The desktop, studies and tests now
use the Go bindings instead of those programs.

| Application | Statigo source and archive | Library profile |
| --- | --- | --- |
| Encoder | `47ba8e8d26bcace3020c2d58ea684ff6677798a8`, 8.1.2.1 | Default |
| Visualiser | `be64a644da808f433d03b56b24b7d094ec39f3c5`, 8.1.3.0 | Default |
| Studio | Same as Visualiser, including headers | Default with x264, replacing `-tags=embedded` and OpenH264 |

[Nix](../../nix/package.nix) and the [native build](../../packaging/runtime.sh)
verify the sources and static archives. The Linux probe returned
`n8.1.3` from `AVVersionInfo`. The Go bindings use MIT terms. The
default static library uses GPL-3.0-or-later, not the embedded library's
LGPL terms. See the [library notices](../../packaging/notices/statigo.txt)
and the application and artwork credits in the source map.

The Linux library has no `mov_text` encoder or decoder. With
`ff "github.com/linuxmatters/ffmpeg-statigo"`, this probe prints
`true true`:

```go
fmt.Println(ff.AVCodecFindEncoder(ff.AVCodecIdMovText) == nil,
    ff.AVCodecFindDecoder(ff.AVCodecIdMovText) == nil)
```

The MP4 muxer does accept timed text. [Studio](../../internal/media/timeline.go)
sets the `tx3g` description and writes length-prefixed UTF-8 packets.
Statigo read back intervals at 100 to 300, 300 to 500 and 500 to 900 ms.
Both speakers appeared in the middle interval. This checks the samples,
not how a third-party player displays them. Statigo also lacks a chapter
allocator. Studio sizes the native type behind the pinned `AVChapter`
wrapper, allocates it through Statigo and transfers ownership to the
format context. Recheck that layout on a bindings update.

### Signals and failure cases

Encoder's filter graph, not the sink format alone, converts the private
master. We encoded a half-scale 440 Hz tone for 30 seconds plus 137
samples at 44.1 and 48 kHz, both mono and stereo with a silent right
channel. All 12 files retained the last 128 samples of signal. Every
right channel stayed silent.

| Format | 44.1 kHz input | 48 kHz input |
| --- | ---: | ---: |
| MP3 samples after 1,105 samples of delay | 1,323,137 | 1,323,126 |
| M4A presented samples at 44.1 kHz | 1,323,137 | 1,323,126 |
| Additional decoded AAC padding | 895 | 906 |
| Opus samples at 48 kHz | 1,440,150 | 1,440,137 |

The M4A movie clock uses 44,100 ticks per second. The declared end
matches the MP3 duration, not the padded AAC frame. FLAC tagging
preserved all ten packet payloads, times and durations and all 44,102
stereo frames. FLAC, MP3, M4A, Opus and MP4 retained chapters at 0 and
5,760 ms. With an unnamed opening, Nero alone preserved a first named
chapter at 700,045 microseconds in both M4A and MP4.

We tested x264 first. On AMD `1002:1586`, automatic selection tried
NVENC (no CUDA library), QSV (device error `-5`) and then VA-API.
VA-API and a separate Vulkan run worked. All three working paths
produced 31 pictures for 44,801 samples at 44.1 kHz. Stereo leakage
ratios were 0.000022253 and zero. For RGB 241/88/27, the first and
last decoded pictures gave full-range BT.601 YCbCr 127/72/209 on
both devices and 127/71/209 with x264.

A forced encoder failure after two pictures restarted the movie in
software. A 256-byte file limit after mixing failed the M4A trailer
and close and the MP4 close with error `-27`. Studio did not retry the
file error on another device. Both failed replacements and cancelled
jobs preserved the previous bytes and receipts. A failed MP3 did not
prevent a separate WAV from finishing.

### Same episode, two edits

We copied each project and its recordings with relative paths and
timestamps intact. We used separate destinations, read the earlier
exports without modifying them and checked the original hashes. The
supplied reference came from the earlier edit, not the latest project.

| Measurement | Earlier edit, 175 cuts | Current project, 202 cuts |
| --- | ---: | ---: |
| Mono WAV and FLAC samples at 44.1 kHz | 79,301,444 | 78,673,768 |
| Finished MP3 seconds | 1,798.218685 | 1,783.985669 |
| Finished MP3 bytes | 25,487,369 | 25,288,055 |
| H.264 pictures at 30 fps | 53,947 | 53,520 |
| Last picture ends after audio by | 14.649 ms | 14.331 ms |
| Reviewed cues / embedded intervals | 572 / 592 | 581 / 601 |

The earlier WAV and FLAC matched every reference sample. Correlation
between the old and new decoded MP3s was 0.99996774. For MP4 audio it
was 0.99999807. Root mean square differences were 0.00064932 and
0.00016700 respectively. Five decoded 1280 × 720 pictures, including
the first and last, matched every reference RGB value. The PNG and
Markdown matched byte for byte. Chapter names and starts agreed at
0, 607.473 and 1,098.744 seconds. The reference MP4 has no subtitle
track. A separate captioned export supplied the WebVTT and feed JSON
comparison, including 21 overlaps.

The newer edit removed another 627,676 samples. Its WAV and FLAC matched
each other. After aligning the ends, its final eight seconds matched the
earlier FLAC exactly. Both edits preserved the episode tags and 3000 × 3000
covers. AAC presentation ended at the master length despite 188 and 152
extra decoded samples respectively. Opus differed from the rounded
target by zero and one sample.

### Playback, ownership and packaging

The full reference decoded to 39,650,722 samples per playback channel at
22,050 Hz. The last picture covered 412 samples. Seeks to pictures
28,611, 53,912 and 53,946 matched sequential decoding. The largest
audio difference after the outro seeks was 9.32 × 10⁻¹⁰. Forty cancelled
workers left the original seven file descriptors open. The player now
rounds to the nearest audio sample before choosing a picture. This fixes
an early jump at an exact picture boundary and a missed partial picture
at the right edge.

Reopening verified the local MP3. Changing destination or opening offline
retained the saved measurements without granting ownership. Selecting a
file measured it without creating a receipt. A changed title invalidated
the old movie and MP3. Manual text and both video identifiers survived
save and reopen.

At 940 × 560, 1150 × 760 and 1640 × 940, we compared the desktop with
`fad1adf`. Selecting 370 ms with 220 ms of overlap and muting one voice
gave identical pixels and project bytes. Undo restored the source bytes.
Both repair links worked. Correcting the episode number left the locked
profile visible. We also checked the audio-only spectrum, sample
cancellation, chapter jumps, repeated seeks, pause, restart, outro,
replay, replacement and confirmed deletion.

The Linux x86-64 Nix package and extracted tar and Debian packages
exported a warning-only 16.242-second excerpt in the background.
Reopening Export restored progress. The verified movie produced moving
pictures and non-silent audio in a paced virtual sink. Pause held the
picture. The native builds used an Ubuntu 24.04 sysroot on NixOS, not
an installed Ubuntu desktop. The loader resolved the bundled SoXR and
CrispASR libraries without shared codecs or Nix paths. Both archives
included 27 notice files and passed the snapshot checksums.

The full exports and independent read-back ran with an empty search
path and Linux seccomp restrictions on process creation and execution.
The package checks counted only the initial desktop execution or the
launcher, `readlink`, `dirname` and desktop. The transcription test
fixture separately needs Bash. The library reports a deprecated
`sample_fmts` sink option in Statigo's audio filter helper.

The [first native Mac run](https://github.com/linuxmatters/jive-studio/actions/runs/51091788872)
decoded limited-range video from full-range samples. At `cc7d6ca` Studio
passed NV12 frames directly to VideoToolbox instead of allocating a
video-range hardware pool. The [next Apple silicon build](https://github.com/linuxmatters/jive-studio/actions/runs/51093162000)
passed the same decoded colour and timestamp checks, verified the app
signature and ran both executables. The test permits software fallback.
It does not establish which encoder ran, Finder launch or desktop playback.
Martin has not reviewed sound, timing or the desktop interactions.

The [static SoXR comparison](resampler.md#static-and-shared-soxr)
records the subsequent change from the bundled shared library.

## Inspecting outputs after 0ded105

22 December 2026. This [workspace review](guigui.md#workspace-review-after-0ded105)
revises the location of publishing controls and the behaviour of Preview.
Keep the [supplied templates](#supplied-templates) and the existing media
contracts. The proposals below are not installed desktop results.

### What the files actually contain

The [cover panel](https://github.com/linuxmatters/jive-studio/blob/cd1ce8b32f1a9671243dcded8a8bb9abb6b3a7cf/experiments/guigui/export_preview.go) already
shows the six non-empty episode tags that [Studio](../../internal/encoder/encoder.go)
and Jive Encoder write: title, artist, album, date, comment and track.
We compared `../jive-encoder/internal/encoder/metadata.go` and `output.go`
with Studio's presets and checked sample files with `ffprobe`. Encoder's
episode 67 MP3, M4A and Opus had all six tags and no chapters. Only MP3
and M4A had covers. Studio adds chapters independently.

| Studio format | Episode tags | Artwork when supplied | Named chapters |
| --- | --- | --- | --- |
| MP3 | Six | Embedded PNG | ID3 CHAP and CTOC |
| M4A | Six | Embedded PNG | QuickTime and Nero |
| Opus | Six | None | Xiph comments |
| FLAC | None | None | Verified Xiph comments |
| WAV | None | None | None |
| MP4 | Bare title | Separate PNG thumbnail | QuickTime and Nero |

For a late first named chapter, M4A and MP4 use Nero alone to preserve
its start. See the [container checks](#where-chapters-and-captions-go).
The supplied episode 98 MP3, FLAC and MP4 contained three named chapters.
The MP3 contained the six tags and 3000 × 3000 artwork. The thumbnail
was 1280 × 720. The project postdates those files. Use the
[matched render](#linux-production-checks-after-f208b6a) for timing,
not file modification dates.

**Proposal at 0ded105:** turn Cover & tags into an inspection view.
Pair the actual cover and dimensions with aligned labels and resolved values. List
chapter names and finished programme times below. Link each to Order.
Show only the selected formats' differences, including omissions.
Keep copying timestamps distinct from embedding chapters, exporting
feed JSON or adding captions. Verify the table against decoded outputs.

Destination already accepts typed paths and dropped folders. Add a native
folder picker in the [file sidebar](../DESIGN.md#export-episode).
Changing the destination should refresh existing files and relevant
measurements. Never treat a file as safe to replace merely because its
name matches. Keep Exported files separate from the next job's selections.

### Which MP3 supplies Show Notes

With a clean local configuration and a copy of the supplied MP3 beside
the project, reopening showed **No local MP3 record**. The draft still
contained `00:29:58` and `25487368`. The copied file measured
1,798.218685 s and 25,487,368 bytes. Changing a join produced **MP3 out
of date** and cleared the generated measurements. These warnings have
different causes. A missing local record does not prove an edit changed.

At `0ded105` the [panel](https://github.com/linuxmatters/jive-studio/blob/0ded105f2dcb2416e91315580d18a8c14d825608/experiments/guigui/website_panel.go)
checks the recorded local file and the [draft](../../internal/review/website.go)
checks the saved measurement against the episode. Neither measures an
arbitrary existing MP3 on reopen. Skipping an existing output is not a
new measurement.

**Proposal:** show the MP3 filename, whole-second duration, exact bytes
and where the values came from above the editor. Recheck on opening,
destination changes, export completion and file replacement or removal.

| Evidence | Behaviour |
| --- | --- |
| Verified current MP3 | Use the final file's measurements automatically. |
| Saved values still match the edit, no local record | Retain them as **Saved with project**. Offer **Locate MP3…**. |
| Existing file without verified provenance | Let the producer choose it and measure it. Distinguish this choice from a verified Studio export. |
| Relevant edit, changed file or missing previously verified file | Explain the mismatch. Offer the appropriate repair, including a fresh MP3 export. Do not present stale values as current. |
| Notes or video IDs changed | Keep valid measurements. No media export is needed. |

Keep measurement independent of permission to replace or delete.
Do not substitute another selected format for the Linux Matters MP3.
Test changing the mix, channel layout, tags and chapter names separately
from confirming an unchanged cue. Check a moved project, an offline
handover, an unrelated same-name file and an export finishing while the
producer edits notes. Preserve manual front matter, body, selection and
caret. Compare the complete clipboard, Save as file and reopened draft.
Verify old video IDs and imported substitutions. Keep generated video
fields selectable and read-only, including automatic programme timestamps.

### What Preview should play

At `0ded105`, the [video preview](../../internal/video/video.go) rendered up to
eight seconds from a temporary mix. It does not decode the exported MP4.
Even with a copied MP4 present, captures at 3, 6 and 9 seconds after the
click showed changing frames. At 12 and 15 seconds the thumbnail was back.
Preparation time is not playback time. Unticking MP4 removed Preview.

| Situation | Proposed playback |
| --- | --- |
| MP4 selected, current export available | Decode and play the actual full MP4 with seeking, not another animation. |
| MP4 selected, no current export | Label the temporary animation as a short sample of the current edit. |
| MP4 unticked | Keep Preview. Play the full current audio mix, even without artwork, branding or a rendered file. |
| Earlier or unverified export | Identify it separately. Never present it as the current edit. |

For audio, show artwork when available, title, current chapter, playback
position, chapter markers and a restrained spectrum driven by the sound.
Keep navigation, restart and play/pause available. Stop the previous
source on a mode change without cancelling an export. Check seeking,
pause, resume, chapter changes and synchronisation through the outro.
Use timed captures and compare the player with decoded media, including
stereo and selectable captions where present. Real playback needs
separate engineering verification from the static layout.

### Linux output checks after 0ded105

22 December 2026. We checked the [native Export workspace](https://github.com/linuxmatters/jive-studio/blob/1f17ed21c91f5e207a31d3ee51aeda082ab84225/experiments/guigui/export_panel.go)
with private copies of episode 98 and new output folders. We inspected
the supplied exports without changing them. The references were Jive
Encoder `31ef06c`, Jive Visualiser `69d8c1a`, the website `2f1453c` and
the approved assets. Studio did not need those checkouts to run.

**Files and repairs.** All three chapter links opened their rows in
Order. The [inspection view](https://github.com/linuxmatters/jive-studio/blob/1f17ed21c91f5e207a31d3ee51aeda082ab84225/experiments/guigui/export_cover.go)
agreed with the six formats in the table above, including absent tags
and artwork. We changed the destination by typing, dropping a folder and
using the Linux folder picker. Five simultaneous blockers stayed
individually actionable. Repairing a profile, number or date left the
other reasons visible. An existing export and a save notice did not hide
two missing recordings. Automatic entries warned but allowed export.
Changing the draft number during export did not rename the running job.
Returning to Progress showed the active job.

Cancel and Skip existing preserved file identities, times and bytes.
A partial skip wrote only the missing file. Replace changed only
verified outputs. An unrelated WebVTT remained intact. The browser
excluded unrelated files after restart. Cancelling deletion kept the
files. Confirmation removed only the named file and refused a file
swapped during confirmation.

**Publication.** The [resolver](../../internal/render/mp3.go) distinguished
verified, saved, selected, changed, missing and stale MP3s. A same-name
file in another destination did not confer ownership. Restoring the
destination restored verification. An offline handover retained the
saved values. Changing the mix, channels, title or chapter invalidated
the measurement. Confirming an unchanged cue or changing a video ID did
not. A background MP3 export retained the notes selection, edited
front matter, body and legacy identifiers.

The copied Show Notes, video title, description and timestamps matched
the complete templates and programme times. The saved Markdown and
reopened draft matched the edited notes. Confirming replacement in the
native Save as dialogue did not overwrite an existing file. The video
fields allowed selection but not edits. The episode MP3 measured
1,798.218685 s. Show Notes displayed 00:29:58 and 25,487,368 bytes for
mono or 43,470,323 for stereo.

**Decoded programme.** The mono FLAC, MP3, Markdown and PNG matched
the supplied bytes. Both audio and video packet hashes matched the
supplied MP4. The cover measured 3000 × 3000 and the thumbnail
1280 × 720. For each channel choice, FLAC and WAV agreed across
79,301,444 frames at 44.1 kHz. The desktop mix ended two native frames
later (0.045 ms). Resampling Opus added one frame. Each MP3 and MP4
channel correlated with FLAC at 0.998237 or better over the final eight
seconds. Stereo remained distinct. The chapters began at 0, 607.473469
and 1,098.744150 s. All 572 WebVTT cues matched the 592 selectable MP4
intervals, including overlaps. None covered the advert.

**Playback.** Each video contained 53,947 frames at 30 fps and ended
14.648 ms after the audio. The decoded bars matched the FLAC spectrum
with no frame lag at the intro, both bumpers, outro and ending. The
[desktop player](https://github.com/linuxmatters/jive-studio/blob/1f17ed21c91f5e207a31d3ee51aeda082ab84225/experiments/guigui/export_player.go) showed
the decoded chapter frame at 607.467 s. Paused outro captures matched.
Over four seconds near the end, channel correlation against decoded
stereo MP4 audio was at least 0.973 for movie playback and 0.997 for the
current mix. Switching sources stopped the old playback. Both decoder
processes exited on close. We checked selectable captions in the output
file, not through an in-app subtitle selector.

**Package.** The Linux x86-64 Nix package ran with Internet sockets
blocked and no user tools on its search path. It reopened the full
episode, verified the MP3 and played both sources through 29:58 after
seeking. We decoded the full exports and sampled desktop playback, not
an uninterrupted half-hour listening session. On a separate unbranded
project the package wrote ten files for nine selected formats, including
feed JSON, WebVTT and an MP4 with a selectable caption track. We played
that whole programme in both modes. Changing channels identified the
earlier MP4 and played an eight-second sample. Reverting restored the
verified video.

We evaluated the Apple silicon package definition only. We did not build
or run it. These results do not establish producer acceptance.

## Episode details and publishing controls

22 December 2026. The production review after `f208b6a` changes the
following requirements. The installed checks below describe the earlier
desktop. Leave the supplied website and video templates intact.

- Keep Linux Matters host, guest and sponsor IDs in the website front
  matter. Supply the normal values from the template and edit exceptions
  in Markdown. Remove these fields from Episode and profile editing.
  Preserve old substitutions, imported profiles and manually edited
  values when refreshing MP3 measurements.
- Use a calendar for the recording date. Prefer embedded recording
  timestamps from the FLAC or WAV files, then file modification times.
  Show conflicting dates for confirmation. Leave an unknown date unset.
  Do not replace saved choices when a file moves to another computer.
- Start an unset publication picker on today at 15:30 in the host zone.
  One confirmation accepts those values. Cancellation changes nothing.
  Show places with the local abbreviation and offset for the chosen day,
  not a list of numbers. Use IANA zone rules. Check London in winter
  and summer, a skipped hour and a repeated hour. Preserve the confirmed
  instant, zone and wall time across handover and retain old fixed offsets.
- Put labelled Copy and Save as icons above the Markdown on the right.
  Compare the complete clipboard and saved text with the draft, including
  the final MP3 byte count and duration. Keep the no-overwrite check.
- Align Copy title and Copy description icons with their respective
  headings. Use selectable, read-only fields. Keep the summary, links and
  programme timestamps together in the scrolling description. Check both
  YouTube and PeerTube against the actual programme, not source time.

### Export readiness and the production reference

Martin saw "Not ready" without an actionable reason before successfully
exporting. At `f208b6a`, `exportPanel.Build` selects one issue and
an existing notice can take precedence. The output rows receive only
a readiness flag. Reproduce competing messages and multiple faults.
Do not assume the voice cue caused the original failure. Test warning-only
export and genuine blockers together, then repair one fault at a time.

The local reference includes FLAC, MP3, MP4, PNG and Markdown. The three
media files report 1,798.219 s of mono audio at 44.1 kHz. The saved project
postdates the exports. Do not treat them as a matched edit without checking.
Use disposable copies and an empty separate destination. Never replace
the originals or attach private material to an issue.

### Linux production checks after f208b6a

22 December 2026. **The reference and the saved edit are comparable.**
Re-rendering a disposable copy reproduced the supplied mono FLAC, MP3,
Markdown and PNG byte for byte. The H.264 and AAC packet hashes matched
the supplied video. The original had no caption track. These checks used
separate destinations and did not replace those files.

- Both channel choices delivered 79,301,444 frames at 44.1 kHz.
  WAV and FLAC agreed sample for sample. The old and new previews
  matched. In the original mix two odd native cues rounded to the
  22.05 kHz preview clock, a total difference of 0.045 ms at the end.
  The final eight seconds of decoded MP3 and MP4 each correlated at
  least 0.9982 per channel with FLAC. Stereo channels remained distinct.
- Chapters started at 0, 607.473469 and 1,098.744150 s. The new MP4
  contained 53,947 frames at 30 fps and ended 14.65 ms after the audio.
  Its selectable track used 592 intervals for 572 WebVTT cues, including
  simultaneous voices. Grouping by the source words rather than the
  corrected length added one cue compared with the baseline render.
  Inserting a word and restoring it kept all cue times unchanged.
  Chapter names, tags, cover and 1280 × 720
  thumbnail matched. See the [transition trials](episode-mix.md#linux-checks-for-ww-1091-ww-1095-and-ww-1096).
- A stale save notice and an existing file no longer hid two blockers.
  Repairing one left the other visible. A locked profile and two invalid
  joins each had a separate link. Two invalid silent chapter markers
  blocked Feed chapters but not FLAC alone. On the shared-advert trial,
  Export listed the automatic intro and both stings. The desktop wrote
  all seven selected formats and the thumbnail without acknowledgement.
  All eight files matched a separate render byte for byte. The cause
  of Martin's earlier blocked attempt remains unknown.
- The website draft used the final MP3 size of 25,487,368 bytes and
  duration of 00:29:58. Clipboard, Save as and the reopened draft agreed
  on all 1,474 bytes, including manual lists and notes. Save as proposed
  `98.md` and refused to overwrite it. Old values and custom profile
  placeholders survived. The forms no longer ask for host, guest or
  sponsor IDs. Episode still asked for YouTube and PeerTube IDs.
- Video fields allowed selection and copying but rejected typing, pasting
  and deletion. The template preserved a 1,335-character summary, Unicode,
  links, literal placeholders and line breaks. With no chapter names,
  timestamps disappeared. After a cut and a shared advert, the links at
  10:09 and 18:19 matched bumper starts at 608.643 and 1099.914 s.
  The first link rounded up past the advert. Copy excluded the warning.
- A packaged offline import used the embedded FLAC and WAV date instead
  of newer file times. A calendar correction survived a copy with
  changed timestamps. Conflicts remained visible until resolved.
  Untagged files with zero timestamps left the field empty. London
  winter and summer offsets, cancellation, a skipped hour and both
  occurrences of a repeated hour were checked. In New York the London
  draft kept `2026-10-25T01:30:00+01:00`. A version 5 project kept
  `2027-01-05T15:30:00+00:00` without acquiring a geographic zone.

The Linux package ran under separate user configurations on one
computer with network access blocked. An exported and imported profile
matched byte for byte, including a 1.5 s intro and a 0.45 s entry.
The old project required a local unlock. The missing-recording check
named the absent file. The Apple silicon package definition evaluated,
but we did not build or run it on a Mac. A second presenter and Martin
have not assessed this version.

## Installed desktop checks

### Desktop review results

**WW-1075, Linux x86-64.** The local desktop changes start from
`e0d65cb`, with the same executable sources as `e5fe701`. The comparison
used disposable copies of the same prepared edit at 1150 × 760,
940 × 560 and 1640 × 940. We ran the Nix package with network access
blocked and no user tools on the search path. Separate configuration
directories on this host simulated a handover, not a second computer.

**Decision: defer release of each interaction below.** These are
engineering results, not Martin's acceptance. The earlier tools remain
available. We did not run Studio, the native chooser or VideoToolbox
on Apple silicon.

| Issue | Local result |
| --- | --- |
| WW-1076 | [Workspace checks](guigui.md#workspace-selector-placement) retained the overlap, focus and running job. |
| WW-1077 | A wrong PIN failed. Unlock survived offline restart with the same settings. Another configuration required its own unlock. A version 4 choice survived without granting access. |
| WW-1078 | [Profile music](episode-mix.md#profile-music) matched all four approved masters. The producer sets the cue. |
| WW-1079 | Offline exchange retained artwork, fonts, clips, cues and both templates without the original paths. Earlier revisions remained available. Reserved names, conflicts, altered contents and path references failed validation. |
| WW-1080 | A manually selected wall time retained its numeric offset when reopened in another time zone. A fresh episode had no release date. |
| WW-1081 | Website Copy and the native Save as file matched byte for byte. A background export refreshed the measurements without moving the caret in the notes. |
| WW-1082 | Both video services used the supplied Unicode text. The five timestamps matched Copy timestamps. No chapter names produced no timestamp section. |
| WW-1083 | The MP4 checkbox stayed in place at both review sizes. Turning it off stopped the preview and hid the video controls. Four default choices produced five files. |
| WW-1084 | The browser showed ten files after restart, including the thumbnail under the video. It detected external removal. Confirmed deletion removed only the named file. |
| WW-1085 | Cancel and skipping every collision preserved project and output bytes. Skipping a lone thumbnail wrote the missing video. A failed encode retained the old MP3. |
| WW-1086 | Timed captures showed one measured bar, four gauges and the current frame. Returning from Show resumed progress. |
| WW-1087 | The packaged desktop ran VA-API, Vulkan and software H.264. The live label matched the running FFmpeg process. |
| WW-1088 | [Open and reopen](guigui.md#running-order-and-fold-checks) collapsed every eligible passage without losing manual expansion on workspace changes. |

**Publication.** We parsed the copied YAML from a handed-over project.
It retained `2027-10-31T01:30:00+01:00` under `America/New_York`,
the bare title, host, guest and sponsor lists, both service IDs, artwork,
feedback footer and an added line of prose. The final stereo MP3 measured
1,735,755 bytes and 59.280045 s. The website contained the integer byte
count and `00:00:59`. A new cut or channel change invalidated the figures.
Changing only the notes or video IDs did not. The copied description
retained the supplied line breaks, links, symbols and hashtags.
It omitted the warning about short chapters.

**Handover.** A user profile reproduced the same thumbnail, preview
frame, preview audio, cue and templates under fresh local settings.
The exported MP3 retained the custom artist, album, comment and cover.
Reimporting an installed earlier revision did not roll back the current
revision. A separate unbranded session retained its custom destination
and MP3 measurements through its first project save and restart.

**File protection.** A local receipt identifies the exact export.
A same-name file without a matching receipt is not an overwrite or
deletion candidate. Tests covered swapped files, newly arrived targets,
hard links, symlink ancestors, replaced directories, assigned clips and
locked files. Linux also checks a write lease for open readers where
the filesystem supports leases. On macOS and filesystems without
leases, only cooperating readers take advisory locks. Use a destination
without symbolic links.

We opened the same ten files first with `just run` and then in the
package. Cancel and Skip existing preserved every file's identity,
modification time and bytes. Replace changed all ten file identities.
An open reader prevented deletion of the thumbnail. We decoded the
replacement set again with embedded captions off.

**Motion.** We played the Visualiser reference in motion and sampled
the desktop throughout real jobs. The 12-sample speed trace grew from
about 53 × 17 visible pixels to 69 × 27 at the smaller size and 80 × 27
at the larger size. During a 399.28 s export, FFmpeg reported 2,528
frames and 8,126,625 bytes. The desktop showed 8.1 MB, 5.2 s elapsed,
16.2× speed, 24.7 s estimated total and 19.5 s remaining. The spectrum
fell flat during 83 s of silence and responded again when sound returned.
An MP3 write failure stopped at 64%, not 100%.

**Media readback.** We decoded every media file and checked the text
and JSON against the prepared edit. Stereo FLAC and WAV agreed across
2,614,250 frames per channel. The decoded stereo exports matched the
earlier audio controls. Resampling Opus back to 44.1 kHz added one
frame. Both channels remained distinct through the outro. The mono
export retained one channel. We checked the tags and extracted the
original cover from MP3 and M4A. Opus had no attached picture.

After the 65,268-frame cut and a 132,300-frame advert, the shared sting
started at frame 1,111,762 and speech at 1,166,888. The video link
rounded forwards to 00:26 to avoid the advert. In mpv, five chapter
names and both selectable MP4 captions and sidecar WebVTT matched the
overlaps, advert gaps, sting, correction and outro. The player showed
the known MP3 delay of 1,105 samples. We did not move the tags to
compensate for one player.
In the visible player, toggling subtitles removed the corrected line.
With mpv's default subtitle position, two lines covered part of the
lower-left logo. The text is selectable, not part of the image.

**Encoding.** With the packaged FFmpeg 9.0.2, the Radeon 8060S used
`h264_vaapi` by default. With VA-API unavailable it used
`h264_vulkan`. With both unavailable it used `libx264`. Each decoded
to 1,779 frames of full-range SMPTE 170M H.264 at 1280 × 720 and
30 fps, with 44.1 kHz AAC. Mean peak signal-to-noise ratio against
software was 48.48 dB for the prepared edit. A separate 35-minute
stereo encoder trial plus two samples produced 63,001 frames on both
VA-API and software, with 51.80 dB against software. The right channel
started exactly 22,050 samples before the end. We had no NVIDIA device
and this FFmpeg build did not provide `h264_qsv`.

### Original installed desktop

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

This section records the original interface proposal and profile
assessment. The later workspace checks above document subsequent changes.

At `e5fe701`, **Models** opens from the opening screen and project menu.
It controls future imports on this computer. Chapter names belong in
**Running order**. The following workspace review moved episode details
from Export to Show. The [later proposal](../DESIGN.md#proposed-workspace-navigation)
returns the form to Export alongside the files it describes.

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

**Original assessment, now implemented.** The [project metadata](../../internal/review/publication.go)
holds the show, episode number, title, date and outputs. The
[encoder](../../internal/encoder/encoder.go) titles the audio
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
in the original checks below. See the [desktop review results](#desktop-review-results)
for the revised implementation.

We captured the installed Linux desktop at 1150 × 760 and 940 × 560
on copies of the same prepared edit. We recorded progress at 210 ms
intervals, reopened the panel, repeated the export and restarted Studio.

- **Setup:** the [layout](https://github.com/linuxmatters/jive-studio/blob/e0d65cbc0d6f8faf6cfbbce5819a4d74a9b34049/experiments/guigui/export_panel.go)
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
  ten files remained but Results disappeared. The [preview](https://github.com/linuxmatters/jive-studio/blob/e0d65cbc0d6f8faf6cfbbce5819a4d74a9b34049/experiments/guigui/export_preview.go)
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
[display](https://github.com/linuxmatters/jive-studio/blob/e5fe701d91bd49a6089fd74cf7234402826931e1/experiments/guigui/export_live.go) replaced the form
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

**Revised exporter:** write chapter titles and times into the selected
media where supported, using one set of named segments from the
finished mix. See [Formats, chapters and captions](../../wiki/Formats-and-Chapters.md)
for current export choices.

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

**22 December 2026.** Studio adapts [Encoder's Go encoder](https://github.com/linuxmatters/jive-encoder/tree/31ef06c/internal/encoder)
and [Visualiser's Go encoder](https://github.com/linuxmatters/jive-visualiser/tree/69d8c1a/internal/encoder).
Both already use Statigo. The packages live under `internal/`, so Studio
cannot import them directly from its own module. The source map below
records the reuse requirements. See the [results](#bindings-only-delivery),
[audio](../../internal/encoder/NOTICE.md)
and [video](../../internal/video/README.md) credits.

The first Studio implementation adapted presets, tags, artwork and
drawing, but not the two encoding loops. It used [embedded Statigo and
SoXR](statigo-audio.md) for the master and separate FFmpeg 9.0.2 and
FFprobe programs for delivery. The packaging attempt at `21532fd` and
`fad1adf` carried this split into the release builds. It did not produce
a release. [Decision 004](../decisions/004-use-statigo-for-all-media.md)
rejects that split. Keep the earlier measurements as comparison evidence,
not as instructions to build or install those programs.

The standalone Statigo 8.1.3.0 commands failed Studio's Linux tests on
`png_pipe`, `ffmetadata` and `rawvideo` inputs. Those names describe how
the commands received data. Encoder writes a picture packet directly.
Visualiser consumes RGBA memory. Neither needs those command inputs.
Test the actual library operations before declaring a Statigo gap.

### Audio

Studio's `internal/encoder/` adapts these files from
`../jive-encoder/internal/encoder/`:

| Encoder source | Reuse in Studio | Studio must retain |
| --- | --- | --- |
| `encoder.go`, `filter.go` | `Initialize`, `Encode`, the filter graph, packet loop and decoder, filter and encoder drains | Read the private master, report progress and cancel safely. Encoder removes its output on failure. Give it only a private staged file. |
| `preset.go`, `output.go` | Codec selection, sample format, channel layout, options, stream creation and header | Use the producer's channel selection, not Encoder's mono default. Do not maintain a second table of command arguments. |
| `metadata.go`, `cover.go` | `buildMuxerTags`, `addCoverStream` before the header and `writeCoverPacket` afterwards | Use Studio's episode and profile data. Preserve cover dimensions and unbranded exports. Do not require a website checkout. |

Encoder's `stats.go` accepts a duration from the caller. It cannot verify
an MP3 found after handover. In Studio's `internal/render/mp3.go`, read
the MP3 stream and duration from the actual file. Retain the before and
after identity checks. Use the local input restrictions in
`internal/media/codec.go` as a model, without widening recording imports.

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

Studio follows `cmd/jive-visualiser/pass2.go` from setup to finalisation.
Its `internal/video/` package adapts these files from
`../jive-visualiser/internal/encoder/`:

| Visualiser source | Reuse in Studio | Studio must retain |
| --- | --- | --- |
| `encoder.go`, `video_encoder.go` | `WriteFrameRGBA`, pixel conversion, timestamp rescaling, interleaved packet writes and `Close` | Feed Studio's existing drawings. Match decoded colours and the actual programme duration. Set up chapters and any reviewed caption stream before the header, then write timed packets. |
| `audio_encoder.go` | Sample timestamps, frame filling and `FlushAudioEncoder` before `Close` | Index the master by absolute sample instead of queueing interleaved input. Copy channels into separate AAC planes. Do not copy `expandMonoToStereo`. Flush a partial final frame. |
| `hwaccel.go`, `video_encoder.go` | Candidate order, device setup, hardware frames, uploads and encoder options | Prove that each candidate encodes a frame. Retry failed initialisation, not file errors. Preserve software fallback and report the encoder that produced the output. |

Use Encoder's cancellation and cover checks and Visualiser's stereo queue,
partial frame, fallback and close checks as references. Replace command
fixtures with generated samples and frames. Compare against known timings,
channel signals and picture bytes, not just the same writer's return code.

### What Studio adds

- `internal/render/metadata.go` and `internal/media/{timeline,flac}.go`
  apply Studio's chapter clock, Xiph tags, late Nero chapters and reviewed
  captions. They reuse Encoder's ordered tags and packet writes.
- `internal/media/progress.go` reports sample positions, encoded packets
  and staged bytes to the existing job display instead of parsing stdout.
- `internal/desktop/export_player.go` and `internal/media/movie.go`
  adapt the drain order from Visualiser's `internal/audio/reader.go`
  and reverse its `SwsConverter` for RGBA display. The verified `fd:`
  inputs, seeking and streaming SoXR conversion are specific to Studio.
- The join study and Map Task extraction use the same reader's conversion
  approach in `internal/studypcm`. All 2,440 join rows and
  16 WAV clips matched the archived trials byte for byte. The reference
  pack, synthetic pair and retired demo used Go fixtures or the eSpeak NG library.
  The codec tests generate signals and read packets through Statigo.

## Before retiring either tool

Compare the same finished master, episode details and artwork on Linux
and macOS. Check filenames, decoded duration, channel separation, tags,
cover, thumbnail, long titles, animation and sound sync through the outro.
Check software video encoding on a machine without a supported GPU.

Studio now uses the [same library profile as Visualiser](#library-and-source-checks).
Both sibling application
repositories carry GPLv3 licences. The unchanged cover uses CC BY-NC 4.0.
The show backgrounds are approved for the preset, not for general reuse.
Poppins uses the SIL Open Font License 1.1. Before redistribution, check
the source and notice obligations for both media builds, including x264,
and the separate terms for the show assets, recogniser and weights.
Keep the standalone tools available until the comparison and a presenter
handover succeed.
