#!/usr/bin/env bash
set -euo pipefail

out=${1:?usage: bash packaging/notices.sh DESTINATION CRISP_NOTICES}
crisp=${2:?missing CrispASR notices directory}
mkdir -p "$out"/{crispasr,go}
cp packaging/notices/* "$out/"
cp packaging/crispasr.sources "$crisp"/LICENSE* "$crisp"/THIRD_PARTY_NOTICES.txt "$out/crispasr/"
goroot=$(go env GOROOT)
licence=$goroot/LICENSE
# Nix omits the root licence but keeps the same Go licence in x/sys.
[[ -f $licence ]] || licence=$goroot/src/vendor/golang.org/x/sys/LICENSE
cp "$licence" "$out/go/"
go list -tags=crispasr -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Dir}}{{end}}{{end}}' ./cmd/jive-studio |
    sort -u | while read -r module dir; do
        dir=${dir:-vendor/$module}
        for file in "$dir"/LICENSE* "$dir"/COPYING*; do
            if [[ -f $file ]]; then
                mkdir -p "$out/go/$module"
                cp "$file" "$out/go/$module/"
            fi
        done
    done
for notice in LICENSE internal/encoder/NOTICE.md \
    internal/video/{README.md,assets/OFL.txt} internal/desktop/icons/{README.md,OFL.txt} \
    internal/desktop/fonts/{README,WorkSans-OFL,FiraCode-OFL}.* \
    internal/desktop/flags/{README.md,LICENSE} \
    internal/fonts/{README.md,NotoSans-OFL.txt,NotoSansCJK-OFL.txt}; do
    mkdir -p "$out/$(dirname "$notice")"
    cp "$notice" "$out/$notice"
done
find "$out" -type f -exec chmod 644 {} +
