#!/bin/sh
set -eu
root=$(dirname "$(readlink -f "$0")")
export PATH="$root/bin:$PATH" LD_LIBRARY_PATH="$root/lib${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
export JIVE_STUDIO_TRANSCRIBE="$root/jive-studio-transcribe"

if [ "${0##*/}" = jive-studio-transcribe ]; then
    [ "${1-}" != gpu ] || exit 0
    unset JIVE_STUDIO_ASR_GPU
    export OMP_NUM_THREADS=8 OPENBLAS_NUM_THREADS=1
    exec "$root/bin/offline" "$root/bin/transcribe" "$@"
fi
exec "$root/bin/jive-studio" "$@"
