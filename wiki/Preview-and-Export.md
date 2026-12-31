# Preview and export

Use Export to inspect the finished programme, listen to the mix and create publication files. Opening the workspace writes nothing. Choose **Export** or press <kbd>Ctrl</kbd>+<kbd>E</kbd> (<kbd>Command</kbd>+<kbd>E</kbd> on macOS).

## Enter episode details

Open **Episode** in Export, or **Episode details** in Show. Enter the episode number, title without the number, recording date and summary. A profile with a filename prefix requires an episode number. Otherwise you can leave the number unset. If you enter a number, it must be a positive integer. Use plain text for the summary. Studio shows its length against the 240-character recommendation and flags single quotes, HTML and Markdown without blocking export.

On first import, Studio prefers embedded recording dates to file modification dates. When the dates conflict, choose **Check dates…** to compare them. When the date is unknown, choose **Choose date…**. Use the calendar to confirm or correct the recording date. An unset recording date does not block export.

Publication is a separate date, time and time zone. When you open an unset publication picker, Studio proposes today at 15:30 in your computer's geographic time zone. Set the intended publication date, local time and zone. Studio calculates the UTC offset for the chosen date, including daylight saving. For a repeated hour, choose the correct offset. For a skipped hour, choose another time. Choose **Apply** to confirm or **Cancel** to leave the previous value unchanged. Opening the picker does not schedule publication.

Studio keeps saved dates, zones and UTC offsets when you move a project to another computer. Choose **Save** to keep the episode details and publication drafts.

## Choose the files and destination

New projects default to Mono. Choose **Stereo** if the episode needs two channels. Studio remembers explicit channel and format choices in the project. A project with no saved choice uses stereo when any music clip is stereo, and mono otherwise.

FLAC, MP3, MP4 video and Transcript are ticked by default. MP4 video also creates a PNG thumbnail, so these selections write five files. For lossless audio alone, select FLAC and WAV. See [Formats, chapters and captions](https://github.com/linuxmatters/jive-studio/wiki/Formats-and-Chapters) for codecs, bit rates and metadata.

Drop a folder onto Export, enter its absolute path in **Destination** or select **Choose…** to pick one. Studio remembers the local export folder. On the first export, it defaults to the project folder, or the first recording's folder if no project exists yet.

Desktop exports require a destination that supports atomic file rename and exchange operations for safe publication and replacement. The first project save and new profile bundles and Show Notes files instead require hard links. See [Save and hand over a project](https://github.com/linuxmatters/jive-studio/wiki/Project-Handover) for project storage requirements.

For WAV, MP3, M4A, Opus and MP4 video, Studio first writes the finished mix as a 24-bit WAV file in the temporary folder of your system. Keep enough free space there for the whole programme.

## Repair problems before export

If the export button is unavailable, check the **Required** reasons above Destination. Follow each repair link and return to Export to check the remaining reasons.

| Problem | What to do |
| --- | --- |
| Invalid episode number or recording date | Correct the fields in Episode. |
| Missing recording, before the first save | Restore the original recording to the reported path and choose **Check again**. |
| Missing sync cue or no retained programme audio | Return to [Edit](https://github.com/linuxmatters/jive-studio/wiki/Edit-the-Conversation) and set the cues or restore audio. |
| Invalid join or marker | Return to [Order](https://github.com/linuxmatters/jive-studio/wiki/Order-the-Programme) to repair the transition. |
| Feed chapters selected without valid named chapters | Name a chapter, move the marker or restore its incoming passage in Order. |
| Invalid destination or no selected format | Correct the folder path and select at least one format. |

**Warning** lists transitions where speech starts automatically at clip end. These warnings do not block preview or export. Follow the Order link to listen to and confirm or change each voice entry.

## Inspect and preview the programme

Check the filenames and status of the selected formats. Open **Cover & tags** to inspect the artwork, resolved episode tags, chapter names and programme positions. The format list shows which metadata each selected media format embeds. With MP4 video selected, the page also shows the PNG thumbnail that accompanies it.

Choose **Preview**, check the source label and press **Play** or <kbd>Space</kbd>.

| Source label | Playback |
| --- | --- |
| Current MP4 · filename | Studio verifies and plays the existing, full exported video. |
| The N joins of this edit | No MP4 file exists in the destination. Studio plays every join of the edit. |
| Earlier MP4 or Unverified MP4, then the joins label | Studio plays the joins of the current edit, not the old file. |
| Current mix · Mono or Stereo | When MP4 video is unticked, Studio plays the full current audio mix, even without a rendered file. The thumbnail and embedded caption controls are hidden. |

An existing MP4 is current only when it matches the edit. When **Embed reviewed captions** is ticked, it must also contain captions.

The joins are the intro, the start of each later segment and the outro. A card under the picture shows the name, chapter title and waveforms of each join, with the clip in pink and the voice in blue. Select a card to play from there, or use the previous, play and next buttons. When there are more joins than fit, use **‹** and **›** beside the cards or scroll. Each join plays its whole clip, with 4 to 8 seconds of the programme on each side. Longer clips get more. A join without a clip plays for about 8 seconds. A call to action at the same marker plays with the segment that follows it. Without an intro or outro clip, the cards are **Start** and **End**.

In a full preview, drag the playhead to seek, or use **Next chapter**, Pause and Restart. The preview follows the finished programme's timing, including music and calls to action. The movie follows the audio clock. You can seek between keyframes and play through the final partial picture.

## Start an export

Choose **Export N formats** to save the choices and start the job. The button counts formats, not files. MP4 video adds the thumbnail, so the default selection shows **Export 4 formats** and writes five files. Studio checks for existing paths, including the thumbnail, before mixing. If paths collide, choose **Replace**, **Skip existing** or **Cancel**. Studio always skips protected files, even when you choose Replace.

Studio prepares the mix once, then writes all the selected files at the same time. Each unfinished file in the list has its own progress bar.

The large progress display follows the video, or the slowest audio format when there is no MP4. It shows the actual codec, encoder and device, elapsed time, speed, size and estimated time remaining. Audio progress counts processed samples. Video progress counts encoded pictures and shows the current image and spectrum. Studio tries hardware H.264 encoding on Linux and on Apple silicon Macs, and falls back to software if no hardware path works. Other systems use software. A file error stops that output instead of switching encoders.

While the job runs, you can move to Show, Edit or Order and return to Export. You can also edit Episode or Show Notes, or copy the Video Description. Choose **Progress** to return to the running job. Changes to the next draft do not affect the export already in progress.

Check the result of each file when the job finishes. A failed encode does not invalidate other completed files. Studio stages replacement files and preserves the previous output if encoding fails.

## Inspect, replace or delete previous exports

**Exported files** lists verified outputs with their sizes and modification dates and times, even after reopening Studio. Choose **Delete…** beside a file and confirm to remove an eligible output.

Studio protects source recordings and projects. It does not follow file links or accept a matching filename as proof of ownership. Files exported before Studio recorded ownership, files changed outside Studio and copies without a matching local ownership record are protected collisions. Studio cannot replace or delete them. Choose a separate destination to export without disturbing these files.

When the media are ready, [prepare the publication text](https://github.com/linuxmatters/jive-studio/wiki/Publication-Text).
