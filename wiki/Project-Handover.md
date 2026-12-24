# Save and hand over a project

A saved `.jive` file holds the whole episode. Send that one file, and another producer can continue the edit offline.

## Save the project

Choose **Save** or press <kbd>Ctrl</kbd>+<kbd>S</kbd> (<kbd>Command</kbd>+<kbd>S</kbd> on macOS) to create a `.jive` file beside the first recording. Studio names the project using the recording prefix or folder name. If that filename already exists, Studio chooses a new name. Studio has no Save as. To rename the project, close Studio and rename the file.

The first save copies the recordings, assigned clips and podcast profile into the project. FLAC files are copied unchanged. Studio converts WAV files to FLAC when it prepares them, before the first save. This loses nothing from 16-bit and 24-bit files, and Studio stores 32-bit files as 24-bit FLAC. When the editor opens after an import, Studio tells you if a 32-bit float file has peaks above full scale, because they are clipped.

Before the first save, Studio stores preparation and edits in a local cache. The first project save requires a folder that supports hard links. Do not move the recordings before the first save, because the cached edits do not move with them. After the first save, the cache keeps only the transcripts, and the project file holds the only copy of your edits. Include it in your backups.

Studio saves further edits automatically. Use Save before handing over the project to keep any pending corrections and publication drafts. Reopen the `.jive` file rather than the recordings.

Studio never changes the original recordings. Keep them if you may want to process them again.

## Hand over the project

1. Save the project and close Studio.
2. Copy the `.jive` file to the other computer. A 36-minute episode with three presenters is about 100 MB.
3. On the other computer, open it with [Open project](https://github.com/linuxmatters/jive-studio/wiki/Getting-Started#open-an-existing-project).
4. Check the profile in Show, the transcript and sync in Edit, and the transitions in Order. Use [Preview and export](https://github.com/linuxmatters/jive-studio/wiki/Preview-and-Export) to check the finished mix.

The transcript, corrections, sync points, edits, running order, episode details and publication choices travel with the project. Permission to replace or delete previous exports does not.

## Work on a local copy

Edit a copy on your own computer, not one in a synced folder or on a network drive. Those can damage a file that is still in use.

One producer edits at a time. Studio cannot merge two edited copies, and it refuses to open a project that is already open in another Studio on the same computer.

If you rename or replace a project while it is open, Studio stops saving to it. Restore its name, or open the project again.

## Compatibility

A project from a newer version asks you to update Studio.

When the project opens correctly on the new computer, [review the conversation](https://github.com/linuxmatters/jive-studio/wiki/Edit-the-Conversation) before continuing the edit.
