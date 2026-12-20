#!/usr/bin/env bash
# Run from the repository root. See docs/research/timing-corpus.md for terms.
set -euo pipefail
umask 077
extractor="$PWD/experiments/transcription/maptask/main.go"
work=renders/prepared/worddata
if [[ $# == 1 && $1 == replication ]]; then
    work="renders/prepared/replication/$work"
elif (($#)); then
    echo "usage: prepare.sh [replication]" >&2
    exit 1
fi
mkdir -p "$work"
cd "$work"

fetch() {
    local source=$1 file=$2 digest=$3
    if [[ ! -f $file ]]; then
        curl --fail --silent --show-error --location --remove-on-error \
            "https://groups.inf.ed.ac.uk/maptask/$source" -o "$file"
    fi
    printf '%s  %s\n' "$digest" "$file" | sha256sum -c -
}

fetch hcrcmaptask.nxtformatv2-2.zip map.zip d6126b417d111233806c6319b0c3fbddf58fa0ccb9c80405ba87f760b9504416
if [[ ${1:-} == replication ]]; then
    fetch signals/dialogues/q5ec1.mix.wav q5ec1.mix.wav 2977e103a3f75dc35cec6747e77d2927528dc3438ae893628f871b860794d45a
    fetch signals/dialogues/q6ec1.mix.wav q6ec1.mix.wav f81b88e39466c2d96d0164ca9a79e2c2f8fad7887c3d0ad647794ad4fe2e8a13
    fetch signals/dialogues/q7ec1.mix.wav q7ec1.mix.wav 394bd248dc14df6831abf586dfad26e38518e4e5e13cccb927649387fdc70a47
    fetch signals/dialogues/q8ec1.mix.wav q8ec1.mix.wav 2c2e2969e8a4d3c456064d877744f28323cb8827632688a82b6cd14ca7177719
    manifest=7f2b351f5ca1b06136947e99ef4174cd8d0c1e1f0a0e057e0611af26c2208595
else
    fetch signals/dialogues/q1ec1.mix.wav q1ec1.mix.wav 189fe0041c36bd880b0af507bde5ed649206ceed7c8132d1e926adb7b27d1e98
    fetch signals/dialogues/q2ec1.mix.wav q2ec1.mix.wav 4cd5dba604181cb190a2bc93f5cafdea38b4850b8a677170cb3792420b124d5f
    fetch signals/dialogues/q3ec1.mix.wav q3ec1.mix.wav e752aff8f1fa1bfbbeecf05ecb016bf655744ac8f8fff3e7cc99cbd41692121f
    fetch signals/dialogues/q4ec1.mix.wav q4ec1.mix.wav 50a4dc50ea332caf5e18fcebb7b390bb98c6fc5dac85b853b8d5d9e2ecf80976
    manifest=3646b6c6e5d04953f9aedcd6f5fd284181036651a7f29aea5827cff7b1450e14
fi

go run "$extractor" "$@" | while read -r source channel end file; do
    ffmpeg -nostdin -v error -y -i "$source" -t "${end}ms" -af "pan=mono|c0=c$channel" \
        -ar 16000 -c:a pcm_s16le -bitexact "$file"
    if (($(stat -c %s "$file") != 44 + end * 32)); then
        echo "Unexpected length for $file" >&2
        exit 1
    fi
done
printf '%s  manifest.json\n' "$manifest" | sha256sum -c -
