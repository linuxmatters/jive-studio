#!/usr/bin/env bash
set -euo pipefail

version=${1:?usage: bash packaging/linux.sh VERSION}
GOARCH=$(go env GOARCH)
export VERSION=$version GOARCH
archive="artifacts/jive-studio-$version-linux-$GOARCH.tar.gz"
deb="artifacts/jive-studio_${version}_$GOARCH.deb"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

mkdir -p artifacts "$work/jive-studio"
install -m755 build/bin/jive-studio "$work/jive-studio/jive-studio"
cp -r build/notices "$work/jive-studio/"
tar -czf "$archive" -C "$work" jive-studio
for format in deb rpm archlinux; do
    # nfpm is plain Go. Do not link it with the libraries of Studio.
    CGO_ENABLED=0 go run github.com/goreleaser/nfpm/v2/cmd/nfpm@v2.49.2 package \
        --config packaging/nfpm.yaml --packager "$format" --target artifacts/
done
bash packaging/flatpak.sh "$version" "$deb"

moved="$work/Studio test"
mkdir -p "$moved/archive"
tar -xzf "$archive" -C "$moved/archive"
dpkg-deb --extract "$deb" "$moved/installed"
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
