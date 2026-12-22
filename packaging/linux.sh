#!/usr/bin/env bash
set -euo pipefail

version=${1:?usage: bash packaging/linux.sh VERSION}
output="artifacts/jive-studio-$version-linux-amd64"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
deb="$work/deb"
app="$deb/usr/lib/jive-studio"

mkdir -p artifacts "$app/bin" "$app/lib" "$deb/usr/bin" "$deb/DEBIAN"
install -m755 build/bin/{jive-studio,transcribe} "$app/bin/"
cp -a build/crisp/lib/*.so* "$app/lib/"
soxr=$(ldd build/bin/jive-studio | awk '$1 == "libsoxr.so.0" {print $3}')
install -m644 "$soxr" "$app/lib/libsoxr.so.0"
cp -r build/notices "$app/"
cc -O2 -Wall -Wextra -o "$app/bin/offline" packaging/offline.c
install -m755 packaging/linux-launcher.sh "$app/jive-studio"
ln -s jive-studio "$app/jive-studio-transcribe"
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
Depends: libc6 (>= 2.39), libstdc++6, libgcc-s1, libgomp1, libatomic1, zlib1g, libasound2t64, libgl1, libx11-6, libxcursor1, libxext6, libxi6, libxinerama1, libxrandr2, libxrender1, zenity
EOF
dpkg-deb --root-owner-group --build "$deb" "$output.deb"

tar -xzf "$output.tar.gz" -C "$work"
dpkg-deb --extract "$output.deb" "$work/installed"
for launcher in "$work/jive-studio/jive-studio" "$work/installed/usr/bin/jive-studio"; do
    root=$(dirname "$(readlink -f "$launcher")")
    xvfb-run -a "$launcher" --version | grep -Fx "Version: $version"
    "$root/jive-studio-transcribe" check | grep -E '^CrispASR [0-9]'
    test -s "$root/notices/statigo.txt"
    test -s "$root/notices/go/github.com/linuxmatters/ffmpeg-statigo/LICENSE"
    LD_LIBRARY_PATH="$root/lib${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}" ldd "$root/bin"/* | awk '
        /not found|lib(avcodec|avformat|avutil|swresample|swscale|x264|mp3lame|opus)\.so/ {
            print "Unexpected library:", $0
            exit 1
        }'
done
