#!/usr/bin/env bash
# From the project root: prepare.sh EMPTY_OUTPUT TRACK [TRACK ...]
set -euo pipefail
umask 077
if (( $# < 2 )) || [[ ! -d $1 ]]; then
    echo "usage: prepare.sh EMPTY_OUTPUT TRACK [TRACK ...]" >&2
    exit 1
fi
shopt -s nullglob dotglob
entries=("$1"/*)
if (( ${#entries[@]} )); then
    echo "Preparation needs an empty directory: $1" >&2
    exit 1
fi

runtime="$PWD/bin/asr"
cpu="$runtime/avx512/libcrispasr-linux-x86_64-avx512"
if [[ ! -r "$cpu/lib/libcrispasr.so" ]]; then
    echo "Missing cached CrispASR runtime in $cpu" >&2
    exit 1
fi

# Use the trial's Linux x86-64 socket filter for the build, probe and inference.
python3 - "$1/offline.bpf" <<'PY'
import struct, sys
with open(sys.argv[1], "xb") as f:
    for insn in [(32,0,0,0), (21,0,1,41), (6,0,0,0x50001), (6,0,0,0x7fff0000)]:
        f.write(struct.pack("HBBI", *insn))
PY
offline=(setpriv --no-new-privs --seccomp-filter "$1/offline.bpf")
libs="$(dirname "$(g++ -print-file-name=libstdc++.so.6)")${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
export CGO_CFLAGS="-I$cpu/include ${CGO_CFLAGS-}" CGO_LDFLAGS="-L$cpu/lib ${CGO_LDFLAGS-}"
export LD_LIBRARY_PATH="$cpu/lib:$libs" OMP_NUM_THREADS=8 OPENBLAS_NUM_THREADS=1
GOPROXY=off "${offline[@]}" go build -tags crispasr -o bin/prepare-transcripts ./cmd/transcribe

# Use only the tested Radeon driver, never the software renderer.
gpu="$runtime/vulkan/libcrispasr-linux-x86_64-vulkan/lib"
icd=/run/opengl-driver/share/vulkan/icd.d/radeon_icd.x86_64.json
loader=${JIVE_STUDIO_VULKAN_LIB-}
unset JIVE_STUDIO_ASR_GPU
if [[ -r "$gpu/libcrispasr.so" && -n "$loader" && -r "$loader/libvulkan.so.1" &&
      -r "$icd" && ":${VK_DRIVER_FILES-$icd}:" == *":$icd:"* ]] &&
    devices=$(VK_DRIVER_FILES="$icd" "${offline[@]}" env -u DISPLAY -u WAYLAND_DISPLAY vulkaninfo --summary 2>/dev/null) &&
    [[ $devices == *DRIVER_ID_MESA_RADV* ]]; then
    name=$(awk -F ' = ' '/deviceName/ { name=$2; n++ } END { if (n == 1) print name }' <<<"$devices")
    export JIVE_STUDIO_ASR_GPU="${name:-AMD Radeon (RADV)}"
    export VK_DRIVER_FILES="$icd" LD_LIBRARY_PATH="$gpu:$loader:$libs"
fi
exec "${offline[@]}" bin/prepare-transcripts prepare cohere "$@"
