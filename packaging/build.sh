#!/usr/bin/env bash
set -euo pipefail

version=${1:?usage: bash packaging/build.sh VERSION}
case "$(go env GOOS)/$(go env GOARCH)" in
    linux/amd64 | linux/arm64) package=linux ;;
    darwin/arm64) package=macos ;;
    *) echo "Unsupported release target" >&2; exit 1 ;;
esac
test -s build/soxr/lib/libsoxr.a
[[ -s build/crisp/lib/libcrispasr.a ]] || bash packaging/crispasr.sh build/crisp
export PKG_CONFIG_PATH="$PWD/build/soxr/lib/pkgconfig"
export CGO_CFLAGS="-I$PWD/build/crisp/include"
CGO_LDFLAGS="-L$PWD/build/soxr/lib -L$PWD/build/crisp/lib -lcrispasr $(<build/crisp/lib/ldflags)"
export CGO_LDFLAGS
rm -rf build/notices
bash packaging/notices.sh build/notices build/crisp/share/doc/crispasr
cp build/soxr-0.1.3-Source.tar.xz build/notices/
mkdir -p build/bin
go build -tags=crispasr -trimpath -ldflags "-s -w -X main.version=$version" -o build/bin/jive-studio ./cmd/jive-studio
bash "packaging/$package.sh" "$version"
