# Desktop runtime dependencies

The [single executable design](../DESIGN.md#desktop-runtime) replaces the
launchers, helper and bundled recogniser libraries in the baseline below.
The editor still needs native display, audio and graphics libraries.
The [candidate checks](#candidate-checks) separate Linux results from
unverified platforms and producer acceptance.

## Baseline

This inventory covers `b6b2f57` on 22 December 2026 and the 0.1.0 candidates
from [Actions run 51094553828](https://github.com/linuxmatters/jive-studio/actions/runs/51094553828).
The Linux x86-64 tarball and Debian package have the same application
payload. The Apple silicon zip contains an ad-hoc signed application.
The [native packaging workflow](../../.github/workflows/build-go.yml) builds
these separately from the [Nix package](../../nix/package.nix).

## Baseline runtime commands

| Command | When and why | Availability |
| --- | --- | --- |
| `/bin/sh`, `readlink -f`, `dirname` | Resolve the application directory and set library and helper paths | Linux release launcher |
| `zenity` | Open, save and folder selection | Linux release and Nix |
| `/usr/bin/osascript` | Open, save and folder selection | macOS |
| `jive-studio-transcribe` | Dispatch recogniser checks and preparation, or answer the GPU query | Linux release symlink and Nix script |
| `offline`, `transcribe` | Apply the socket filter, then execute the recogniser | Linux release |
| `transcribe` | Run recognition without the Linux socket filter | macOS |
| `setpriv` | Apply the socket filter before recognition or the GPU probe | Linux Nix |
| `env`, `vulkaninfo`, `awk` | Probe a Radeon Vulkan device without a display and extract one device name | x86-64 Linux Nix |

The Linux release launcher (`packaging/linux-launcher.sh`) uses `exec`
to replace itself with the desktop or the offline recogniser. Its `gpu`
command returns no device. The launcher unsets `JIVE_STUDIO_ASR_GPU` on preparation.
The offline helper (`packaging/offline.c`) uses `prctl` to set
`no_new_privs` and a seccomp filter that denies `socket(2)` with `EPERM`.
Ubuntu 24.04's `setpriv` does not support `--seccomp-filter`. The macOS
native launcher uses `execv` rather than a shell.
It points directly to `Contents/MacOS/transcribe` and sets the same thread limits used
on Linux (`OMP_NUM_THREADS=8`, `OPENBLAS_NUM_THREADS=1`).

The original recogniser client accepts only an absolute `JIVE_STUDIO_TRANSCRIBE` path. The
[preparation code](../../internal/review/cache.go) uses `check`, `gpu` and
`prepare`. `check` also guards model downloads against missing CPU features
or a missing runtime. Retaining the separate recogniser process keeps model
loading and failure outside the editor and permits its socket restriction.
The helper is shipped with Studio, not an external tool the producer installs.
The Linux release replaces Nix's filter command with the bundled
native executable. Build tools, release scripts and the research
[preparation script](https://github.com/linuxmatters/jive-studio/blob/b6b2f57ef744188dc7fe3094eea11b382ae87ae9/experiments/transcription/prepare.sh) are not
desktop runtime requirements.

### Toolkit probes on Linux

The pinned toolkit versions in [go.mod](../../go.mod) call three other
commands relevant to the desktop:

| Command | Source and fallback |
| --- | --- |
| `gsettings get … gtk-key-theme` | [Guigui keybinding mode](https://github.com/guigui-gui/guigui/blob/215086d5f85d/internal/keybindingmode/keybindingmode_unix.go) reads GNOME, Cinnamon or MATE settings according to `XDG_CURRENT_DESKTOP`. |
| `xfconf-query -c xsettings -p /Gtk/KeyThemeName` | The same Guigui code uses Xfce settings. A failed or unsupported desktop probe falls back to `~/.config/gtk-3.0/settings.ini`, then default Control bindings. The result is cached at first use. |
| `gsettings get org.gnome.desktop.interface color-scheme` | [Ebitengine colour mode](https://github.com/hajimehoshi/ebiten/blob/ab7a373dc140/internal/colormode/colormode_linbsd.go) uses a one-second timeout and falls back to GTK 4 and GTK 3 settings files. Studio explicitly sets dark mode. |
| `glxinfo` | [Ebitengine window setup](https://github.com/hajimehoshi/ebiten/blob/ab7a373dc140/internal/ui/ui_linbsd.go) checks for `GLX_EXT_create_context_es2_profile` on the OpenGL ES path. Failure selects EGL rather than GLX. |

The extracted Linux desktop started under Xvfb with failing stand-ins for
these three commands on `PATH`. With `XDG_CURRENT_DESKTOP` set to GNOME
and then XFCE, including a GNOME override run, only `glxinfo` was recorded
at startup. This observation does not exercise text editing, system colour
selection, real Wayland sessions or all GPU paths. It is not evidence that
the other probes are unreachable. None requires installing another command
for the observed fallback to work.

For 0.1.0, keep the upstream probe rather than force the EGL fallback.
Ebitengine [prefers GLX on supported displays](https://github.com/hajimehoshi/ebiten/blob/ab7a373dc140/internal/ui/ui_linbsd.go#L124-L130)
because of a [Wayland failure](https://github.com/hajimehoshi/ebiten/issues/3152).
The Debian package declares `mesa-utils`, which supplies `/usr/bin/glxinfo`
on [Ubuntu 24.04](https://packages.ubuntu.com/noble/amd64/mesa-utils/filelist)
and [Debian 13](https://packages.debian.org/trixie/amd64/mesa-utils/filelist).
The Linux Nix package puts `mesa-demos` on Studio's search path. Neither
package copies the tool into Studio. A tarball cannot install dependencies.
Check the system probe separately from other command attempts.

### Native file dialogues

The [Studio chooser](https://github.com/linuxmatters/jive-studio/blob/d599f8092157e1d790f719c0063e5aabfd80637a/experiments/guigui/chooser.go) handles open,
save and directory selection. It distinguishes cancellation (an empty path)
from errors. Guigui's
[text editor example](https://github.com/guigui-gui/guigui/blob/215086d5f85d/example/internal/texteditor/dialog.go)
already uses `github.com/hajimehoshi/dialog` at `dfca0e7cf198`, with a
goroutine for each dialogue and a channel for the result.
The module has `File().Load()`, `File().Save()`, `Directory().Browse()` and
`ErrCancelled`. The [macOS implementation](https://github.com/hajimehoshi/dialog/blob/dfca0e7cf198/dlgs_darwin.go)
uses AppKit's `NSOpenPanel` and `NSSavePanel`. The [Linux implementation](https://github.com/hajimehoshi/dialog/blob/dfca0e7cf198/api_gtk3.go)
dynamically loads GTK 3 through Purego. Its `ensureGTK` panics when the
library is missing or initialisation fails. This is a candidate for removing
both chooser commands, not an existing dependency of Studio's chooser.
Test missing GTK and a failed display before dropping Zenity. The native
dialogue still requires the system GTK libraries on Linux.

The [GTK chooser](https://github.com/hajimehoshi/dialog/blob/dfca0e7cf198/dlgs_gtk3.go#L40-L88)
also needs checks for ignored titles and empty paths after acceptance.
Exercise Save As from a profile or website. Saving a project bypasses
that dialogue. If GTK cannot meet the requirements, the desktop portal
is an alternative. Use a [private session connection without autostart](https://github.com/godbus/dbus/blob/v5.2.4/conn.go#L100-L108)
to avoid invoking `dbus-launch` when the session bus is missing.

## Baseline shared libraries

The package inventory below counts regular library files, not symbolic
links. Both Linux formats ship eight files (`lib/`), while macOS ships six
(`Contents/Frameworks/`).

| Linux | macOS | Role |
| --- | --- | --- |
| `libcrispasr.so.0.8.61` | `libcrispasr.1.dylib` | Recognition API |
| `libggml-base.so.1.0.0` | `libggml-base.1.dylib` | Tensor operations |
| `libggml.so.1.0.0` | `libggml.1.dylib` | Compute backend selection |
| `libggml-cpu.so.1.0.0` | `libggml-cpu.1.dylib` | CPU backend |
| `libopenblas.so.0` | `libggml-blas.1.dylib` | BLAS compute (macOS uses system Accelerate) |
| `libgomp.so.1` | | GNU OpenMP |
| `libgfortran.so.5`, `libquadmath.so.0` | | OpenBLAS transitive dependencies |
| | `libggml-metal.1.dylib` | Apple Metal backend |

ELF `NEEDED` entries establish that `transcribe` links CrispASR, which
links GGML, OpenBLAS and OpenMP. OpenBLAS links `libgfortran`, which links
`libquadmath`. The desktop and `offline` do not link those libraries.
The macOS load commands establish the corresponding CrispASR/GGML chain,
including the Metal and BLAS backends. Neither package contains a dynamic
FFmpeg, codec or SoXR library. [Statigo is statically linked](../decisions/004-use-statigo-for-all-media.md),
and [runtime.sh](../../packaging/runtime.sh) builds static SoXR 0.1.3
without OpenMP, with the Apple silicon patch. The Nix package uses the same
Statigo revision, library release and SoXR build options.

The Linux desktop's direct ELF dependencies are `libm.so.6`, `libmvec.so.1`,
`libstdc++.so.6`, `libgcc_s.so.1`, `libc.so.6` and the glibc loader.
The helper adds `libcrispasr.so.1` to that list. Dynamic loading means this
is not the full inventory. Oto [loads ALSA](https://github.com/ebitengine/oto/blob/v3.5.1/driver_alsa_unix.go),
and [Ebitengine's X11 initialisation](https://github.com/hajimehoshi/ebiten/blob/ab7a373dc140/internal/glfw/x11_init_linbsd.go)
loads display extension libraries. Ebitengine also opens GLX or EGL at runtime.
The Debian package declares glibc 2.39 or later, libstdc++, libgcc, libgomp,
libatomic, zlib, ALSA, GL, X11, Xcursor, Xext, Xi, Xinerama, Xrandr,
Xrender and Zenity. This declaration is not a map of which libraries every
workload loads. The [Nix runtime list](../../nix/lib/go-ebitengine-runtime.nix)
includes the display and ALSA libraries on the loader search path.

On macOS, the binaries load system libc++, libSystem, libresolv and Apple
frameworks for media, graphics and security. The recogniser also uses
Accelerate and Metal through its bundled libraries. GPU drivers and the
window system belong to the host on both platforms. A package with no
bundled shared libraries would still depend on system libraries.

### Source and licence obligations

CrispASR 0.8.61 provides native library archives rather than static
recogniser archives in the original package recipe.
A static recogniser requires a compatible upstream build or a source build
with matching backends, compiler flags and model support. Removing OpenMP or
BLAS to simplify linking changes the inference path. It is not equivalent
to linking the same library statically.

The [notices script](../../packaging/notices.sh) copies upstream
CrispASR notices and the SoXR patch. The native and Nix builds add
the unmodified SoXR source archive. The upstream
CrispASR notices identify the bundled `libgomp` as GPL-3.0-or-later with
the GCC Runtime Library Exception 3.1 and identify GCC 12 on Ubuntu 22.04
as its source. The exception covers eligible compiled combinations, not
redistribution of the runtime file itself. Review the licences and exact
corresponding source for all redistributed GNU libraries, including
`libgfortran` and `libquadmath`. The upstream notices reviewed here discuss
`libgomp` but do not identify those latter two libraries by name. The
baseline package contains the libraries, not their corresponding GCC source.
Verify the source versions, licence texts and valid distribution method
under [GPLv3 section 6](https://www.gnu.org/licenses/gpl-3.0.html#section6)
and applicable LGPL terms. Static linkage also warrants this check. See
the [GCC Runtime Library Exception](https://www.gnu.org/licenses/gcc-exception-3.1.html).

## GPU selection and performance

Nix's x86-64 Linux configuration probes the Radeon ICD at
`/run/opengl-driver/share/vulkan/icd.d/radeon_icd.x86_64.json`, respects
an existing `VK_DRIVER_FILES`, requires RADV and exactly one device, and
originally selected the GPU library only when that probe succeeded. The
[preparation code](../../internal/review/cache.go) retries a failed GPU
preparation on CPU unless the model is missing or the job was cancelled.
The original Linux release uses only the CPU archive. The original Mac
archive includes Metal.

Static linking changes how CPU retry works. The pinned GGML fork
[checks for `GGML_DISABLE_VULKAN`](https://github.com/CrispStrobe/ggml/blob/b2c04a757044b418009c9ec7b36485429f0b714e/src/ggml-backend-reg.cpp#L129-L136)
when registering backends. Its [Vulkan target links the loader directly](https://github.com/CrispStrobe/ggml/blob/b2c04a757044b418009c9ec7b36485429f0b714e/src/ggml-vulkan/CMakeLists.txt#L134).
Disabling registration cannot stop the system loader resolving that dependency
before Go starts. Inspect the final executable's `DT_NEEDED` entries and
test startup and CPU recognition without the Vulkan loader. A successful
probe with no Radeon device does not cover a missing loader.

The [prepared compute study](prepared-compute.md) measured CPU and Radeon
Vulkan preparation of the same 123.35 seconds of synthetic audio. Vulkan
took 3.62 seconds (1.72 inference) and CPU took 8.27 seconds (5.67 inference),
with peak recogniser RSS of 2,308 and 4,459 MiB respectively. A second run
took 4.97 and 9.60 seconds. All 167 words matched between devices, but six
word boundaries differed by 10 to 40 ms. These are research helper timings,
not release package or native dialogue benchmarks. Keep the CPU baseline
and GPU acceleration when comparing static recogniser builds.

Jive Visualiser at `69d8c1a` has an in-process hardware encoder probe in
[`internal/encoder/hwaccel.go`](https://github.com/linuxmatters/jive-visualiser/blob/69d8c1a/internal/encoder/hwaccel.go).
It creates a Statigo hardware device and opens a codec to establish actual
encoding capability rather than parsing a command's output. Its
[Nix wrapper](https://github.com/linuxmatters/jive-visualiser/blob/69d8c1a/nix/package.nix)
detects NixOS, exposes the driver search paths and discovers readable ICDs
while preserving overrides. Studio's original wrapper exposes NixOS
video driver paths, but transcription uses its own Radeon-specific probe.
A video encoder test does not establish whether CrispASR can use a GPU.
The corresponding transcription check needs to establish recogniser
backend availability and preserve CPU fallback.

## Candidate checks

These are engineering checks with the [synthetic pair](prepared-pair.md),
not producer acceptance. The three SHA-256 checks for Builder 51094553828
passed before extraction. Do not mix those packages with a local snapshot.

Use [Builder 51151783176](https://github.com/linuxmatters/jive-studio/actions/runs/51151783176)
at `096d63a` for the private 0.1.0 trial. All three downloaded packages
matched that run's SHA-256 file. It did not publish a release. Keep them
with the matching source and build inputs. The local Linux snapshot below
is an earlier comparison, not part of this set.

| Package | Bytes | SHA-256 |
| --- | ---: | --- |
| Linux x86-64 tarball | 46,575,543 | `a910236356ca5bccd807596abf3bc619109c905cf41fe1cbbec1d1b4eed6d8e9` |
| Linux x86-64 Debian | 38,416,924 | `eeb79a74a4c7b817154153804a713ad1f0ec453735e8db642fce4729ece972d8` |
| Apple silicon ZIP | 40,644,867 | `977c691e950cd32503ff346e51501ce6624f780067917898a2cc7570eb303151` |

Both Linux packages contained the same 108,981,304-byte executable
and 34 notices. The Debian link and desktop command matched the local
snapshot. Both native package traces passed again with and without
`glxinfo`. On NixOS the final worker repeated the Radeon, CPU retry,
excluded driver and missing loader checks with the absolute model path.
The downloaded tarball ran through the NixOS compatibility loader with
EGL under Xvfb. Its import matched both Nix CPU transcripts byte for byte.
These engineering results do not replace the producer's desktop checks.

| Issue | Decision | Evidence or next check |
| --- | --- | --- |
| WW-1105 | Defer | Review the combined result after the remaining Mac desktop and performance checks. |
| WW-1106 | Ship GTK, defer AppKit | Repeat open, cancel, Save As, locate and folder selection on the Mac at all three sizes. Check focus and existing files. |
| WW-1107 | Ship Linux Control bindings, defer Mac | Repeat first text and list use with Command shortcuts and dark mode. |
| WW-1108 | Ship the system probe | APT and Nix supplied it. GLX and EGL both rendered the prepared project. |
| WW-1109 | Ship without the filter | Local imports made no network requests. Reject any claim of enforced isolation. |
| WW-1110 | Ship the direct probe | Radeon compute, driver overrides, missing loader and CPU retry passed. |
| WW-1111 | Ship static recognition | Linux x86-64 and Apple silicon prepared the pair. The native ARM Linux build passed its CPU check. |
| WW-1112 | Reject the old Linux library set, defer Mac selection | Repeat the [two-model comparison](prepared-compute.md#static-recognition-comparison-for-010) on CPU and Metal with measured device activity. |
| WW-1113 | Ship the isolated worker | Linux interruption and recovery passed. Direct and Launch Services preparation on macOS matched the research command. |
| WW-1114 | Ship the three private packages | The moved bundle passed signature and Launch Services checks. Check a Finder double-click and an interactive import separately. |
| WW-1115 | Defer | Validate the Mac trace controls and loaded libraries. Repeat offline handover and check VideoToolbox and the exported files. |

On Linux, `go build ./...`, `go vet ./...`, `go test ./...`,
`golangci-lint run ./...`, `actionlint`, `goreleaser check` and
`nix build --no-link` passed. ShellCheck passed on the packaging scripts
and local build recipe. `go mod verify` and `go mod tidy -diff` passed.
In the development shell, `just run` imported the pair with Nano on
Radeon and closed normally under Xvfb.

### File selection and preferences

The [local dialogue module](../../third_party/dialog) adapts the Guigui
example's ISC-licensed revision `dfca0e7cf198`. Rather than relying on a
new upstream API, it checks GTK loading, display initialisation and the
`org.gtk.Settings.FileChooser` schema before use. It passes the title and
rejects an empty accepted path on both platforms. On Linux, an explicit
session socket address avoids GLib starting a bus when none is available.
One GTK thread runs successive dialogues. AppKit uses a sheet on the main
queue. [Tick](https://github.com/linuxmatters/jive-studio/blob/d599f8092157e1d790f719c0063e5aabfd80637a/experiments/guigui/import.go) applies the result.
Save As uses the same hard link as before to avoid replacing another file.

Ubuntu 24.04 x86-64 under KVM ran Xvfb and Openbox. GTK 3.24.41, GLib and
GIO loaded without a session bus. No bus launcher ran. At 940 × 560,
1150 × 760 and 1640 × 940 the horizontal editor opened the same prepared
project. Compared with direct opening in Builder, the GTK trial differed
by 1, 5 and 5 toolbar pixels. Open, cancel, reopen, destination selection,
profile export, Locate MP3 and Show Notes Save As worked with spaces and
non-ASCII characters. Cancel preserved focus and copied selection. Another
Save As left the file's inode and modification time unchanged. On NixOS,
missing GTK, an unavailable GTK display and missing schemas returned
visible errors. The editor could still open Profiles.

Twelve fresh processes per build covered first text and list use with
GNOME and XFCE desktop identifiers at all three sizes. No Guigui binding
override was set. Holding a profile row without Shift or typing in a new
profile triggered one settings command in Builder, not at startup.
Setting Control bindings at the start of `Build` removed both settings
lookups. Only `glxinfo` ran, without arguments. The editor remained dark.
Ctrl+A and Ctrl+C copied `Fern`, End and Ctrl+V produced `FernFern`,
and Ctrl+Z restored `Fern`. These were virtual displays, not sessions
running the complete desktops.

### Static recognition and licensing

[Source pins](../../packaging/crispasr.sources) give the revision, archive
SHA-256 and extraction directory for CrispASR 0.8.61 and both submodules.
The archive URL is `https://api.github.com/repos/CrispStrobe/NAME/tarball/REV`.
All three hashes matched. The [build script](../../packaging/crispasr.sh)
configures Release, position-independent code, static libraries and no
backend plugins or native tuning. It leaves `GGML_STATIC` off to avoid a
static operating system link. The link command of an unbuilt CMake
consumer identifies 127 CPU or 128 Vulkan archives. The build combines
them into one archive for Studio's existing cgo bindings. Linux adds
`-lstdc++ -lm -ldl -lpthread`. Only GGML CPU objects use
`-mf16c -mfma -mavx2`. No AVX-512 or BMI2 flag is enabled.

After fetching, offline builds of the comparison `cmd/transcribe` reported
CrispASR 0.8.61 and returned 77 and 90 Nano words. CPU transcripts matched
byte for byte between the two static builds. Neither executable needed a
shared recogniser or Vulkan loader at startup. See the [repeated comparison](prepared-compute.md)
for word boundaries, memory, backend choices and timings.

Reject redistribution of the old Linux library set. Its CrispASR objects
identify GCC 11.4. The code sections of the three GNU runtimes matched
Ubuntu Jammy's GCC 12 packages `12.3.0-1ubuntu1~22.04.5`, but the build
IDs differed. That does not establish exact corresponding source.
`libgomp` and `libgfortran` use GPL-3.0-or-later with the GCC Runtime
Library Exception 3.1 for eligible combinations. Conveying those files
still requires the applicable notices and corresponding source.
`libquadmath` includes LGPL 2 and 2.1 or later terms. Check the applicable
source, modification and relinking conditions before distributing it.
OpenBLAS itself uses BSD terms. Omitting OpenMP and OpenBLAS removes all
four libraries from the recogniser. The original upstream notice file
describes upstream builds, not a list of files shipped by Studio.

- Keep the MIT notices for CrispASR, GGML and C2PA, the BSD-2-Clause
  micro-ecc notice, the upstream third-party notices, the ISC dialogue
  licence and the Go dependencies' licence files.
- Supply recipients with the matching Studio sources, patches, build
  scripts and inputs. Include corresponding sources for the GPL-3.0-or-later
  Statigo media build and the other components in [its inventory](../../packaging/notices/statigo.txt).
  The [relink instructions](../../wiki/Releases.md#relink-with-a-modified-soxr)
  cover static SoXR, its LGPL terms and the source and patch in the package.
  Check asset rights separately. A checksum or inaccessible source URL
  does not give a recipient the required source.
- The distribution supplies glibc, the C++ and GCC support libraries,
  audio, display, GTK and driver libraries. Apple supplies its system
  frameworks. Studio does not copy them into its archives. Model weights
  have separate licences and are not build inputs.

### Isolation

The shared Linux comparison with `OPENBLAS_NUM_THREADS=8` created seven
threads during OpenBLAS initialisation, before the loader transferred
control to Go. With one thread it created none. Setting this in `main`
would be too late. The selected static Linux build omits that constructor. With the same
eight-thread override, the packaged worker created no threads before
control reached Go. The loader never initialised OpenBLAS or libgomp.

In a direct Go trial with Nano, resident memory started at 12,996 KiB,
peaked at 1,049,232 KiB and remained at 142,456 KiB after a second session,
closing the model and returning unused Go memory. Cancellation 150 ms
into the first track took another 2,175 ms to return at a chunk boundary.
A separate SIGABRT during `_Cfunc_english` terminated the host process
(exit 2). Do not run recognition in the editor's address space.

Under Xvfb, closing the importer after the first Nano transcript stopped
the child in 56 ms and closed the window in 72 ms. This was a different
cancellation point from the direct trial. A forced SIGSEGV after track
one ended the worker in 53 ms, not the importer. Neither interruption
left a child, zombie or session. Try again succeeded. The retry and
another fresh import opened in 6.53 and 5.21 seconds. Both produced five
identical cache files. Worker peak RSS was 1,046,416 to 1,050,208 KiB.
The importer used 180,060 KiB after the crash and 225,248 KiB after retry.
The next importer finished at 227,416 KiB. Studio opens one episode per
window. A separate prepared editor retained a mute through both failures
and saved it without changing either source. A crash initially displayed
a register value. Unexpected exits now report that the recogniser stopped.

Both models completed in the real Studio worker with no usable search
path or display. The CPU results matched the comparison runs. Missing
weights returned 3. With the child's clipboard emulated, loader logs
showed no X11, GTK, Wayland or Vulkan lookup during CPU recognition.
Decoder initialisation tried optional x265 libraries but did not require
them. The Mac clipboard initialiser still loads Foundation and AppKit.
The installed worker completed without opening the editor on the Mac runner.

### Local Linux snapshot

A disposable Ubuntu 24.04.5 x86-64 guest ran the native build with
Go 1.27.5, GCC 13.3 and the pinned Statigo archive. After guest
interruptions, the build recompiled incomplete objects and resumed
CMake. The final recogniser archive was 56,924,026 bytes. There was
no second executable, model, script or shared library in either payload.

| File | Builder bytes | Candidate bytes | Candidate SHA-256 |
| --- | ---: | ---: | --- |
| Linux amd64 tarball | 84,413,253 | 46,581,441 | `57b8dbc419f7b6f43360648eb5667bfc42df955462c89450f1b8b8c83bb5f1b0` |
| Linux amd64 Debian package | 65,076,882 | 38,397,934 | `243fabac4d3abe1bccbe639745bd346e5e740f0bc7a7b2ef2719fb1bcc9bc9fe` |

GoReleaser 2.20.6 produced a two-file snapshot. Both checksums matched
the same guest build. The extracted trees matched, including 34 notice
files. The executable was 108,977,088 bytes in both formats, SHA-256
`4acc86b07b738d5de6f170934968e68807ea09113a1cf0ca9daa9b8330d7b10b`.
Both relocated entry points reported `Version: 0.1.0`. Debian retained
its relative symlink, icon and `Exec=jive-studio %F`. The ELF dependencies
were libstdc++, libm, libmvec, libgcc_s, libc and the glibc loader, with
no RPATH or RUNPATH. The package declares glibc 2.39, C++ and GCC support,
libatomic, zlib, ALSA, GL and EGL, X11 and its extensions, GTK 3 and
mesa-utils. The tarball needs these facilities from the host.

The [package gate](../../packaging/verify-package.py) rejects extra
executable files and native code even without execute bits. The original
Mac helper renamed and set to 0644 failed this check. Linux controls
observed a missing name without an exec, a failed absolute launch and
a successful child. The checker rejected extra calls or probe arguments,
incomplete events and lost descendants. An interrupted trace in the first
build did not count. The final run set `LP_NUM_THREADS=2` and
`GOMAXPROCS=2` in the trace environment. Complete traces of both formats saw
51 shared library names with GLX and 50 with EGL. The first run executed
`/usr/bin/glxinfo` with no arguments. The second saw the failed search
and no launch. Both saw the resolved Studio path, `--studio-worker check`
and `--studio-worker prepare cohere` with the temporary session and the
two input paths. Missing weights gave exit 3.

On clean Ubuntu Base 24.04.4 amd64, `/usr/bin/glxinfo` was absent.
Installing the candidate with APT without recommendations brought in
`mesa-utils` 9.0.0-2, `libegl1`, `libgl1` and `libgtk-3-0t64`.
`dpkg -S` attributed the probe to mesa-utils. The Debian symlink and
relocated tarball both ran the system probe without arguments under
Xvfb and Mesa llvmpipe. Removing it from a non-empty search path gave
`ENOENT` and selected EGL. On both paths and both packages, the
1150 × 760 transcript, waveforms and preview at rest and at 00:08
matched the preliminary build pixel for pixel.

The installed build repeated all twelve first-use comparisons.
The selected, held, pasted and restored regions matched the reference.
Some whole-frame comparisons differed, so this is not a pixel identity
claim. GTK opened and cancelled at all three sizes. The Debian payload
also selected a destination, located the MP3 and exercised Show Notes
Save As at 1150 × 760. The tarball completed profile Save As. The only
external execution in those traces was the no-argument graphics probe.

A second KVM boot exposed the Nehalem CPU model without AVX, AVX2,
FMA, F16C or BMI2. All three installed Linux entry points still reported
0.1.0. Their worker checks returned 1 and explained the required features.
GIO launched the relocated Debian desktop entry with the project path.
In an isolated network namespace, the editor saved a mute of track 2
from frames 549045 to 611006 and removed it on restore. FLAC, MP3 and
Markdown exports matched the original Builder application byte for byte
on the same virtual CPU. The MP3 differed from the newer CPU's MP3
at equal size. Compare like CPUs rather than relying on compressed bytes
across machines. This checks instruction selection under KVM, not the
performance of a physical older computer.

### Integrated Linux Nix build

The x86-64 Nix build used GCC 16.2, Go 1.27 and the same static recipe.
The final closure measured 602.2 MiB. The checkout build repeated project
launch, GTK selection, Radeon import, driver exclusion, CPU retry and
recognition without a Vulkan loader under Xvfb. All four imports
returned 77 and 90 words.
It installed one executable with the SVG icon, `Exec=jive-studio %F`
and notices in `share/doc/jive-studio`. Its version was 0.1.0.
`DT_NEEDED` listed the loader, libc, libm, libmvec, libdl, libpthread,
libresolv, libstdc++ and libgcc_s. The run path includes the NixOS
driver directory, GLVND (GLX and EGL), X11, ALSA, GTK and the Vulkan
loader. Do not rely on transitive run paths. The desktop adds Adwaita
and the GTK schemas to the data search path.

With a fresh home and no user tools, a startup probe and process maps
confirmed that the desktop found the Nix `mesa-demos` 9.0.0 binary,
passed no arguments and opened the GTK chooser. The driver paths reached
the graphics probe before the first frame. Explicit VA-API and oneVPL
paths, including an empty override, survived. `TAILOR_NIXOS_DRIVERS=0`
left them unset. The editor did not set the Radeon ICD for graphics.
The start probe does not detect failed command lookups.

In a headless Cage 0.3.1 session, Xwayland 24.1.15 and Mesa llvmpipe
rendered the horizontal project at 1280 × 720. With GLX enabled Studio
used GLX. Disabling the server extension made the probe fail and selected
EGL. The transcript, both waveforms and preview at rest and at 00:08
matched the preliminary build pixel for pixel. This tests a failed probe,
not an absent tool. It is not a physical desktop or listening check.

The attached XWayland session advertised XWAYLAND, GLX and DRI3.
Two short launches opened disposable copies of the same prepared
project, mapped a 2546 × 1528 window and closed normally. The Nix app
ran its own store provider and loaded Mesa GLX. The tarball used
NixOS's compatibility loader and the same library paths, with no tools
on its search path. It loaded Mesa EGL without a graphics command.
The Radeon at `0000:c9:00.0` recorded 2,931,008 and 4,241,830 ns of
graphics work respectively. These were startup checks on the attached
display. Only the virtual runs compared pixels and exercised preview.

On the NixOS host, a separate Xvfb run started the installed Nix app
with no user tools or model and saved all nine formats plus PNG. Startup
and loader logs showed the desktop video paths, no recogniser-specific
driver override and no worker. The unavailable NVIDIA library and the
unsuitable Intel driver on this AMD machine did not prevent MP4 export.
This tests driver discovery and fallback, not a specific video encoder.

### Radeon selection and fallback

The [probe](../../internal/transcription/radv.go) loads Vulkan in a
headless child. It requests API 1.2, capacity one, `VK_SUCCESS`, one
device and `VK_DRIVER_ID_MESA_RADV`. It destroys the instance before
unloading. No parsing of diagnostic commands remains. A failed query,
ambiguous list or excluded ICD selects CPU. The [GGML patch](../../packaging/ggml-vulkan.patch)
uses Vulkan-Hpp's dynamic dispatcher instead of importing loader symbols.
CPU attempts also set `GGML_DISABLE_VULKAN=1` before native registration.

The shared comparison used the same 123.35 seconds of audio and eight
threads. Cohere 2B completed in 10.071 s on a Radeon 8060S and 16.706 s
on CPU during concurrent builds. A separate run measured 2,597,650,016 ns
of compute on amdgpu at `0000:c9:00.0`. The static Nix comparison's
Nano compute counter rose from 210,240,327 to 429,452,130 ns across the
two tracks. A device name alone was not counted as GPU work.

With the installed 0.1.0 executable moved to a path with spaces, actual
Nano imports under Xvfb returned 77 and 90 words. Each run used a fresh
cache. The times below are worker totals, not throughput estimates.

| Condition | Result | Inference | Total |
| --- | --- | ---: | ---: |
| Single RADV device | Radeon, non-zero compute | 1.570 s | 2.106 s |
| Excluded ICD | CPU | 2.366 s | 2.863 s |
| Forced accelerated child exit 17 | One CPU retry | 2.398 s | 2.906 s |
| Loader removed from a test copy's run path | CPU | 2.405 s | 2.957 s |

Loader diagnostics showed failed searches for `libvulkan.so.1` and no
successful load in the last run. The editor still rendered with GLX.
Separate cancelled and missing-weight imports each launched exactly
one GPU preparation and no CPU retry. Closing the importer after track
one stopped the GPU worker in 31 ms. A forced CPU crash stopped the
worker in 42 ms. Neither left a partial cache. The surviving importer
retried in 3.61 s and a second fresh import opened in 3.51 s. Their
resident sizes after import were 231,500 and 232,152 KiB. A separate
editor saved the same overlapping mute and the source hashes matched.

### Offline import and handover

The baseline launcher denied an independent IPv4 socket with `EPERM`.
The new installed editor and worker reported `Seccomp: 0`. Linux no
longer enforces a network ban. Local preparation and a policy that
forbids creating sockets are different guarantees. Use an external
restriction when isolation matters.

Ubuntu 24.04 x86-64 under KVM ran the tarball, extracted Debian package
and Nix closure. Controlled paths contained only the system graphics
probe for the native packages and no user tools for Nix. Separate
`strace -f` network runs followed the editor and worker, including Nix's
GPU check. These saw only Studio and the graphics probe as executables.
No `offline`, `setpriv` or filter installation ran. The worker received
`OMP_NUM_THREADS=8` and `OPENBLAS_NUM_THREADS=1`.

- An independent connection to the working proxy failed with
  `ENETUNREACH` under `unshare -n`. With verified Nano weights,
  tarball and Nix imports each started with an empty cache, first with
  network access and then in that namespace. All four transcript pairs
  matched the baseline byte for byte. Local X11 and audio sockets were
  not Internet requests. No IP or DNS attempt appeared.
- Missing and damaged weights returned 3, opened model management and
  caused no network activity. Studio preserved the damaged files. In
  each build **Download and use** made two proxy connections. Verification
  of the 504,498,240-byte Nano file passed and Studio resumed import.
  Both transcript pairs again matched the baseline.
- Without weights or network access, the relocated Debian build muted
  and restored Moss, played to 01:02.1 and produced identical FLAC, MP3
  and Markdown. The Nix build played and exported all nine formats and
  a PNG. Playback used an ALSA null sink. This checks progression,
  not the sound.

The reference export used Builder's editor and libraries with the
filter removed from its launcher. Nine Nix files matched byte for byte.
Only the Ogg Opus container differed. Statigo decoded identical samples
for all six mono audio streams. WAV and FLAC held 2,980,800 samples
at 48 kHz. MP3 and M4A presented 2,738,610 at 44.1 kHz. Opus decoded
to 2,980,800. The 62.1-second movie presented 2,980,800 audio samples
and 1,863 correctly timed 1280 × 720 frames at 30 fps. Compare decoded
presentation times, not packet order. Both chapter names and positions
(0 and 14.1 s), 21 WebVTT cues, embedded captions and the 1280 × 720
thumbnail matched. The unbranded files gained no cover. Both recording
hashes remained unchanged.

### Apple silicon and ARM Linux

Linux inspection of Builder's original Mac ZIP found three arm64
executables targeting macOS 15 and six libraries targeting macOS 11.
The Metal library contained `__ggml_metallib` and linked Foundation,
Metal and MetalKit. CPU and BLAS linked Accelerate. Code page, nested
code, property list and resource hashes matched the ad-hoc signatures.
This was not native signature validation.

The [macOS 15 arm64 job](https://github.com/linuxmatters/jive-studio/actions/runs/51151783176/job/157973933889)
used Apple Clang 17 and Go 1.27.5. The ZIP contained one 92,096,624-byte
executable and 33 notices. Both bundle versions and the executable
reported 0.1.0. The recogniser targets macOS 11, but the executable
requires macOS 15. The binary contained `__ggml_metallib` and no
`LC_RPATH`. It imported only system libraries and frameworks, including
Accelerate, Metal, MetalKit and VideoToolbox. The extracted app passed
`codesign --verify --deep --strict`. This is an ad-hoc signature, not a
Developer ID signature or notarisation.

The earlier run at `f5c1f0b` exposed a bundle-specific fault. The standalone
command found Nano but the installed worker returned 3. GLFW changes
directory to the bundle's resources before Go calls main. Studio now
passes the absolute root in the child's environment. The worker no
longer relies on the working directory to find the verified weights.

After relocation, missing weights returned 3. The build job explicitly
downloaded Nano into a disposable directory. It built `cmd/transcribe`
with `GOPROXY=off` and ran it and the installed recogniser with the same
pair. Both reported CrispASR 0.8.61. With Metal disabled, both transcript
files matched byte for byte across the research command, direct worker
and Launch Services. The direct worker had no display variables or usable
search path. The default backend completed with the virtual Metal device.
See [the measurements](prepared-compute.md#apple-silicon-runner).

The runner passed the Go export tests. They allow software fallback and
do not prove hardware encoding. Launch Services did not test a Finder
double-click. Still check Finder, AppKit, Command shortcuts, the full
process and loader trace, offline handover, playback and VideoToolbox on
a desktop. The Apple silicon Nix derivation was evaluated, not built.

[Nix on ARM Linux 51158084566](https://github.com/linuxmatters/jive-studio/actions/runs/51158084566)
built the same application code at `5fa4626` on `ubuntu-24.04-arm`.
The runner reported `asimddp`, `fphp` and `asimdhp`, the dot product and
half-precision features required by the CPU backend. With an empty
environment except for `PATH=/nonexistent`, Studio reported 0.1.0 and
the worker reported CrispASR 0.8.61. The direct libraries matched the
x86-64 Nix list apart from the ARM loader, `ld-linux-aarch64.so.1`.
This checks the native build, startup and CPU guard, not ARM Linux
inference or desktop behaviour.

## Repeat the inventory and validate changes

Extract the candidate archives into new directories. Verify the release
checksums before inspection. Count real library files and inspect library
dependencies and search paths, including every bundled library.

- Linux: `dpkg-deb -f package.deb Depends`, `readelf -d jive-studio`,
  and `ldd` on the trusted package binaries with its library directory on
  the search path. Use `strace -f -yy -s 4096 -e trace=%process,%file`
  inside the display session. Observe launch and each producer action.
  Record failed searches as well as executed commands and library loads.
- macOS: `otool -L` and `otool -l` on the app executable and any frameworks, then
  `codesign --verify --deep --strict` on the app. Record actual loaded
  libraries and subprocesses during native execution. Where authorised,
  start `fs_usage -w -f exec -f pathname` before launching the app.
  Inspect both `posix_spawn` and `execve`. Exclusions or insufficient
  privileges invalidate negative results.
- Use a controlled, non-empty search path. Verify that the trace detects
  a missing command, a failed absolute launch and a successful child
  process. A [failed Go lookup](https://github.com/golang/go/blob/go1.27.5/src/os/exec/lp_unix.go#L22-L81)
  need not start a process. Treat dropped events or missed controls as
  incomplete evidence.
- Exercise open, save and directory selection, cancellation and errors,
  editing and playback, model availability, preparation and export.
  On the Linux baseline, check the socket filter separately. For the
  proposed build, observe network attempts with verified local weights,
  then deny network access externally and repeat. Check explicit model
  downloads separately. Test the CPU fallback when the GPU is
  missing or unusable. Compare preparation against the same generated pair,
  including transcript timings, backend, wall time and peak RSS.

The baseline scripts verified `--version`, helper `check`, required
notices, dynamic media library exclusions and, on macOS, signing. The
baseline inspection used ELF dynamic entries and Mach-O load commands.
It did not run the macOS app locally or trace a full producer workflow.
Startup probes and direct library dependencies alone cannot demonstrate
that a command or library is safe to remove.
