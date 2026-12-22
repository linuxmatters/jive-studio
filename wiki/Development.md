# Development and testing

To try Studio with your own recordings, follow [Getting started](Getting-Started.md). To work on the desktop, use the Nix development shell from the repository root.

## Run the desktop

With Nix and Just installed, use `just build` to build only `bin/jive-studio`. Use `just run` to build and launch that same executable. Both commands enter the development shell when needed. Neither downloads transcription models. To work inside the shell and see the available commands:

```sh
nix develop
just --list
just run
```

The shell provides Go with CGO, SoXR and static CrispASR. Use `just run` or `just build` to include recognition. A plain `go build ./cmd/jive-studio` omits it. It links the pinned Statigo source, headers and default static library under `third_party/`. Use the same profile for development, tests and packages. Do not set `-tags=embedded` or install media commands. See the [media library decision](../docs/decisions/004-use-statigo-for-all-media.md).

For a synthetic conversation with three voices, make the eSpeak NG 1.52 library and headers available to `pkg-config` as `espeak-ng`. Then run `just prototype` inside the shell. Only the synthetic demo and transcription pair need this library. The demo shares the desktop editor in `experiments/guigui`. It does not test model downloads, importing your recordings or producing a complete episode.

## Build and check a change

```sh
just build
./bin/jive-studio --version
just test
just lint
```

Run `just clean` to remove the desktop executable. It leaves models, projects and packages alone. For [packaging](Releases.md#check-a-local-snapshot), use a disposable checkout. The packaging scripts put intermediate files in `build/` and packages in `artifacts/`. GoReleaser writes to `dist/`.

The version check tests the executable, not the installed runtime. To check the installed desktop and recognition process, build it from the same checkout:

```sh
nix build
./result/bin/jive-studio
```

When testing the editor, use a disposable project with copies of the recordings and clips. Preserve relative paths and timestamps. Export to a separate folder. Compare the same task before and after at 940 × 560, 1150 × 760 and 1640 × 940. For example, mute one voice during an overlap, listen and restore it without losing your place.

Keep recordings, transcripts, models, listening answers, rendered episodes and episode screenshots out of Git and issue reports. Use synthetic material for public examples.

## Find the engineering records

The [engineering index](../docs/README.md) links to the brief, technical design, decisions and research protocols. The studies describe particular revisions. Use the [manual](Home.md) for the current controls.

Edit the manual in `wiki/` in the source repository. Update [Home](Home.md) and the [sidebar](_Sidebar.md) when you add or rename a page. Use relative links so a checkout remains usable offline. See [Releases](Releases.md) for publication checks.
