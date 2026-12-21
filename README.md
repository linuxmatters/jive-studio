# Jive Studio

Jive Studio lets you edit a multi-presenter podcast through its transcript.
Cut a passage across all microphones, mute one voice or place a sting
between sections. Preview and export a mono or stereo mix without changing
the original recordings.

Studio is in development. We have tested the desktop on Linux x86-64.
See the [brief](docs/BRIEF.md) for the intended experience and the
[design](docs/DESIGN.md) for the implementation and trial results.

## Edit an episode

From the repository root, launch Studio with Nix and Just installed:

```sh
just run
```

The launcher enters the Nix development shell if needed. Drop a saved
`.jive` project into the window or pass its path. Reopening a project does
not require a speech recogniser. The previous `just studio` command still works.

```sh
just run recordings/recordings.jive
```

To prepare an episode, use at least two presenter recordings, one per
presenter. Studio accepts mono or stereo FLAC and 16-, 24- or 32-bit PCM WAV,
including 32-bit floating-point WAV. Neither opening nor preparing calls
the `ffmpeg` or `ffprobe` executables.

**Before importing new recordings**, set up local transcription once.
The current preparation helper requires Linux x86-64 with AVX-512.
Run `nix develop` before the installation steps below.

<details>
<summary>Install CrispASR 0.8.61 and the Cohere Transcribe 2 2B Q8_0 model</summary>

Keep the runtime and weights in the repository's
ignored directories. There is no standalone installer yet. The following
manual setup uses the pinned runtime and model without the private trial
recordings. It checks both downloads against the checksums in the source.
The model download is 2.3 GB.

```sh
(
    set -e
    go mod download
    mkdir -p bin/asr/avx512 models
    archive=libcrispasr-linux-x86_64-avx512.tar.gz
    if [ ! -f "bin/asr/$archive" ]; then
        curl -fL -o "bin/asr/$archive" \
            "https://github.com/CrispStrobe/CrispASR/releases/download/v0.8.61/$archive"
    fi
    printf '%s  %s\n' 761567ec4d27387c50e898075ed5f70fa1be9be20cb18d8493f690ba4b144bd6 "bin/asr/$archive" | sha256sum -c -
    tar -xf "bin/asr/$archive" -C bin/asr/avx512

    model=cohere-transcribe-2-q8_0.gguf
    if [ ! -f "models/$model" ]; then
        curl -fL -o "models/$model" \
            "https://huggingface.co/cstr/cohere-transcribe-2.0-GGUF/resolve/22225efed010d41d55c7b6e188111088fab07be4/$model"
    fi
    printf '%s  %s\n' 4f9e7fa9b5af1f4f993d6984f2218ffa38502a8578dc821f99aecefbea561820 "models/$model" | sha256sum -c -
)
```

If verification fails, do not proceed. Remove the invalid download before
retrying. The setup has not been validated end to end from an empty cache.
Preparation checks the model again and runs offline. Optional Radeon
acceleration uses the [tested RADV path](docs/research/prepared-compute.md#reproduce-the-comparison).
On that configuration, also install the Vulkan archive. Nix supplies the
Vulkan loader and driver probe. Keep the CPU runtime installed too.

```sh
(
    set -e
    archive=libcrispasr-linux-x86_64-vulkan.tar.gz
    mkdir -p bin/asr/vulkan
    if [ ! -f "bin/asr/$archive" ]; then
        curl -fL -o "bin/asr/$archive" \
            "https://github.com/CrispStrobe/CrispASR/releases/download/v0.8.61/$archive"
    fi
    printf '%s  %s\n' e13370a57a012255582af233146cba43f86b26a0da11698d780150aaf8a6fab1 "bin/asr/$archive" | sha256sum -c -
    tar -xf "bin/asr/$archive" -C bin/asr/vulkan
)
```

</details>

Run `just run` and drop the presenter recordings into the window,
or pass their paths:

```sh
just run recordings/fern.wav recordings/moss.flac
```

After a fresh transcription, the terminal reports the device and timings.
`GPU compute confirmed` means that the recogniser recorded GPU work.
If the Vulkan runtime or tested Radeon driver is unavailable, Studio uses
the CPU. Cached recordings and saved projects skip transcription.

1. Open the project menu from the episode title and choose **Sync, start
   and end** to check the alignment and programme bounds. Right-click a
   word or waveform point to set Sync for that microphone, Start or End.
   Mark the same sound on every microphone. Choose Done to return to editing.
2. Use the marker arrows and the Play button beside each suggestion to
   review edits. Type over one timed word to correct its text.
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
   **New segment** or add an **Ad break**. Left-click to seek. For a more
   precise position, right-click a word or a point on a waveform.
   Start opens Segment 1. You do not need any clips to mark the programme.
5. Click the triangle beside two or more complete turns outside the
   programme or cut across all microphones. Click again to expand them.
   Folding changes only the view. Use **Restore** to undo a cut.
6. Open **Running order** from the project menu. Select a row and drop a
   FLAC or WAV to assign or replace a clip. Choose **Default sting** for
   all later segments, or drop a previous `.jive` to reuse its intro,
   default sting, outro and voice entries. This does not copy adverts.
   Drag the voice entry on an intro or sting and choose **Preview**.
   At a shared point, the full advert plays before the sting.
   - **Detach clip** keeps the marker. **Use default** restores the shared sting.
   - To move a marker, first click the destination in the editor. Select
     the marker in **Running order** and choose **Move to**. **Remove marker**
     removes its clip too, without cutting speech.
7. Choose **Export mix** from the project menu and select Mono or Stereo
   for playback and export. Click **Export FLAC + WAV** or press <kbd>Ctrl</kbd>+<kbd>E</kbd>
   to write 24-bit FLAC and WAV beside the project, or beside
   the first recording if no project is saved. Studio numbers new files to
   avoid replacing existing ones. The destination must support hard links
   for the first save and for export.

On macOS, use <kbd>Command</kbd> instead of <kbd>Ctrl</kbd> for these shortcuts.

A project references its recordings and clips by relative paths. It does
not contain them. Keep those paths intact when moving the project and media.

> [!IMPORTANT]
> Studio still reads versions 1 and 2. Ad breaks and segments without
> a sting need version 3. Older editors cannot open these projects.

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
