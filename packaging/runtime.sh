#!/usr/bin/env bash
set -euo pipefail

# Populate a clean native checkout. Never extract over the Nix shell's link.
mkdir -p third_party build/bin build/crisp
mkdir third_party/ffmpeg-statigo

extract() {
    local url=$1 sha=$2 destination=$3 strip=$4 archive=${5:-build/download.tar.gz}
    curl -fsSL --retry 3 "$url" -o "$archive"
    echo "$sha  $archive" | shasum -a 256 -c -
    tar xf "$archive" -C "$destination" --strip-components="$strip"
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

# Use the same source and Apple silicon fix as the pinned Nix package.
mkdir build/soxr-src
extract https://deb.debian.org/debian/pool/main/libs/libsoxr/libsoxr_0.1.3.orig.tar.xz \
    b111c15fdc8c029989330ff559184198c161100a59312f5dc19ddeb9b5a15889 \
    build/soxr-src 1 build/notices/soxr-0.1.3-Source.tar.xz
patch -d build/soxr-src -p1 < packaging/notices/arm64-check.patch
cmake -S build/soxr-src -B build/soxr-build -DCMAKE_INSTALL_PREFIX="$PWD/build/soxr" \
    -DCMAKE_POLICY_VERSION_MINIMUM=3.10 -DCMAKE_POSITION_INDEPENDENT_CODE=ON \
    -DBUILD_SHARED_LIBS=OFF -DWITH_OPENMP=OFF -DWITH_LSR_BINDINGS=OFF -DBUILD_TESTS=OFF
cmake --build build/soxr-build --parallel
cmake --install build/soxr-build
