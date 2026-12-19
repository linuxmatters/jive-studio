# Jive Studio

Jive Studio is a Linux Matters project exploring how to edit a multi-presenter
podcast through its transcript. We want to keep the presenters in sync, preserve
the original recordings and make it easy to place stings between sections.

Start with the [design assessment](docs/DESIGN.md). The command currently
reports its version. It does not edit audio yet.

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
not registered. The current release builds use pure Go. Revisit cross-compilation
before adding a native dependency.

## Research

Use the Jive Studio project in Linear to track open questions. When an experiment
answers one, record the method, inputs, results and limitations in `docs/research/`.
Link the findings from the Linear issue. Record agreed decisions and their
reasons in `docs/decisions/` and update the design when the direction changes.
