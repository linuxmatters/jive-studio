# Jive Studio

Jive Studio is a transcript-based audio editor for multi-presenter podcasts.
We want to keep the presenters in sync, preserve the original recordings
and make it easy to place stings between sections.

The desktop can edit speech and export a mono mix. See the
[design brief](docs/BRIEF.md) for the intended workflow and the
[episode 98 trial](docs/research/episode-export.md) for what works today.

## Edit an episode

In the development shell, run `just studio` and drop a saved `.jive` project
or a set of presenter recordings into the window. You can also pass paths:

```sh
just studio recordings/fern.wav recordings/moss.flac
just studio recordings/recordings.jive
```

New recordings need the [local transcription runtime and model](docs/research/prepared-compute.md#reproduce-the-comparison)
on Linux x86-64. Use one FLAC or PCM WAV per presenter. Saved projects
open without the recogniser. Neither path runs `ffmpeg` or `ffprobe`.

1. Check the sync points. If there is no count-in, click the same sound
   on each microphone and press Alt+S each time. Use Alt+I and Alt+O
   to set Start and End, including in silence.
2. Use Alt+Down to review suggestions and Enter to listen. Cut a passage
   across all microphones or mute one voice. Choose **Restore** to reverse
   one edit. Type over a word to correct the transcript without cutting audio.
3. Press Ctrl+S to save a project beside the first recording. Studio uses
   the episode prefix or folder name and saves further changes automatically.
   Reopen the project, not the recordings. Keep the relative paths when moving them.
4. Press Ctrl+E to write 24-bit FLAC and WAV beside the project. Studio
   numbers new files to avoid replacing existing ones.

## Development

Run `nix develop` to enter the development shell, then `just --list` to see
the available commands. The shell includes Go with CGO, FFmpeg and the Tailor
development tools. On Linux, run `vulkaninfo --summary` to check which devices
Vulkan can see.

Run these commands from the repository root:

```sh
just build
./bin/jive-studio --version
just test
just lint
```

Use `experiments/` for disposable prototypes. Keep recordings, models and
rendered audio out of Git.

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

## Research

Use the Jive Studio project in Linear to track open questions. When an experiment
answers one, record the method, inputs, results and limitations in `docs/research/`.
Link the findings from the Linear issue. Record agreed decisions and their
reasons in `docs/decisions/` and update the design when the direction changes.
