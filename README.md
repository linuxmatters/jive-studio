# <picture><source media="(prefers-color-scheme: dark)" srcset="pages/icon.svg"><img src="pages/icon-light.svg" width="48" height="48" align="absmiddle" alt=""></picture> Jive Studio

Jive Studio lets you edit a multi-presenter podcast through its transcript.
Cut a passage across all microphones, mute one voice or place a sting
between sections. Prepare recordings locally, correct the transcript and
export publication files without changing the original recordings.

Studio is in development. We have tested the desktop on Linux x86-64.
Martin endorsed the [workspace refinement after 0ded105](docs/research/guigui.md#workspace-review-after-0ded105).
The implementation still awaits his review.
See the [brief](docs/BRIEF.md) for the intended experience and the
[design](docs/DESIGN.md) for the implementation and trial results.

## Edit an episode

The Nix package provides Studio and its local media and transcription
runtime. There is not yet a standalone release. With Nix installed, build
and install from the repository root:

```sh
nix profile install .
```

Open Jive Studio from the Linux application launcher. The package also
targets Linux ARM64 and Apple silicon. We have not tested those builds.

For development, launch from the repository root with Nix and Just installed:

```sh
just run
```

The launcher enters the Nix development shell if needed. Choose **Open
project** in the opening dialogue and select a saved `.jive` file.
The shortcut is <kbd>Ctrl</kbd>+<kbd>O</kbd> on Linux or
<kbd>Command</kbd>+<kbd>O</kbd> on macOS. You can also drop
the file into the window or run `just run /path/to/episode.jive`.

Use a disposable copy of the project and a separate export folder to try
replacement and deletion. The previous `just studio` command still works.

### Prepare a new episode

Use at least two presenter recordings, one per presenter. Studio accepts
mono or stereo FLAC and 16-, 24- or 32-bit PCM WAV, including 32-bit
floating-point WAV. For Linux Matters, use the prepared Jive Vocals files.

Open **Transcription models…** in the opening dialogue (or in Show). Choose
**Download and use** for one of the two models:

- Cohere Transcribe 2 2B (recommended, 2.31 GB).
- Cohere Transcribe 2 Nano (smaller and faster, 504 MB).

Transcription models opens a dialogue over the current window. Installed
and available models have separate rows. Expand **Details** for each model's languages,
conversion source, licence and measured English wording, timing and speed.
Studio currently recognises English. Downloads
show progress and Studio checks the model before use. Choose **Cancel**
to stop a download, **Retry** after a failure or **Use** to select
an installed model. **Remove** deletes the model weights after confirmation,
not the recordings or edits. Selecting another model affects new imports,
not projects or previously prepared transcripts.

Drop the recordings into Studio. If a model is needed, Studio opens
Transcription models and resumes the import after verification. Recognition
runs locally on the CPU with optional Radeon Vulkan acceleration. On x86-64, recognition
requires AVX2, FMA and F16C, not AVX-512. Reopening a saved project does
not need a model or network connection.

### Edit and arrange the conversation

The toolbar has four workspaces: **Show**, **Edit**, **Order** and
**Export**. Switch freely between them. The transcript stays in Edit,
and **Save** stays immediately after Export in every workspace. The window
title and Show identify the project by filename.

1. Check the alignment in the transcript. **Sync needed** lists microphones
   without a cue. Right-click the same spoken cue on each microphone and
   choose **Set sync for** that presenter. If the count-in is missing,
   use another spoken cue that the microphones share. To refine a cue, drag its
   blue waveform handle. Right-click that handle to clear the cue. Until
   every microphone has a cue, the programme marker commands are disabled.
   A microphone without timed words cannot receive its first cue this way.
2. Use the marker arrows and the Play button beside each suggestion to
   review edits. Use the separate segment arrows to jump between programme
   segments, including Segment 1 and segments without clips. They skip adverts
   and pause playback at the destination. The segment counter shows your position
   and total. During playback, the spoken line stays near the middle of the
   transcript where space permits. Scroll manually to read elsewhere. Following
   resumes when the spoken line returns to the centre or you resume playback.
   Press <kbd>Page Up</kbd> or <kbd>Page Down</kbd> to move
   one visible transcript page with the caret and playhead together.
   Drag across the horizontal waveforms to select time on all tracks.
   Drag beyond either edge to extend the selection without moving its start.
   Type over one timed word to correct its text. To correct a phrase or
   repeated name, select words within one turn, right-click and choose
   **Correct text**. The only other command on selected words is sync for
   the clicked word's microphone. On an unselected word, only sync appears.
   If a name crosses two turns, correct each part separately.
   Enter the replacement, review the matching passages and choose **Replace**
   or **Replace all**. Undo a batch in one step. Corrections do not change audio.
   A muted purple background marks changed wording. Restoring the original
   wording removes the mark. Copied text and captions have no highlighting.
   **<kbd>Delete</kbd> or <kbd>Ctrl</kbd>+<kbd>K</kbd> on a selection cuts
   audio across all microphones.**
   Check the other voices before confirming an overlap warning. To keep
   the timing, use Mute or <kbd>Ctrl</kbd>+<kbd>L</kbd> on a single microphone. Choose
   **Restore** to reverse one edit. During playback, a marker action
   replays the changed turn and continues through the episode. If you
   edit while paused, Studio stays paused. Choose **Review** to hear the
   edited turn once. For a removed turn or shortened pause, Review plays
   the speech on either side.
3. Choose **Save** or press <kbd>Ctrl</kbd>+<kbd>S</kbd> to save a project
   beside the first recording. Before this, Studio stores edits in a local
   preparation cache. Studio names the project
   using the episode prefix or folder name and saves further changes
   automatically. Reopen the project, not the recordings.
4. Right-click a turn timecode to **Set Start**, **Set End**, mark a
   **New segment** or add an **Ad break**. Left-click to seek. Right-click
   the Segment 1 or End divider label to clear that boundary. Start opens
   Segment 1. You do not need any clips to mark the programme.
5. On opening a project, Studio collapses eligible preambles, cuts across
   all microphones and excluded endings. Click a triangle to expand or
   collapse a passage. Switching workspaces preserves these choices, but
   reopening the project collapses the passages again. Jumping to Sync
   reveals a hidden count-in. Folding changes only the view. Use
   **Restore** to undo a cut.
6. Open **Order**. The **In mix** column shows programme time, not recording
   time. Select a row and use the clip lane menu to select a profile clip,
   choose or replace a FLAC or WAV, or detach it. You can also drop audio
   files or reuse music from a previous project, without copying adverts.
   Existing shared bumpers retain their inheritance. Studio never
   alternates bumpers.
   The clip and adjacent speech waveforms share a time scale. Drag the
   **Voice entry point** to overlap speech with an intro or bumper.
   Choose **Start voice at clip end** to remove overlap, or
   **Confirm clip end** to confirm an automatic entry without changing
   timing. An outro shows the closing words instead of an entry point.
   Name Segment 1 and each later segment in the **Chapter title** field.
   When you create a segment with a sting or assign its first sting, Studio
   removes quiet between the outgoing speech and the join without cutting the
   transcript. At a shared point, the full advert plays before the sting.
   Studio retains unidentified sounds and protects previous music tails.
   **Play transition** plays both sides of the join, including the full advert and sting.
   Check any retained sound flagged for review. For an existing segment,
   open the gap menu and choose **After previous segment** to opt in.
   Choose **Restore: Original gap** or **Restore: Shortened gap** to return
   to the previous timing. Replacing the sting keeps your gap choice.
   - **Detach clip** keeps the marker. **Use default** restores the shared
     bumper where available. **Edit shared bumper** changes the inherited clip.
   - **Show in Edit** locates the marker in the transcript. To move it,
     click a destination in Edit, return to Order and choose **Move to**
     in **Marker**. **Remove marker** removes its clip too, without cutting speech.

On macOS, use <kbd>Command</kbd> instead of <kbd>Ctrl</kbd> for these shortcuts.

### Enter episode details

Open **Export**, then **Episode** (or **Episode details** in Show) to enter
the episode number, title, recording date and summary.
Use plain text for the summary. Studio shows its length against the
240-character recommendation.
On first import, Studio prefers recording metadata to file modification dates.
If source dates conflict, choose **Check dates…** to review them. If the date
is unknown, choose **Choose date…**. Use the calendar to correct the date.
When you open an unset publication picker, it proposes today at 15:30 in your
computer's geographic time zone. Choose a date, local time and zone separately
from the recording date. The offset reflects daylight saving on the chosen date.
For a repeated hour, choose the correct offset. For a skipped hour, choose another
time. **Apply** confirms the choice. **Cancel** leaves the previous value unchanged.
Studio preserves legacy fixed offsets and saved publication choices on another computer.
Choose **Save** to keep the episode details and publication drafts.

### Set up the show

In **Show**, check the project, active profile, recordings and local model settings.
For Linux Matters, choose **Podcast profiles…**, enter the temporary test PIN
`000000` and choose **Unlock**, then select Linux Matters and choose
**Use profile** in Show.
Unlocking is required once per local user on each computer. It prevents
accidental activation, not access to the built-in assets. The profile
provides fixed artwork, music, tags and publication templates. Matching
recording names suggest the profile, but do not select or unlock it.
Choose **No profile** for an unbranded episode. Changing the profile does
not change assigned clips.

To create your own show profile, open Podcast profiles and choose
**New profile…**. The Details tab needs a show name. Add naming and tag
defaults, then optional Artwork, Clips, Show Notes and Video Description
settings. Choose PNG artwork, TrueType fonts and FLAC or WAV clips. Set
colours with a hexadecimal value or picker. In Clips, choose Intro,
Outro or **Add bumper**. Name bumpers and drag the voice entry point or
enter its precise frame number. Listen with **Play clip**. Set episode
overrides later in Order. Use the template fields listed in the editor.
Choose **Save profile**, then **Use profile**
to apply it to this episode. Edit the latest revision using **Edit…**.
Existing projects retain the revision they use until you choose another.
**Delete profile…** removes a personal or imported profile from the list
after confirmation, while retaining revisions and assets for saved projects.

### Hand over an edit offline

Save the `.jive` project and copy it with all the presenter recordings and
assigned clips. A project references its media by relative paths. It does
not contain the audio. Keep those paths intact. Open the project on the
other computer, not the recordings. The prepared transcript, corrections,
sync, edits, running order and saved publication choices travel with the project.
The other producer does not need the model weights or a network connection.
The profile reference and episode details travel with the project, but the
unlock does not. Unlock Linux Matters locally on the other computer before
using its assets. Studio requires the saved profile revision, rather than
silently substituting another mix.
For a user profile, select the revision in Podcast profiles and choose
**Export…** to save a `.jive-profile` bundle. Copy it with the project,
then use **Import…** on the other computer. Export each earlier revision
used by the episode's clips too. The bundle contains the profile's own
settings and assets, not episodes, recordings or model settings.

> [!IMPORTANT]
> Studio reads project versions 1 to 6. Ad breaks and segments without a
> sting need version 3. New imports, phrase corrections, chapter names
> and gap shortening need version 4. Saved publication settings and
> profile clips need version 5. Automatic voice entries, joined ends,
> geographic publication zones and unresolved recording dates need version 6.
> Older editors cannot open the newer formats. Opening an old project does not
> change its existing joins or gaps. A version 4 project with Linux Matters saved as its
> show name keeps that profile choice, but still needs a local unlock.

### Export publication files

Choose **Export** or press <kbd>Ctrl</kbd>+<kbd>E</kbd>. Opening the workspace
writes nothing. Check the details in Episode and name chapters in Order before
export. Drop a folder onto Export, enter its absolute path in **Destination**,
or select **Choose…** to pick a folder.
If export is unavailable, check the **Required** reasons above Destination.
Follow their links to repair each problem, then return to Export. **Warning**
lists transitions where speech starts automatically at clip end. These warnings
do not block preview or export. Follow the **Order** link to change or confirm
each voice entry.

New projects default to Mono. Studio remembers explicit channel and
format choices in saved projects. Older projects with automatic channel
selection retain that behaviour until you choose a layout. FLAC, MP3,
MP4 and Transcript (Markdown) are the four default choices. MP4 includes
a PNG thumbnail, so these choices produce five files. Transcript contains
the corrected conversation, not the Show Notes draft.
Check the formats, filenames and status. Open **Cover & tags** to inspect
artwork, tags, chapter positions and which metadata each selected format
embeds. Choose **Thumbnail** for the PNG. **Preview** plays the current
exported MP4 when Studio can verify it. Otherwise, Preview identifies
an earlier or unverified file and offers up to eight seconds of the
current edit. Untick MP4 to hide Thumbnail and embedded captions.
Preview then plays the full current audio mix. In both full previews,
drag the playhead to seek, or use **Next chapter**, Pause and Restart.

Choose **Export N formats** to save the choices and start export. When a
requested path already exists, including the thumbnail, Studio lists the
collisions before mixing. Choose **Replace**, **Skip existing** or **Cancel**.
Protected files are always skipped. A replacement uses a staged file and
preserves the previous output if encoding fails.

The live display uses one progress bar and the same gauges for audio and
video. It shows the actual codec, encoder and device, elapsed time, speed,
size and estimated time remaining. Video adds the current rendered frame
and spectrum. Studio tries hardware H.264 encoding automatically and uses
software encoding if no hardware path works. Move to Show, Edit or Order
while the job runs, then return to Export to check progress and file results.
You can also edit Episode or Show Notes, or copy the Video Description.
Select **Progress** to return to the running job. Changes to the next
draft do not change the job already in progress.

**Exported files** lists verified outputs, including sizes and modification
dates and times, even after reopening Studio. Choose **Delete…** beside
a file to request deletion. Studio requires confirmation before removing an
eligible output. It protects sources, assigned clips and projects, and
does not follow links or accept a matching filename alone as proof of ownership.
Exports made before Studio recorded file ownership, or changed outside
Studio, appear as protected collisions and cannot be replaced or deleted here.

Studio uses the same finished mix to produce:

- 24-bit FLAC and WAV, MP3, AAC in M4A and Ogg Opus.
- MP4 video and a PNG thumbnail.
- Corrected speaker-labelled Markdown.
- **WebVTT** for a separate caption file and **Feed chapters** for
  Podcasting 2.0 chapter JSON, when selected.

Name chapters in Order. Studio embeds them in FLAC, MP3, AAC in
M4A, Ogg Opus and MP4. For the widest player support, name Segment 1
as well as the later segments. Choose **Copy timestamps** to copy named
chapters for a video description, with YouTube timing checks.
Chapters and captions use programme time, including music and adverts.
To include a caption track in the video, select **Embed reviewed captions**
beneath MP4. This choice resets each time you open Export.
Review split or untimed words that Studio omitted. Supplied adverts have
no captions. Older export selections for standalone PNG, plain text or
timestamp files no longer apply. Studio explains these changes when
opening the export panel. A saved standalone PNG choice does not select MP4.

For lossless files alone, select FLAC and WAV in Export. Studio remembers
the local export folder. For a first export it defaults to the project
folder, or the first recording's folder if there is no project yet.
The destination must support hard links for the first save and export.

### Finish the publication drafts

In **Export**, choose **Show Notes**. With a profile that supplies a
website template, edit the whole Markdown draft, including its front matter.
For Linux Matters, edit host, guest and sponsor IDs in this draft, rather than
in Episode or the profile. Studio supplies the template defaults.
Studio shows the MP3 filename, duration, exact byte count and source of
the measurements above the draft. A verified current export supplies the
values automatically. Review the status if only project measurements are
available, or the MP3 is missing or stale. Choose **Locate MP3…** to
measure a local MP3 without granting permission to replace or delete it,
or **Export MP3…** to prepare a fresh export. Generated fields update
without replacing edited prose.
Above the draft, choose **Copy** for the complete document or **Save as…**
to save a new Markdown file, with the episode number as its suggested filename.

In **Video Description**, review the title and description for YouTube and PeerTube.
Named chapters use the finished programme times. Review any chapter warnings,
then choose **Copy title** and **Copy description** beside their respective
headings to copy each complete field. You can also select text within either
read-only field. Use
**Copy timestamps** in Cover & tags to copy just the chapter lines.
Adding video IDs to Show Notes later does not require another media export.
Choose **Save** to keep any publication changes with the project.
Studio creates files and drafts locally. It does not publish the episode
or update the website or feed.

## Development

Run `nix develop`, then `just --list` to see the available commands.
The shell includes Go with CGO, FFmpeg and the Tailor development tools.
On Linux, run `vulkaninfo --summary` to check which devices Vulkan can see.

Run these commands from the repository root:

```sh
just build
./bin/jive-studio --version
just test
just lint
```

For a synthetic conversation, run `just prototype`. The [prototype notes](docs/research/guigui.md)
explain how to compare it with the first committed version. The current
demo and desktop share code in `experiments/guigui`. Keep recordings,
models and rendered audio out of Git.

## Versions and releases

`go run ./cmd/jive-studio --version` reports `dev`. Just, GoReleaser and Nix
set `main.version` at build time. For example, a build from a clean Git tag
`v1.2.3` reports `Version: 1.2.3` with Just or GoReleaser.

`just release 1.2.3` creates a local tag only. Pushing a version tag triggers
GoReleaser to publish binaries, Linux packages and checksums to GitHub Releases.
For a stable release, the workflow also moves `latest` to a commit containing
the version in `nix/version`. This lets Nix build the same version without
changing the default branch.

Haberdasher reads the latest release of registered projects. Jive Studio is
not registered. Do not tag a desktop release yet. The release workflow
still assumes pure Go. The desktop needs CGO, the pinned Statigo archive,
SoXR and the Ebitengine libraries supplied by Nix.
