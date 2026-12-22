#!/usr/bin/env bash
set -euo pipefail

version=${1:?usage: bash packaging/macos.sh VERSION}
stage=$(mktemp -d build/macos.XXXXXXXX)
trap 'rm -rf "$stage"' EXIT
app="$stage/Jive Studio.app"
bin="$app/Contents/MacOS"
resources="$app/Contents/Resources"
icons="$stage/JiveStudio.iconset"
mkdir -p "$bin" "$resources" "$icons" artifacts
cp -R build/notices "$resources/"
cp packaging/Info.plist "$app/Contents/"
plutil -insert CFBundleShortVersionString -string "$version" "$app/Contents/Info.plist"
plutil -insert CFBundleVersion -string "$version" "$app/Contents/Info.plist"

cp experiments/guigui/icons/jive-studio.png "$icons/icon_128x128.png"
iconutil -c icns "$icons" -o "$resources/JiveStudio.icns"

install -m755 build/bin/jive-studio "$bin/Jive Studio"
codesign --force --sign - "$bin/Jive Studio"
codesign --force --sign - "$app"
archive="artifacts/jive-studio-$version-macos-arm64.zip"
ditto -c -k --keepParent "$app" "$archive"

ditto -x -k "$archive" "$stage/verify"
app="$stage/verify/Jive Studio.app"
bin="$app/Contents/MacOS"
codesign --verify --deep --strict --verbose "$app"
python3 packaging/verify-package.py "$stage/verify" "$bin/Jive Studio"
otool -L -l "$bin/Jive Studio" | awk '
    /\(compatibility version/ && $1 !~ /^\/(usr\/lib|System\/Library)\// ||
    $1 == "cmd" && $2 == "LC_RPATH" {
        print "Unexpected library or search path:", $0
        exit 1
    }'
"$bin/Jive Studio" --version | grep -Fx "Version: $version"
"$bin/Jive Studio" --studio-worker check | grep -E '^CrispASR [0-9]'
test -s "$app/Contents/Resources/notices/statigo.txt"
test -s "$app/Contents/Resources/notices/soxr-0.1.3-Source.tar.xz"
test -s "$app/Contents/Resources/notices/go/github.com/linuxmatters/ffmpeg-statigo/LICENSE"
test -s "$app/Contents/Resources/notices/go/github.com/hajimehoshi/dialog/LICENSE"
test -s "$app/Contents/Resources/notices/crispasr/LICENSE.ggml"
