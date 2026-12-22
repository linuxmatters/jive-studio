#!/usr/bin/env bash
set -euo pipefail

version=${1:?usage: bash packaging/build.sh VERSION}
case "$(go env GOOS)/$(go env GOARCH)" in
    linux/amd64) package=linux ;;
    darwin/arm64)
        package=macos
        export CGO_LDFLAGS="-Wl,-headerpad_max_install_names"
        ;;
    *) echo "Unsupported release target" >&2; exit 1 ;;
esac
test -s build/soxr/lib/libsoxr.a
export PKG_CONFIG_PATH="$PWD/build/soxr/lib/pkgconfig"
# Go caches cgo objects across changes to pkg-config's search path.
export CGO_LDFLAGS="-L$PWD/build/soxr/lib ${CGO_LDFLAGS:-}"
go build -trimpath -ldflags "-s -w -X main.version=$version" -o build/bin/jive-studio ./cmd/jive-studio
export CGO_CFLAGS="-I$PWD/build/crisp/include"
export CGO_LDFLAGS="-L$PWD/build/crisp/lib ${CGO_LDFLAGS:-}"
if [[ $package == linux ]]; then
    export CGO_LDFLAGS="$CGO_LDFLAGS -Wl,-rpath-link,$PWD/build/crisp/lib"
fi
go build -tags=crispasr -trimpath -ldflags="-s -w" -o build/bin/transcribe ./cmd/transcribe
bash "packaging/$package.sh" "$version"
