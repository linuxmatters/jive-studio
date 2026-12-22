# Requires just 1.23.0 or later.
# Override Tailor's all-commands build without editing its managed recipes.
set allow-duplicate-recipes
import 'just/loader.just'

# List available recipes
default:
    @just --list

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
