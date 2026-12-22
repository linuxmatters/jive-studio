#!/usr/bin/env bash
set -euo pipefail

version=${1:?usage: bash packaging/linux.sh VERSION}
output="artifacts/jive-studio-$version-linux-amd64"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
deb="$work/deb"
app="$deb/usr/lib/jive-studio"

mkdir -p artifacts "$app" "$deb/usr/bin" "$deb/DEBIAN"
install -m755 build/bin/jive-studio "$app/jive-studio"
cp -r build/notices "$app/"
tar -czf "$output.tar.gz" -C "$deb/usr/lib" jive-studio

ln -s ../lib/jive-studio/jive-studio "$deb/usr/bin/jive-studio"
install -Dm644 pages/icon.svg "$deb/usr/share/icons/hicolor/scalable/apps/jive-studio.svg"
install -Dm644 /dev/stdin "$deb/usr/share/applications/jive-studio.desktop" <<'EOF'
[Desktop Entry]
Type=Application
Name=Jive Studio
Exec=jive-studio %F
Icon=jive-studio
StartupWMClass=jive-studio
Categories=AudioVideo;Audio;AudioVideoEditing;
EOF
install -m644 /dev/stdin "$deb/DEBIAN/control" <<EOF
Package: jive-studio
Version: $version
Architecture: amd64
Maintainer: Martin Wimpress <code@wimpress.io>
Description: Edit multi-presenter podcasts by editing the transcript
Depends: libc6 (>= 2.39), libstdc++6, libgcc-s1, libatomic1, zlib1g, libasound2t64, libgl1, libegl1, libx11-6, libxcursor1, libxext6, libxi6, libxinerama1, libxrandr2, libxrender1, mesa-utils, libgtk-3-0t64
EOF
dpkg-deb --root-owner-group --build "$deb" "$output.deb"

moved="$work/Studio test"
mkdir -p "$moved/archive"
tar -xzf "$output.tar.gz" -C "$moved/archive"
dpkg-deb --extract "$output.deb" "$moved/installed"
test "$(readlink "$moved/installed/usr/bin/jive-studio")" = ../lib/jive-studio/jive-studio
for package in "$moved/archive" "$moved/installed"; do
    studio="$package/jive-studio/jive-studio"
    if [[ $package == "$moved/installed" ]]; then
        studio="$package/usr/bin/jive-studio"
    fi
    xvfb-run -a python3 packaging/verify-package.py "$package" "$studio" "$version"
    root=$(dirname "$(readlink -f "$studio")")
    test -s "$root/notices/statigo.txt"
    test -s "$root/notices/soxr-0.1.3-Source.tar.xz"
    test -s "$root/notices/go/github.com/linuxmatters/ffmpeg-statigo/LICENSE"
    test -s "$root/notices/go/github.com/hajimehoshi/dialog/LICENSE"
    test -s "$root/notices/crispasr/LICENSE.ggml"
    { readelf -d "$studio" && ldd "$studio"; } | awk '
        /RPATH|RUNPATH|not found|lib(avcodec|avformat|avutil|swresample|swscale|x264|mp3lame|opus|soxr|crispasr|ggml[^ ]*|vulkan|openblas|gomp|gfortran|quadmath)\.so/ {
            print "Unexpected library:", $0
            exit 1
        }'
done
