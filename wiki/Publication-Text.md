# Prepare publication text

Use Show Notes for the episode's publication draft and Video Description for text to accompany the video. Neither replaces the corrected transcript in [Formats, chapters and captions](https://github.com/linuxmatters/jive-studio/wiki/Formats-and-Chapters). Studio creates files and drafts locally. It does not publish the episode or update the website or feed.

## Write Show Notes

In Export, choose **Show Notes**. Studio uses the active profile's website template if supplied, or a plain draft otherwise. Edit the entire Markdown document, including any front matter. If the template uses `<hosts>`, Studio fills it from **Hosts** in the profile. Add guest and sponsor IDs in the draft. Configure the template in [Podcast profiles](https://github.com/linuxmatters/jive-studio/wiki/Show-and-Podcast-Profiles).

Enter the episode number, recording date, publication date, title and summary once in [Episode](https://github.com/linuxmatters/jive-studio/wiki/Preview-and-Export#enter-episode-details). Studio refreshes generated fields as episode details and MP3 measurements change, preserving edited prose and manual fields.

### Check the MP3 measurements

Above the draft, Studio shows the MP3 filename, duration as hours, minutes and whole seconds (HH:MM:SS), exact byte count and the source of the measurements. Studio measures the finished MP3 after closing it. It does not estimate the values from the mix or another selected format.

| Status | What to do |
| --- | --- |
| Verified Studio export | Use the current file's measurements. Studio updates them automatically. |
| Saved with project | The saved measurements still match the edit, but there is no verified local file. Use **Locate MP3…** if you have a copy to check. |
| Selected MP3 · not verified by Studio | You chose a local file for measurement. Check that it is the intended final mix. |
| MP3 out of date, missing or changed | Check the destination and file. Locate the intended current MP3 or export a fresh one. |
| File not verified or MP3 not measured | Locate the intended file or export an MP3. A matching filename is not proof of an export. |

**Locate MP3…** measures a local MP3 without giving Studio permission to replace or delete it. Studio rejects a known export from an earlier edit. **Export MP3…** selects MP3 and returns you to the export settings to prepare a fresh export. Skipping an existing file does not supply a new measurement.

Changes to the mix, channel layout, relevant tags or chapter titles can invalidate the saved measurements. Editing Show Notes or adding video IDs does not require another media export.

### Copy or save the draft

Choose **Copy** above the editor to copy the entire Markdown document, including front matter. Choose **Save as…** to write a new Markdown file. Studio suggests the episode number as the filename, or `episode.md` if the number is invalid. The destination must support hard links. Studio will not overwrite an existing file, so choose a new filename when saving another copy.

Choose **Save** to keep the draft and episode details with the project. A separate Markdown file is a snapshot, not a linked copy of the draft.

## Prepare the video title and description

In Export, choose **Video Description**. Review the generated title and description for YouTube or PeerTube. The line above the title gives the publication time in your chosen zone and in UTC, for scheduling the video on either site. The active profile supplies any custom video templates. The summary and named chapter timestamps use the current episode details and finished programme times.

Review any chapter warnings and correct the titles or positions in [Order](https://github.com/linuxmatters/jive-studio/wiki/Order-the-Programme). Choose **Copy title** and **Copy description** beside their respective headings to copy each complete field. You can also select text within either read-only field. To copy just the chapter lines, use **Copy timestamps** in Cover & tags.

After uploading the video yourself, add any video IDs to Show Notes and choose **Save** to keep the publication changes. See [Save and hand over a project](https://github.com/linuxmatters/jive-studio/wiki/Project-Handover) if another producer will finish the episode.
