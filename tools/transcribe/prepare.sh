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

if [[ $(uname -sm) != "Linux x86_64" ]]; then
    echo "The offline socket filter requires Linux x86-64" >&2
    exit 1
fi
: "${JIVE_STUDIO_CRISPASR:?Run this helper in the Studio development shell}"
: "${JIVE_STUDIO_TAGS:?Run this helper in the Studio development shell}"

work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT

# Deny socket(2) during the build, probe and inference.
python3 - "$work/offline.bpf" <<'PY'
import struct, sys
with open(sys.argv[1], "xb") as f:
    for insn in [(32,0,0,0), (21,0,1,41), (6,0,0,0x50001), (6,0,0,0x7fff0000)]:
        f.write(struct.pack("HBBI", *insn))
PY
offline=(setpriv --no-new-privs --seccomp-filter "$work/offline.bpf")
export CGO_CFLAGS="-I$JIVE_STUDIO_CRISPASR/include ${CGO_CFLAGS-}"
CGO_LDFLAGS="-L$JIVE_STUDIO_CRISPASR/lib $(<"$JIVE_STUDIO_CRISPASR/lib/ldflags") ${CGO_LDFLAGS-}"
export CGO_LDFLAGS
BASH_ENV='' GOPROXY=off "${offline[@]}" go build -tags "$JIVE_STUDIO_TAGS" -o "$work/transcribe" ./tools/transcribe

# Use only the tested Radeon driver, never the software renderer.
icd=/run/opengl-driver/share/vulkan/icd.d/radeon_icd.x86_64.json
export OMP_NUM_THREADS=8 OPENBLAS_NUM_THREADS=1
unset JIVE_STUDIO_ASR_GPU DISPLAY WAYLAND_DISPLAY
if [[ ! -v GGML_DISABLE_VULKAN && -r "$icd" && ":${VK_DRIVER_FILES-$icd}:" == *":$icd:"* ]] &&
    gpu=$(VK_DRIVER_FILES="$icd" "${offline[@]}" "$work/transcribe" gpu) && [[ -n $gpu ]]; then
    export VK_DRIVER_FILES="$icd" JIVE_STUDIO_ASR_GPU="$gpu"
else
    export GGML_DISABLE_VULKAN=1
fi
"${offline[@]}" "$work/transcribe" prepare cohere en "$@"
