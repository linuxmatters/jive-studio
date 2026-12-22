# Releases

Studio has no standalone release. Use the [Nix package from a checkout](Getting-Started.md#install-studio). Do not push a desktop release tag with the current workflow.

## What a version means

- `go run ./cmd/jive-studio --version` reports `dev` in the development shell.
- Just, GoReleaser and Nix set `main.version` at build time. A clean tag such as `v1.2.3` gives `Version: 1.2.3` with Just or GoReleaser.
- On a clean checkout, `just release 1.2.3` creates a local annotated tag. It does not publish a release.
- Pushing a version tag triggers [the release workflow](../.github/workflows/build-go.yml). For a stable release, the workflow writes the version to `nix/version` on a separate commit and moves `latest` there. It does not change `main`.

## Before the first desktop release

1. Check redistribution rights for the [show assets](../internal/profile/CREDITS.md), [cover](../internal/encoder/NOTICE.md), [video backgrounds and fonts](../internal/video/README.md), media libraries, recogniser and model downloads. Profile activation does not grant redistribution rights.
2. Replace the pure Go cross-build in [GoReleaser](../.goreleaser.yaml) with tested native builds. The desktop needs CGO, FFmpeg Statigo, SoXR, Ebitengine libraries and the transcription runtime. Compare with the [Nix package](../nix/package.nix), including the external tools and notices it installs.
3. Test a clean installation on each target. Download a model, import recordings, save, reopen offline, preview and export. Check the version, filenames and package metadata. Measure Linux library requirements on the release builds rather than copying another project's requirements.
4. Check the release assets and their checksums before advertising a download. A bare executable is not a standalone installer if it lacks the helper and media tools.

## Package links

[Haberdasher](https://github.com/wimpysworld/Haberdasher) reads the latest published release of each registered project. Studio is not registered. The package keys in [the Tailor configuration](../.tailor.yml) select the planned download buttons. They do not publish packages.

After registration and publication, check that each host opens the Studio installation instructions at `#jive-studio`. Keep only verified hosts in the visible buttons and release notes. Add the `tailor:social-packages` marker pair to the README's Install section when downloads are available.

## Publish the manual and social assets

The files in `wiki/` are the source of the manual. Tailor cannot publish the wiki while the repository is private. Before any visibility change, review the repository history and the rights to the bundled assets.

- Review `tailor baste --verbose` for the wiki import plan and other repository changes before applying settings. If the enabled wiki has no pages, save the approved Home page in GitHub first. Review the subsequent import, the wiki base revision and the publishing workflow. Check links in both the checkout and the published wiki.
- Run `just og` inside the development shell to create the social preview. Use `just og --force` only when replacing it. GitHub's social preview needs a separate upload under **Settings > General > Social preview**.
- The social workflow generates the themed README images on the `social-assets` branch. Check the images before replacing the README's text links with `tailor social --static --update-readme`. Keep the two local Cutline banners. Check the result in both themes.
