#!/usr/bin/env bash
set -euo pipefail

version=${1:?usage: bash packaging/macos.sh VERSION}
stage=$(mktemp -d build/macos.XXXXXXXX)
trap 'rm -rf "$stage"' EXIT
app="$stage/Jive Studio.app"
bin="$app/Contents/MacOS"
lib="$app/Contents/Frameworks"
resources="$app/Contents/Resources"
icons="$stage/JiveStudio.iconset"
mkdir -p "$bin" "$lib" "$resources" "$icons" dist
cp -R build/notices "$resources/"
cp packaging/Info.plist "$app/Contents/"
plutil -insert CFBundleShortVersionString -string "$version" "$app/Contents/Info.plist"
plutil -insert CFBundleVersion -string "$version" "$app/Contents/Info.plist"

icon=experiments/guigui/icons/jive-studio.png
for size in 16 32 128 256 512; do
    sips -z "$size" "$size" "$icon" --out "$icons/icon_${size}x${size}.png" >/dev/null
    sips -z "$((2 * size))" "$((2 * size))" "$icon" --out "$icons/icon_${size}x${size}@2x.png" >/dev/null
done
iconutil -c icns "$icons" -o "$resources/JiveStudio.icns"

install -m755 build/bin/{jive-studio,transcribe,ffmpeg,ffprobe} "$bin/"
# The CrispASR libraries resolve one another through their own @loader_path.
install -m755 build/crisp/lib/*.1.dylib "$(brew --prefix libsoxr)/lib/libsoxr.0.dylib" "$lib/"
soxr=$(otool -D "$lib/libsoxr.0.dylib" | tail -n 1)
install_name_tool -id @rpath/libsoxr.0.dylib "$lib/libsoxr.0.dylib"
for tool in "$bin/jive-studio" "$bin/transcribe"; do
    install_name_tool -change "$soxr" @executable_path/../Frameworks/libsoxr.0.dylib \
        -change @rpath/libcrispasr.1.dylib @executable_path/../Frameworks/libcrispasr.1.dylib "$tool"
done

# Use a native launcher so that the signature travels inside the executable.
clang -x c -o "$bin/Jive Studio" - <<'C'
#include <libgen.h>
#include <stdio.h>
#include <stdlib.h>
#include <unistd.h>

int main(int argc, char **argv) {
    char *self = realpath(argv[0], NULL);
    if (!self) return 1;
    char *bin = dirname(self), *studio, *helper, *path;
    const char *old = getenv("PATH");
    if (asprintf(&studio, "%s/jive-studio", bin) < 0 ||
        asprintf(&helper, "%s/transcribe", bin) < 0 ||
        asprintf(&path, "%s:%s", bin, old ? old : "/usr/bin:/bin") < 0 ||
        setenv("PATH", path, 1) ||
        setenv("JIVE_STUDIO_TRANSCRIBE", helper, 1) ||
        setenv("OMP_NUM_THREADS", "8", 1) ||
        setenv("OPENBLAS_NUM_THREADS", "1", 1)) return 1;
    argv[0] = studio;
    execv(studio, argv);
    perror(studio);
    return 1;
}
C

otool -L "$bin"/* "$lib"/*.dylib | awk '
    /compatibility version/ && $1 !~ /^(\/(usr\/lib|System\/Library)\/|@rpath\/|@executable_path\/\.\.\/Frameworks\/)/ {
        print "Unbundled library:", $1
        exit 1
    }'
codesign --force --sign - "$lib"/*.dylib "$bin"/{jive-studio,transcribe,ffmpeg,ffprobe}
codesign --force --sign - "$app"
archive="dist/jive-studio-$version-macos-arm64.zip"
ditto -c -k --keepParent "$app" "$archive"

ditto -x -k "$archive" "$stage/verify"
app="$stage/verify/Jive Studio.app"
bin="$app/Contents/MacOS"
codesign --verify --deep --strict --verbose "$app"
"$bin/Jive Studio" --version | grep -Fx "Version: $version"
"$bin/transcribe" check | grep -E '^CrispASR [0-9]'
"$bin/ffmpeg" -version >/dev/null
"$bin/ffprobe" -version >/dev/null
