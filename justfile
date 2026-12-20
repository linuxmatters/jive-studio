# Requires just 1.23.0 or later.
import 'just/loader.just'

# List available recipes
default:
    @just --list

# Try transcript editing with three synthetic voices
prototype:
    nix shell --inputs-from . nixpkgs#espeak-ng -c go -C experiments/guigui run .

# Prepare read-only markers from the saved episode 98 CPU transcripts
prepare-review:
    go run ./cmd/markers renders/trial/cpu/full

# Open the saved episode 98 review without running inference
review:
    go -C experiments/guigui run . -review ../../renders/episode-98-review/episode.json

# Compare the three local models on the processed episode 98 tracks
transcription-trial:
    bash experiments/transcription/trial.sh
