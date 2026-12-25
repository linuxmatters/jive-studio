# Releases

Studio has no published releases yet. Builder produces candidate packages for Linux on x86-64 and ARM64, and for Apple silicon. Use [Getting started](https://github.com/linuxmatters/jive-studio/wiki/Getting-Started#install-studio) to run from source.

## What a version means

- `go run ./cmd/jive-studio --version` reports `dev` in the development shell.
- Just, the [Builder workflow](https://github.com/linuxmatters/jive-studio/blob/main/.github/workflows/build-go.yml) and Nix set `main.version` at build time. The tag has a `v` prefix. The binary and packages do not.
- On `main`, Builder uses the candidate version in `BUILD_TAG`, currently `v0.1.0`. Update that fallback for the next release. A candidate reports `Version: 0.1.0`, so use the workflow run and commit to identify it.
- Only a push of a tag such as `v0.1.0` publishes a release. A manual run never publishes, even when you select a tag.

## Check the candidate on GitHub

Open [Builder](https://github.com/linuxmatters/jive-studio/actions/workflows/build-go.yml) for the intended commit on `main`. Builder runs the lint, security and test jobs first. **Sentinel** lets the package builds start only when every check has passed. Each Linux build also installs its Flatpak, starts Studio in the sandbox and opens a file dialogue. **Verify release packages** then checks the checksums and installs the x86-64 packages on Debian, Fedora, openSUSE and Arch Linux. Pull requests run the same jobs. Only a version tag starts **Release**.

Download the following workflow artefacts from the same run within three days. Extract the outer GitHub archives into one folder. Keep the Mac app ZIP and the Linux tarballs intact for the checksum check.

| Workflow artefact | Files for 0.1.0 |
| --- | --- |
| `jive-studio-linux-amd64` | `jive-studio_0.1.0_amd64.deb`, `jive-studio-0.1.0-1.x86_64.rpm`, `jive-studio-0.1.0-1-x86_64.pkg.tar.zst`, `jive-studio-0.1.0-x86_64.flatpak` and `jive-studio-0.1.0-linux-amd64.tar.gz` |
| `jive-studio-linux-arm64` | `jive-studio_0.1.0_arm64.deb`, `jive-studio-0.1.0-1.aarch64.rpm`, `jive-studio-0.1.0-1-aarch64.pkg.tar.zst`, `jive-studio-0.1.0-aarch64.flatpak` and `jive-studio-0.1.0-linux-arm64.tar.gz` |
| `jive-studio-darwin-arm64` | `jive-studio-0.1.0-macos-arm64.zip` |
| `jive-studio-checksums` | `jive-studio_0.1.0_checksums.txt` |

Run `shasum -a 256 -c jive-studio_0.1.0_checksums.txt` in that folder. Test each package on its target desktop before tagging the checked commit.

On Ubuntu 24.04 or Debian 13, install the package with
`sudo apt install ./jive-studio_0.1.0_amd64.deb`. APT installs
`mesa-utils` for the graphics check. The Linux Nix package provides
`glxinfo` through `mesa-demos`. For the tarball, install GTK 3 with its
settings schemas, ALSA, X11, GL, EGL and your distribution's package for
`glxinfo`. Extract the archive and run `./jive-studio/jive-studio`.

Test the Flatpak with
`flatpak install --user ./jive-studio-0.1.0-$(uname -m).flatpak`. It can read and
write your files, but it keeps its models and settings in
`~/.var/app/sh.linuxmatters.jive-studio/`, apart from other installations.

Studio uses GTK 3 on Linux and AppKit on macOS for file and folder selection.

## Check a local snapshot

Use a clean, disposable checkout on the target desktop with the [native build dependencies](https://github.com/linuxmatters/jive-studio/blob/main/.github/workflows/build-go.yml). On Linux, also install the Debian packages `flatpak`, `appstream`, `appstream-compose` and `librsvg2-common`, because every Linux build makes a Flatpak. The [packaging scripts](https://github.com/linuxmatters/jive-studio/tree/main/packaging) verify the same Statigo, CrispASR and SoXR versions as the [Nix package](https://github.com/linuxmatters/jive-studio/blob/main/nix/package.nix). Do not prepare the native build over a development shell's Statigo link.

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

- On Linux, install with APT on a clean system. Check the installed notices and repeat the desktop checks with and without the graphics probe. Check the transcript, waveforms and preview on both paths.
- On macOS, check actual loads and process attempts during startup and editing. Only system libraries and frameworks should load as dependencies. No external command should run.
- Import disposable copies with verified local weights and an empty cache. Cancel, retry and save. Repeat with networking disabled outside Studio. Linux does not enforce a socket filter. Open a copy of the prepared project without weights or a connection and check preview and export.

Without media commands installed, export to a new folder and reopen progress during the job. Play the finished movie, jump to a chapter and listen through the outro. Verify the MP3 size and duration in Show Notes. On Apple silicon, also check the signature, Finder launch and VideoToolbox. A Nix evaluation does not test the app.

### Trace the native desktop

Verify the candidate checksums before extracting the packages into fresh directories. Inventory executable and library files, dynamic dependencies and search paths, including every bundled library.

- Linux: inspect `dpkg-deb -f package.deb Depends`, `readelf -d jive-studio` and `ldd` on the trusted package executable. In the display session, launch Studio under `strace -f -yy -s 4096 -e trace=%process,%file`. Record failed file searches, process attempts and library loads as well as successful launches. Repeat with and without `glxinfo` to exercise GLX and EGL.
- macOS: inspect `otool -L` and `otool -l` output and run `codesign --verify --deep --strict "Jive Studio.app"`. Where authorised, start `fs_usage -w -f exec -f pathname` before launching the app. Record actual loads and process attempts, including `posix_spawn` and `execve`. Check Finder launch as well as direct execution.

Use a controlled, non-empty `PATH`. Verify that the observer detects a missing command, a failed absolute launch and a successful child process. A failed Go command lookup need not start a process. Treat lost events, missed controls or insufficient privileges as incomplete evidence.

Trace file and directory selection, cancellation, errors, playback, editing, model availability, preparation and export. On Linux, the system graphics probe is expected. The recognition worker is another process of Studio itself. Observe network attempts with verified local weights, then deny network access externally and repeat. Check explicit model downloads separately. Verify the CPU fallback when the GPU is absent or unusable. Compare preparation with the same [synthetic pair](https://github.com/linuxmatters/jive-studio/wiki/Development#synthetic-recordings-and-offline-preparation), including transcript timings, backend, wall time and peak memory use.

Startup probes and direct dependencies alone do not establish desktop parity. A release needs three things: a Builder run with every package verified, an install and the interactive checks on each target desktop (playback, file selection, shortcuts and hardware encoding), and the redistribution check under Publish a checked build. Native build and worker checks do not replace the interactive checks.

Before retiring either standalone media tool, compare the same finished master, episode details and artwork on Linux and macOS. Check filenames, decoded duration, channel separation, tags, cover, thumbnail, long titles, animation and audio-video sync through the outro. Check software video encoding on a machine without a supported GPU.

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

Before distributing a package, give each recipient the matching Studio source, build instructions, required build inputs and SoXR source, or equivalent access from the same download location. Include the pinned recogniser sources listed in `notices/crispasr/crispasr.sources` and the corresponding Statigo sources and build scripts listed in `notices/statigo.txt`. On the Mac, the notices are under `Contents/Resources`. Under LGPL 2.1 section 6, the distribution terms must permit modification of the work for the recipient's own use and reverse engineering to debug such modifications.

## Publish a checked build

After native verification and approval to publish:

1. On a clean checkout of the checked commit, run `just release 0.1.0`. This creates the local annotated tag only.
2. Run `git push origin v0.1.0`. Every runner rebuilds from the tag. Builder checks all the packages together before [GoReleaser](https://github.com/linuxmatters/jive-studio/blob/main/.goreleaser.yaml) publishes them and their SHA-256 file.
3. Check the release downloads against the checksum file from the release, not the earlier candidate. Test on each desktop. Download a model, import recordings, save, reopen offline, preview and export.

Only the release job can write to the repository. After publication it records the version in `nix/version` on a separate commit and moves `latest` there. It does not change `main` or the version tag.

Before the first release, check redistribution rights for the [video fonts](https://github.com/linuxmatters/jive-studio/blob/main/internal/video/README.md), [interface fonts](https://github.com/linuxmatters/jive-studio/blob/main/internal/desktop/fonts/README.md), [fallback fonts](https://github.com/linuxmatters/jive-studio/blob/main/internal/fonts/README.md), media libraries, recogniser and model downloads.

## Package links

[Haberdasher](https://github.com/wimpysworld/Haberdasher) reads the latest published release of each registered project. Studio is not registered. The README already links to all eight package repositories. The package keys in [the Tailor configuration](https://github.com/linuxmatters/jive-studio/blob/main/.tailor.yml) select the buttons, not the release targets.

After registration and publication, check that each host opens the Studio installation instructions at `#jive-studio`. Verify each package on its target platform before listing it in release notes.

## Publish the manual and social assets

The files in `wiki/` are the source of the manual.

- Review `tailor baste --verbose` for the wiki import plan and other repository changes before applying settings. If the enabled wiki has no pages, save the approved Home page in GitHub first. Review the subsequent import, the wiki base revision and the publishing workflow. Check links in both the checkout and the published wiki.
- Run `go run ./tools/hero` inside the development shell to draw the README banners and the social preview, `pages/og.png`. Do not run `just og --force`, because it replaces the preview with the standard Tailor picture. GitHub's social preview needs a separate upload under **Settings > General > Social preview**.
- The README takes its banners from `pages/` and its other social images from the `social-assets` branch. Keep the animated Cutline banners in `pages/`. Check both themes.
- The social workflow generates the images on the `social-assets` branch every day, and after a change to `.tailor.yml`. After a change to the social settings, run `tailor social --static --live --output-dir DIRECTORY --update-readme` with a temporary directory. It fills the marked blocks in the README. After a Tailor update, check that the job still passes and that the statistics panel shows the issue and pull request counts.
