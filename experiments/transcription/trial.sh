#!/usr/bin/env bash
# Reproduce the Linux x86-64 trial. Keep native libraries out of release builds.
set -euo pipefail
umask 077
tracks=(testdata/LMP-98-*-LUFS-16-processed.flac)
if (( ${#tracks[@]} != 3 )); then
    echo "Expected three processed episode 98 tracks in testdata/" >&2
    exit 1
fi

mkdir -p bin/asr renders
out=$(mktemp -d renders/transcription-XXXXXXXX)
echo "Private results: $out"
runtime="$PWD/bin/asr"
install_runtime() {
    local variant=$1 digest=$2
    local archive="libcrispasr-linux-x86_64-$variant.tar.gz"
    if [[ ! -f "$runtime/$archive" ]]; then
        gh release download v0.8.61 --repo crispstrobe/crispasr -p "$archive" -D "$runtime"
    fi
    printf '%s  %s\n' "$digest" "$runtime/$archive" | sha256sum -c -
    mkdir -p "$runtime/$variant"
    tar -xf "$runtime/$archive" -C "$runtime/$variant"
}

cpu=avx512
install_runtime "$cpu" 761567ec4d27387c50e898075ed5f70fa1be9be20cb18d8493f690ba4b144bd6
base="$runtime/$cpu/libcrispasr-linux-x86_64-$cpu"
libs="$(dirname "$(g++ -print-file-name=libstdc++.so.6)"):${LD_LIBRARY_PATH:-}"
export CGO_CFLAGS="-I$base/include ${CGO_CFLAGS-}" CGO_LDFLAGS="-L$base/lib ${CGO_LDFLAGS-}"
export LD_LIBRARY_PATH="$base/lib:$libs" OMP_NUM_THREADS=8 OPENBLAS_NUM_THREADS=1
go build -tags crispasr -o bin/transcribe ./cmd/transcribe
bin/transcribe fetch

# Linux x86-64 seccomp: deny socket(2), including in child processes.
python3 - "$out/offline.bpf" <<'PY'
import struct, sys
with open(sys.argv[1], "wb") as f:
    for insn in [(32,0,0,0), (21,0,1,41), (6,0,0,0x50001), (6,0,0,0x7fff0000)]:
        f.write(struct.pack("HBBI", *insn))
PY
trial() {
    local dir="$out/$1/$2"
    shift 2
    mkdir -p "$dir"
    for model in nano parakeet cohere; do
        echo "$dir: $model"
        setpriv --no-new-privs --seccomp-filter "$out/offline.bpf" bin/transcribe \
            "$@" "$model" "$dir" "${tracks[@]}" 2>"$dir/$model.stderr" | tee "$dir/$model.log"
    done
    bin/transcribe review "$dir" "${tracks[@]}" | tee "$dir/review.log"
}

trial cpu six -limit 6m
trial cpu full

# Restrict this workstation's Vulkan run to RADV, never the software renderer.
export VK_DRIVER_FILES=/run/opengl-driver/share/vulkan/icd.d/radeon_icd.x86_64.json
if [[ -r "$VK_DRIVER_FILES" ]]; then
    install_runtime vulkan e13370a57a012255582af233146cba43f86b26a0da11698d780150aaf8a6fab1
    loader=$(nix-store -qR "$(readlink -f "$(command -v vulkaninfo)")" | grep '/[^/]*-vulkan-loader-')
    export LD_LIBRARY_PATH="$runtime/vulkan/libcrispasr-linux-x86_64-vulkan/lib:$loader/lib:$libs"
    trial vulkan six -limit 6m
    trial vulkan full
fi
