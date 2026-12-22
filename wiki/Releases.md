# Releases

Studio has no published releases yet. Builder produces private candidates for Linux x86-64 and Apple silicon. The Mac app still needs desktop checks. Use [Getting started](Getting-Started.md#install-studio) to run from source.

## What a version means

- `go run ./cmd/jive-studio --version` reports `dev` in the development shell.
- Just, the [Builder workflow](../.github/workflows/build-go.yml) and Nix set `main.version` at build time. The tag has a `v` prefix. The binary and packages do not.
- On `main`, Builder uses the candidate version in `BUILD_TAG`, currently `v0.1.0`. Update that fallback for the next release. A candidate reports `Version: 0.1.0`, so use the workflow run and commit to identify it.
- Only a push of a tag such as `v0.1.0` publishes a release. A manual run never publishes, even when you select a tag.

## Check the candidate on GitHub

Open [Builder](https://github.com/linuxmatters/jive-studio/actions/workflows/build-go.yml) for the intended commit on `main`. Both native jobs must pass and **Verify release packages** must succeed. Pull requests run the native checks without uploading packages.

Download the following workflow artefacts from the same run within three days. Extract the outer GitHub archives into one folder. Keep the Mac app ZIP and Linux tarball intact for the checksum check.

| Workflow artefact | Files for 0.1.0 |
| --- | --- |
| `jive-studio-linux-amd64` | `jive-studio-0.1.0-linux-amd64.deb` and `jive-studio-0.1.0-linux-amd64.tar.gz` |
| `jive-studio-darwin-arm64` | `jive-studio-0.1.0-macos-arm64.zip` |
| `jive-studio-checksums` | `jive-studio_0.1.0_checksums.txt` |

Run `shasum -a 256 -c jive-studio_0.1.0_checksums.txt` in that folder. Test each package on its target desktop before tagging the checked commit.

On Ubuntu 24.04 or Debian 13, install the package with
`sudo apt install ./jive-studio-0.1.0-linux-amd64.deb`. APT installs
`mesa-utils` for the graphics check. The Linux Nix package provides
`glxinfo` through `mesa-demos`. For the tarball, install GTK 3 with its
settings schemas, ALSA, X11, GL, EGL and your distribution's package for
`glxinfo`. Extract the archive and run `./jive-studio/jive-studio`.
Studio uses GTK 3 on Linux and AppKit on macOS for file and folder selection.

## Check a local snapshot

Use a clean, disposable checkout on the target desktop with the [native build dependencies](../.github/workflows/build-go.yml). The [packaging scripts](../packaging/) verify the same Statigo, CrispASR and SoXR versions as the [Nix package](../nix/package.nix). Do not prepare the native build over a development shell's Statigo link.

The intended first tag is `v0.1.0`. These commands build version `0.1.0` without creating a tag or publishing:

```sh
bash packaging/runtime.sh
bash packaging/build.sh 0.1.0
GORELEASER_CURRENT_TAG=v0.1.0 goreleaser release --snapshot
(cd artifacts && shasum -a 256 -c ../dist/jive-studio_0.1.0_checksums.txt)
```

Run the native build on each target. A single local snapshot covers only that platform. Never combine packages or checksums from different builds.

When a push to `main` changes the native build or recognition code,
Builder also checks the relocated Mac worker. It generates two synthetic
recordings, checks missing weights, then downloads and verifies Nano
on the runner. Neither the model nor the recordings enter the packages.
The Mac app requires macOS 15 or later. Its ad-hoc signature does not
identify a developer or provide notarisation.

Move the extracted package to a path with spaces. Run `jive-studio/jive-studio --version`, the installed Debian command or `"Jive Studio.app/Contents/MacOS/Jive Studio" --version`. Expect `Version: 0.1.0`. Check the Linux application menu or Finder separately. The installed application has one executable. A second process of the same executable handles local recognition. The packages do not contain model weights or a directory of shared libraries.

- On Linux, check `dpkg-deb -f package.deb Depends` and install with APT on a clean system. Check `readelf -d`, the installed notices and the [desktop trace procedure](../docs/research/desktop-runtime.md#repeat-the-inventory-and-validate-changes). Repeat with and without the graphics probe. Check the transcript, waveforms and preview on both paths.
- On macOS, run `codesign --verify --deep --strict "Jive Studio.app"`. Inspect the executable with `otool -L -l`. Check actual loads and process attempts during startup and editing. Only system libraries and frameworks should load as dependencies. No external command should run.
- Import disposable copies with verified local weights and an empty cache. Cancel, retry and save. Repeat with networking disabled outside Studio. Linux no longer enforces a socket filter. Open a copy of the prepared project without weights or a connection and check preview and export.

Without media commands installed, export to a new folder and reopen progress during the job. Play the finished movie, jump to a chapter and listen through the outro. Verify the MP3 size and duration in Show Notes. On Apple silicon, also check the signature, Finder launch and VideoToolbox. A Nix evaluation does not test the app.

## Relink with a modified SoXR

Studio statically links SoXR 0.1.3 without OpenMP. The package notices include the corresponding upstream source archive, the applied patch, and the GNU Lesser General Public License (LGPL) 2.1.

Use the Studio source for the exact release tag or candidate commit. On the target desktop, install the native build dependencies as for a local snapshot. From a clean checkout, prepare the native build:

```sh
bash packaging/runtime.sh
```

Modify the extracted and patched SoXR source in `build/soxr-src`. Rebuild the library and relink Studio (replace `0.1.0` with the version of your package):

```sh
cmake --build build/soxr-build
cmake --install build/soxr-build
GOFLAGS=-a bash packaging/build.sh 0.1.0
```

The rebuilt packages are in `artifacts/`.

Before distributing a package, including for private testing, provide each recipient with the matching Studio source, build instructions, required build inputs and SoXR source, or equivalent access from the same download location. Include the pinned recogniser sources listed in `notices/crispasr/crispasr.sources` and the corresponding Statigo sources and build scripts listed in `notices/statigo.txt`. On the Mac, the notices are under `Contents/Resources`. A private repository link alone does not give a recipient access. Under LGPL 2.1 section 6, the distribution terms must permit modification of the work for the recipient's own use and reverse engineering to debug such modifications.

## Publish a checked build

After native verification and approval to publish:

1. On a clean checkout of the checked commit, run `just release 0.1.0`. This creates the local annotated tag only.
2. Run `git push origin v0.1.0`. Both runners rebuild from the tag. Builder checks the three packages together before [GoReleaser](../.goreleaser.yaml) publishes them and their SHA-256 file.
3. Check the release downloads against the checksum file from the release, not the earlier candidate. Test on each desktop. Download a model, import recordings, save, reopen offline, preview and export.

Only the release job can write to the repository. After publication it records the version in `nix/version` on a separate commit and moves `latest` there. It does not change `main` or the version tag.

Before wider distribution, check redistribution rights for the [show assets](../internal/profile/CREDITS.md), [cover](../internal/encoder/NOTICE.md), [video backgrounds and fonts](../internal/video/README.md), media libraries, recogniser and model downloads. Profile activation does not grant redistribution rights.

## Package links

[Haberdasher](https://github.com/wimpysworld/Haberdasher) reads the latest published release of each registered project. Studio is not registered. The README already links to all eight package repositories. The package keys in [the Tailor configuration](../.tailor.yml) select the buttons, not the release targets.

After registration and publication, check that each host opens the Studio installation instructions at `#jive-studio`. Verify each package on its target platform before listing it in release notes.

## Publish the manual and social assets

The files in `wiki/` are the source of the manual. Tailor cannot publish the wiki while the repository is private. Before any visibility change, review the repository history and the rights to the bundled assets.

- Review `tailor baste --verbose` for the wiki import plan and other repository changes before applying settings. If the enabled wiki has no pages, save the approved Home page in GitHub first. Review the subsequent import, the wiki base revision and the publishing workflow. Check links in both the checkout and the published wiki.
- Run `just og` inside the development shell to create the social preview. Use `just og --force` only when replacing it. GitHub's social preview needs a separate upload under **Settings > General > Social preview**.
- The README uses local light and dark artwork so it also works in a private checkout. Run `tailor social --static --output-dir pages/social` to refresh the buttons and footer. Keep the animated Cutline banners in `pages/`. Check both themes.
- The social workflow also generates live assets on the `social-assets` branch. Tailor reads issue and pull request counts for the statistics panel. When updating the managed workflow, check that the job still grants `issues: read` and `pull-requests: read`. With a GitHub remote, `--update-readme` switches image links to that branch.
