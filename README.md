# Jive Studio

Jive Studio lets you edit a multi-presenter podcast through its transcript.
Cut a passage across all microphones, mute one voice or place a sting
between sections. Prepare recordings locally, correct the transcript and
export publication files without changing the original recordings.

Studio is in development. We have tested the desktop on Linux x86-64.
The desktop changes following Martin's review of `b334f24` await his acceptance.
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

The launcher enters the Nix development shell if needed. The previous
`just studio` command still works. You can pass file paths to `just run`
or drop them into the window.

### Prepare a new episode

Use at least two presenter recordings, one per presenter. Studio accepts
mono or stereo FLAC and 16-, 24- or 32-bit PCM WAV, including 32-bit
floating-point WAV. For Linux Matters, use the prepared Jive Vocals files.

Open **Models** on the opening screen (or from the project menu). Choose
**Download and use** for one of the two models:

- Cohere Transcribe 2 2B (recommended, 2.31 GB).
- Cohere Transcribe 2 Nano (smaller and faster, 504 MB).

Models opens a dialogue over the current window. Installed and available
models have separate rows. Expand **Details** for each model's languages,
conversion source, licence and measured English wording, timing and speed.
Studio currently recognises English. Downloads
show progress and Studio checks the model before use. Choose **Cancel**
to stop a download, **Retry** after a failure or **Use** to select
an installed model. **Remove** deletes the model weights after confirmation,
not the recordings or edits. Selecting another model affects new imports,
not projects or previously prepared transcripts.

Drop the recordings into Studio. If a model is needed, Studio opens
Models and resumes the import after verification. Recognition runs locally on the
CPU with optional Radeon Vulkan acceleration. On x86-64, recognition
requires AVX2, FMA and F16C, not AVX-512. Reopening a saved project does
not need a model or network connection.

### Edit and arrange the conversation

1. Check the alignment in the transcript. **Sync needed** lists microphones
   without a cue. Right-click the same spoken cue on each microphone and
   choose **Set sync for** that presenter. If the count-in is missing,
   use another spoken cue that the microphones share. To refine a cue, drag its
   blue waveform handle. Right-click that handle to clear the cue. Until
   every microphone has a cue, the programme marker commands are disabled.
   A microphone without timed words cannot receive its first cue this way.
2. Use the marker arrows and the Play button beside each suggestion to
   review edits. Press <kbd>Page Up</kbd> or <kbd>Page Down</kbd> to move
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
   **<kbd>Delete</kbd> or <kbd>Ctrl</kbd>+<kbd>K</kbd> on a selection cuts
   audio across all microphones.**
   Check the other voices before confirming an overlap warning. To keep
   the timing, use Mute or <kbd>Ctrl</kbd>+<kbd>L</kbd> on a single microphone. Choose
   **Restore** to reverse one edit. During playback, a marker action
   replays the changed turn and continues through the episode. If you
   edit while paused, Studio stays paused. Choose **Review** to hear the
   edited turn once. For a removed turn or shortened pause, Review plays
   the speech on either side.
3. Press <kbd>Ctrl</kbd>+<kbd>S</kbd> to save a project beside the first recording. Before this,
   Studio stores edits in a local preparation cache. Studio names the project
   using the episode prefix or folder name and saves further changes
   automatically. Reopen the project, not the recordings.
4. Right-click a turn timecode to **Set Start**, **Set End**, mark a
   **New segment** or add an **Ad break**. Left-click to seek. Right-click
   the Segment 1 or End divider label to clear that boundary. Start opens
   Segment 1. You do not need any clips to mark the programme.
5. Click the triangle beside two or more complete turns outside the
   programme or cut across all microphones. Click again to expand them.
   Folding changes only the view. Use **Restore** to undo a cut.
6. Open **Running order** from the project menu. Select a row and drop a
   FLAC or WAV to assign or replace a clip. Choose **Default sting** for
   all later segments, or drop a previous `.jive` to reuse its intro,
   default sting, outro and voice entries. This does not copy adverts.
   Drag the voice entry on an intro or sting and choose **Preview**.
   At a shared point, the full advert plays before the sting.
   Name Segment 1 and each later segment in the **Chapter title** field.
   Studio automatically shortens excess quiet when you create a segment
   with a sting or assign its first sting. Replacing the sting keeps your
   gap choice. **Preview** plays both sides of the
   join, including the full advert and sting. Check any unlabelled sound
   flagged for review. For an existing segment, choose **Shorten gap** to
   opt in. Choose **Restore gap** to keep the original gap.
   - **Detach clip** keeps the marker. **Use default** restores the shared sting.
   - To move a marker, first click the destination in the editor. Select
     the marker in **Running order** and choose **Move to**. **Remove marker**
     removes its clip too, without cutting speech.

On macOS, use <kbd>Command</kbd> instead of <kbd>Ctrl</kbd> for these shortcuts.

### Hand over an edit offline

Save the `.jive` project and copy it with all the presenter recordings and
assigned clips. A project references its media by relative paths. It does
not contain the audio. Keep those paths intact. Open the project on the
other computer, not the recordings. The prepared transcript, corrections,
sync, edits, running order and saved publication choices travel with the project.
The other producer does not need the model weights or a network connection.

> [!IMPORTANT]
> Studio reads project versions 1 to 4. Ad breaks and segments without a
> sting need version 3. New imports, phrase corrections, chapter names,
> gap shortening and saved publication settings need version 4. Older editors
> cannot open the newer formats. Opening an old project does not shorten
> its existing gaps.

### Export publication files

Choose **Export episode** from the project menu or press
<kbd>Ctrl</kbd>+<kbd>E</kbd>. Opening the panel writes nothing. Studio suggests the Linux
Matters preset when the recording names agree on the episode number.
Enter `Linux Matters` in **Show** to select the preset explicitly. Edit
**Episode**, **Title** and **Date** (`YYYY-MM-DD`). Drop a folder onto
the panel or enter its absolute path in **Destination**. Name chapters
under Running order before export.

New projects default to Mono. Studio remembers explicit channel and
format choices in saved projects. Older projects with automatic channel
selection retain that behaviour until you choose a layout. FLAC, MP3, MP4 and Markdown are the four
default choices, producing five files because MP4 includes a PNG thumbnail.
Select the files to create and check the filenames.
Open **Cover & tags**, **Thumbnail** and **Play video** to inspect the
artwork, tags and an eight-second sample. Choose **Export N files** to save these choices and start
export. The live display shows the active file, codec, encoder and device,
measured time, speed and size, and estimated time remaining. During video export it shows the current
render and spectrum. Choose **Close** to return to editing while work
continues, then reopen Export episode to check progress or results.
Check Results for successful files, failures and warnings. Choose
**Done** to save episode details and return to the conversation.

Studio uses the same finished mix to produce:

- 24-bit FLAC and WAV, MP3, AAC in M4A and Ogg Opus.
- MP4 video and a PNG thumbnail.
- Corrected speaker-labelled Markdown.
- **WebVTT upload** for a separate caption file and **Feed chapters** for
  Podcasting 2.0 chapter JSON, when selected.

Name chapters in Running order. Studio embeds them in FLAC, MP3, AAC in
M4A, Ogg Opus and MP4. For the widest player support, name Segment 1
as well as the later segments. Choose **Copy timestamps** to copy named
chapters for a video description, with YouTube timing checks.
Chapters and captions use programme time, including music and adverts.
To include a caption track in the video, select **Embed reviewed captions
in MP4**. This choice resets each time you open Export episode.
Review split or untimed words that Studio omitted. Supplied adverts have
no captions. Older export selections for standalone PNG, plain text or
timestamp files no longer apply. Studio explains these changes when
opening the export panel. A saved standalone PNG choice does not select MP4.

If a filename exists, export reports
that file as a failure without overwriting it. Choose a new destination
or deselect the existing file. Studio writes local files. It does not
update your site or feed, or publish captions.

For lossless files alone, select FLAC and WAV in Export episode. Studio
defaults to the project folder, or the first recording's folder if there
is no project yet. The destination must support hard links for the first
save and for export.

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
