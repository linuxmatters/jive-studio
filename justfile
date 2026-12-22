# Requires just 1.23.0 or later.
# Override Tailor's all-commands build without editing its managed recipes.
set allow-duplicate-recipes
import 'just/loader.just'

# List available recipes
default:
    @just --list

# Try transcript editing with three synthetic voices
prototype:
    go run -tags espeak ./experiments/guigui/demo

# Prepare read-only markers from the saved episode 98 CPU transcripts
prepare-review:
    go run ./cmd/markers renders/trial/cpu/full

# Open the saved episode 98 review without running inference
review:
    go run ./experiments/guigui/demo -review renders/episode-98-review/episode.json

# Build the desktop with local transcription
build:
    bash just/project/build.sh

# Remove only the local desktop build
clean:
    #!/usr/bin/env bash
    set -eu
    if [[ -L bin ]]; then
        echo "Refusing to clean through a bin symlink" >&2
        exit 1
    fi
    rm -f bin/jive-studio
    rmdir bin 2>/dev/null || true

# Build and open Studio, a saved project or presenter recordings
[positional-arguments]
run *paths:
    #!/usr/bin/env bash
    exec bash just/project/build.sh run "$@"

alias studio := run

# Open the prepared episode 98 session with editable sync and programme points
episode:
    just run testdata/LMP-98-*-LUFS-16-processed.flac

# Compare the three local models on the processed episode 98 tracks
transcription-trial:
    bash experiments/transcription/trial.sh
