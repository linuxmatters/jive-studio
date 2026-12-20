# Jive Studio

Jive Studio lets you edit a multi-presenter podcast through its transcript.
Cut a passage across all microphones, mute one voice or place a sting
between sections. Preview and export a mono or stereo mix without changing
the original recordings.

Studio is in development. We have tested the desktop on Linux x86-64.
See the [brief](docs/BRIEF.md) for the intended experience and the
[design](docs/DESIGN.md) for the implementation and trial results.

## Edit an episode

From the repository root, enter the development shell:

```sh
nix develop
```

To reopen a saved project, run `just studio` and drop the `.jive` file into
the window, or pass its path. This does not require a speech recogniser.

```sh
just studio recordings/recordings.jive
```

To prepare an episode, use at least two presenter recordings, one per
presenter. Studio accepts mono or stereo FLAC and 16-, 24- or 32-bit PCM WAV,
including 32-bit floating-point WAV. Neither opening nor preparing calls
the `ffmpeg` or `ffprobe` executables.

**Before importing new recordings**, set up local transcription once.
The current preparation helper requires Linux x86-64 with AVX-512, Python 3
and `setpriv` with seccomp filter support.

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
On that configuration, with `patchelf` and `vulkaninfo` available, also
install the Vulkan archive. Studio uses it only when its driver check passes.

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

Run `just studio` and drop the presenter recordings into the window,
or pass their paths:

```sh
just studio recordings/fern.wav recordings/moss.flac
```

1. Check the sync points. If there is no count-in, click the same sound
   on each microphone and press Alt+S each time. Use Alt+I and Alt+O
   to set Start and End, including in silence.
2. Use Alt+Down to review suggestions and Enter to preview. Type over one
   timed word to correct its text. **Delete on a selection cuts audio
   across all microphones.** Check the other voices before confirming an
   overlap warning. To keep the timing, mute one voice instead. Choose
   **Restore** to reverse one edit.
3. Press Ctrl+S to save a project beside the first recording. Before this,
   Studio stores edits in a local preparation cache. Studio names the project
   using the episode prefix or folder name and saves further changes
   automatically. Reopen the project, not the recordings.
4. Open **Music** to assign the intro, default sting and outro. Select the
   incoming word or waveform point to add a break. Set voice entry cues and
   preview transitions. Choose **Mono** or **Stereo** for playback and export.
5. Press Ctrl+E to write 24-bit FLAC and WAV beside the project, or beside
   the first recording if no project is saved. Studio numbers new files to
   avoid replacing existing ones. The destination must support hard links
   for the first save and for export.

A project references its recordings and music by relative paths. It does
not contain them. Keep those paths intact when moving the project and media.

> [!IMPORTANT]
> Projects with mix settings use format version 2, which older Studio
> versions cannot open.

## Development

Run `just --list` in the development shell to see the available commands.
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
