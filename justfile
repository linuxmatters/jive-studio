# Requires just 1.23.0 or later.
import 'just/loader.just'

# List available recipes
default:
    @just --list

# Try transcript editing with three synthetic voices
prototype:
    nix shell --inputs-from . nixpkgs#espeak-ng -c go run ./experiments/guigui/demo

# Prepare read-only markers from the saved episode 98 CPU transcripts
prepare-review:
    go run ./cmd/markers renders/trial/cpu/full

# Open the saved episode 98 review without running inference
review:
    go run ./experiments/guigui/demo -review renders/episode-98-review/episode.json

# Open Studio, a saved project or presenter recordings in the development shell
[positional-arguments]
run *paths:
    #!/usr/bin/env bash
    set -eu
    set -- go run ./cmd/jive-studio -- "$@"
    if [[ ${JIVE_STUDIO_ROOT-} != "$PWD" || ( $OSTYPE == linux* && -z ${JIVE_STUDIO_VULKAN_LIB-} ) ]]; then
        exec nix develop -c "$@"
    fi
    exec "$@"

alias studio := run

# Open the prepared episode 98 session with editable sync and programme points
episode:
    just run testdata/LMP-98-*-LUFS-16-processed.flac

# Compare the three local models on the processed episode 98 tracks
transcription-trial:
    bash experiments/transcription/trial.sh
