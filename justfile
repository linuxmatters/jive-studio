# Requires just 1.23.0 or later.
import 'just/loader.just'

# List available recipes
default:
    @just --list

# Try transcript editing with three synthetic voices
prototype:
    nix shell --inputs-from . nixpkgs#espeak-ng -c go -C experiments/guigui run .

# Compare the three local models on the processed episode 98 tracks
transcription-trial:
    bash experiments/transcription/trial.sh
