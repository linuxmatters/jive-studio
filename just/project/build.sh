#!/usr/bin/env bash
set -euo pipefail

export CGO_CFLAGS="-I$JIVE_STUDIO_CRISPASR/include ${CGO_CFLAGS-}"
CGO_LDFLAGS="-L$JIVE_STUDIO_CRISPASR/lib $(<"$JIVE_STUDIO_CRISPASR/lib/ldflags") ${CGO_LDFLAGS-}"
export CGO_LDFLAGS
if [[ ${1-} == run ]]; then
    shift
    exec go run -tags "$JIVE_STUDIO_TAGS" -ldflags "$JIVE_STUDIO_LDFLAGS" ./cmd/jive-studio -- "$@"
fi

version=$(git describe --tags --match 'v*.*.*' --always --dirty 2>/dev/null || echo dev)
go build -trimpath -tags "$JIVE_STUDIO_TAGS" -ldflags "-s -w -X main.version=${version#v} $JIVE_STUDIO_LDFLAGS" -o bin/jive-studio ./cmd/jive-studio
