#!/usr/bin/env bash
set -euo pipefail

# Populate a clean native checkout. Never extract over the Nix shell's link.
mkdir -p third_party build/bin build/crisp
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
        ffmpeg=e6639da84b9f1c91c41776558a97a8dc3ff348b476df71cb582b3872bb6af5d4
        recogniser=linux-x86_64
        crisp=01a416b2b79330f6e1e82c86dffb0113bca4f02dcaa41b2565815b8e0901505c
        ;;
    darwin/arm64)
        platform=darwin-arm64
        ffmpeg=2a2cc43c159e534d35bdbc3ea6db25217317cc05d2bf1130df95c05e02665f5f
        recogniser=macos-arm64
        crisp=b681dcd6c81197df1a9edee2f8331b094c444a1e06a45f0c2fa265bbfedeb738
        ;;
    *) echo "Unsupported release target" >&2; exit 1 ;;
esac
extract "https://codeload.github.com/linuxmatters/ffmpeg-statigo/tar.gz/$statigo" \
    aceb034f69b88fa294a2573c9c51f0fed7a71cefdd69b6dbd5ac7b0a0b824b30 third_party/ffmpeg-statigo 1
extract "https://github.com/linuxmatters/ffmpeg-statigo/releases/download/lib-8.1.3.0/ffmpeg-$platform.tar.gz" \
    "$ffmpeg" third_party/ffmpeg-statigo/lib 0
extract "https://github.com/CrispStrobe/CrispASR/releases/download/v0.8.61/libcrispasr-$recogniser.tar.gz" \
    "$crisp" build/crisp 1

bash packaging/notices.sh build/notices build/crisp
