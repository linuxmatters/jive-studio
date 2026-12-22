#!/usr/bin/env bash
set -euo pipefail

# Populate a clean native checkout. Never extract over the Nix shell's link.
mkdir -p third_party build/notices/{ffmpeg,crispasr,go} build/crisp
mkdir third_party/ffmpeg-statigo

extract() {
    local url=$1 sha=$2 destination=$3 strip=$4
    curl -fsSL --retry 3 "$url" -o build/download.tar.gz
    echo "$sha  build/download.tar.gz" | shasum -a 256 -c -
    tar xzf build/download.tar.gz -C "$destination" --strip-components="$strip"
}

# Same sources and archives as nix/package.nix.
statigo=be64a644da808f433d03b56b24b7d094ec39f3c5
case "$(go env GOOS)/$(go env GOARCH)" in
    linux/amd64)
        platform=linux-amd64
        ffmpeg=22f833f26696835b55bdea95d60ad0adedbc385625564a1f4e5948a9fd3b56b2
        recogniser=linux-x86_64
        crisp=01a416b2b79330f6e1e82c86dffb0113bca4f02dcaa41b2565815b8e0901505c
        cp /usr/share/doc/libsoxr0/copyright build/notices/soxr.txt
        ;;
    darwin/arm64)
        platform=darwin-arm64
        ffmpeg=3a76e1fe2a29672f34cb9f7c28dfe95d13930a239674f21a9d083377bcbfa56e
        recogniser=macos-arm64
        crisp=b681dcd6c81197df1a9edee2f8331b094c444a1e06a45f0c2fa265bbfedeb738
        printf '%s\n' 'SoXR 0.1.3, LGPL-2.1-or-later. See ffmpeg/COPYING.LGPLv2.1.' \
            'https://sourceforge.net/projects/soxr/' >build/notices/soxr.txt
        ;;
    *) echo "Unsupported release target" >&2; exit 1 ;;
esac
extract "https://codeload.github.com/linuxmatters/ffmpeg-statigo/tar.gz/$statigo" \
    aceb034f69b88fa294a2573c9c51f0fed7a71cefdd69b6dbd5ac7b0a0b824b30 third_party/ffmpeg-statigo 1
extract "https://github.com/linuxmatters/ffmpeg-statigo/releases/download/lib-8.1.3.0/ffmpeg-embedded-$platform.tar.gz" \
    "$ffmpeg" third_party/ffmpeg-statigo/lib 0
extract "https://github.com/CrispStrobe/CrispASR/releases/download/v0.8.61/libcrispasr-$recogniser.tar.gz" \
    "$crisp" build/crisp 1

cp build/crisp/{LICENSE,THIRD_PARTY_NOTICES.txt} build/notices/crispasr/
cp build/bin/{COPYING.GPLv3,COPYING.LGPLv2.1} build/notices/ffmpeg/
cp "$(go env GOROOT)/LICENSE" build/notices/go/
go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Dir}}{{end}}{{end}}' ./cmd/jive-studio |
    sort -u | while read -r module dir; do
        for file in "$dir"/LICENSE* "$dir"/COPYING*; do
            if [[ -f $file ]]; then
                mkdir -p "build/notices/go/$module"
                cp "$file" "build/notices/go/$module/"
            fi
        done
    done
for notice in LICENSE internal/encoder/NOTICE.md internal/profile/CREDITS.md \
    internal/video/{README.md,assets/OFL.txt} experiments/guigui/icons/{README.md,OFL.txt}; do
    mkdir -p "build/notices/$(dirname "$notice")"
    cp "$notice" "build/notices/$notice"
done
