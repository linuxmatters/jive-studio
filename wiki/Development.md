# Development and testing

To try Studio with your own recordings, follow [Getting started](Getting-Started.md). To work on the desktop, use the Nix development shell from the repository root.

## Run the desktop

With Nix and Just installed, run `just run`. The launcher enters the development shell when needed. To work inside the shell and see the available commands:

```sh
nix develop
just --list
just run
```

The shell provides Go with CGO, the pinned FFmpeg Statigo build, SoXR and the transcription helper. It also sets up the local Statigo dependency under `third_party/`. On Linux, run `vulkaninfo --summary` to see which devices Vulkan can use. A GPU is optional.

Use `just prototype` inside the shell for a synthetic conversation with three voices. The demo shares the desktop editor in `experiments/guigui`. It does not test model downloads, importing your recordings or producing a complete episode.

## Build and check a change

```sh
just build
./bin/jive-studio --version
just test
just lint
```

The version check tests the executable, not the installed runtime. To check the package with its transcription and media tools, build it from the same checkout:

```sh
nix build
./result/bin/jive-studio
```

When testing the editor, use a disposable project with copies of the recordings and clips. Preserve relative paths and timestamps. Export to a separate folder. Compare the same task before and after at 940 × 560, 1150 × 760 and 1640 × 940. For example, mute one voice during an overlap, listen and restore it without losing your place.

Keep recordings, transcripts, models, listening answers, rendered episodes and episode screenshots out of Git and issue reports. Use synthetic material for public examples.

## Find the engineering records

The [engineering index](../docs/README.md) links to the brief, technical design, decisions and research protocols. The studies describe particular revisions. Use the [manual](Home.md) for the current controls.

Edit the manual in `wiki/` in the source repository. Update [Home](Home.md) and the [sidebar](_Sidebar.md) when you add or rename a page. Use relative links so a checkout remains usable offline. See [Releases](Releases.md) for publication checks.
