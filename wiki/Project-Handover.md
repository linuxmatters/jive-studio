# Save and hand over a project

Another producer can continue an edit offline without repeating transcription. Send the saved `.jive` project, the original recordings, assigned audio clips and any profile revisions it uses.

## Save the project

Choose **Save** or press <kbd>Ctrl</kbd>+<kbd>S</kbd> (<kbd>Command</kbd>+<kbd>S</kbd> on macOS) to create a `.jive` file beside the first recording. Studio names the project using the recording prefix or folder name. If that filename already exists, Studio chooses a new name.

Before the first save, Studio stores preparation and edits in a local cache. The first project save requires a folder that supports hard links. Check this before preparing recordings: moving the recordings before the first save does not move the cached edits with them.

Studio saves further edits automatically. Use Save before handing over the project to keep any pending corrections and publication drafts. Reopen the `.jive` file rather than the recordings.

## Gather files for handover

1. Save the project.
2. Copy the project and byte-identical recordings. Include every assigned audio file, including any shared bumper, intro, outro or advert stored outside the project folder.
3. For each personal podcast profile revision used by the episode's branding or clips, open **Podcast profiles…** in Show. Select the revision and choose **Export…** to save its `.jive-profile` bundle. Copy those bundles with the project.

A project refers to local media by paths relative to the `.jive` file. It contains no audio. Preserve the same relative folder layout when copying the files. Do not re-encode the recordings or clips, even if the sound is identical. Studio checks their contents against the saved project.

You do not need to copy the preparation cache or model weights. The saved transcript, corrections, sync points, edits, running order, episode details and saved publication choices travel with the project. Local permission to replace or delete Studio exports does not travel with it.

For the built-in Linux Matters profile, unlock the profile locally on the receiving computer. The saved profile reference travels, but the unlock does not.

## Continue the edit offline

1. Copy the files to a local folder, preserving their relative paths.
2. In the opening dialogue, choose **Podcast profiles…** and **Import…** for each required personal `.jive-profile` bundle, or unlock the built-in profile if needed. You can also do this later from Show.
3. Open the `.jive` file using [Open project…](Getting-Started.md#open-an-existing-project).
4. Check the profile in Show, the transcript and sync in Edit, and the transitions in Order. Use [Preview and export](Preview-and-Export.md) to check the finished mix.

If Studio cannot open the project because a recording is missing or has changed, restore the exact source file to its original relative location. Do not import the replacement recordings as a new episode if you want to retain the edits.

If Export reports a missing clip, restore the original file or restore the required profile revision in Podcast profiles. If you deliberately want to change the music, choose a replacement in Order and review the transition. Studio requires the saved revision rather than silently substituting another mix.

## Project format compatibility

Studio reads project versions 1 to 7 and always saves version 7.

| Version | Additional information supported |
| --- | --- |
| 1 | Sync, programme bounds and cuts. |
| 2 | Music assignments. |
| 3 | Ad breaks and segments without a sting. |
| 4 | Recognition provenance, phrase corrections, chapter names and gap shortening. |
| 5 | Saved publication settings and profile clips. |
| 6 | Automatic voice entries, joined ends, geographic publication zones and unresolved recording dates. |
| 7 | Edit positions counted at 44,100 Hz. |

Older editors cannot open newer project formats. Update Studio on each computer before sharing a project, since saving an older project converts it to version 7. Opening an old project does not change its existing joins or gaps. A version 4 project with Linux Matters saved as its show name retains that profile choice, but still needs a local unlock.

When the project opens correctly on the new computer, [review the conversation](Edit-the-Conversation.md) before continuing the edit.
