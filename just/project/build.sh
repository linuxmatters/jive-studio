#!/usr/bin/env bash
set -euo pipefail

if [[ -z ${JIVE_STUDIO_TAGS-} || -z ${JIVE_STUDIO_CRISPASR-} ]]; then
    exec nix develop -c bash "$0" "$@"
fi

if [[ -L bin || -L bin/jive-studio || ( -e bin/jive-studio && ! -f bin/jive-studio ) ]]; then
    echo "Refusing to build through a symlink or replace a non-file" >&2
    exit 1
fi
mkdir -p bin

export CGO_CFLAGS="-I$JIVE_STUDIO_CRISPASR/include ${CGO_CFLAGS-}"
CGO_LDFLAGS="-L$JIVE_STUDIO_CRISPASR/lib $(<"$JIVE_STUDIO_CRISPASR/lib/ldflags") ${CGO_LDFLAGS-}"
export CGO_LDFLAGS

version=$(git describe --tags --match 'v*.*.*' --always --dirty 2>/dev/null || echo dev)
# Keep the Nix headers when compiler wrappers run outside the checkout.
# A Bash startup hook can otherwise unload direnv in Go's temporary directory.
BASH_ENV='' go build -trimpath -tags "$JIVE_STUDIO_TAGS" \
    -ldflags "-s -w -X main.version=${version#v} $JIVE_STUDIO_LDFLAGS" \
    -o bin/jive-studio ./cmd/jive-studio

if [[ ${1-} == run ]]; then
    shift
    exec bin/jive-studio -- "$@"
fi
