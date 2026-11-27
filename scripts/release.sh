#!/bin/sh
set -eu

if [ "$#" -ne 1 ]; then
  echo "usage: $0 VERSION (for example: $0 0.3.0)" >&2
  exit 2
fi

version=$1
case "$version" in
  *[!0-9A-Za-z.-]* | "" )
    echo "invalid version: $version" >&2
    exit 2
    ;;
esac

root=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
cd "$root"
mkdir -p dist

for target in darwin:arm64 darwin:amd64 linux:arm64 linux:amd64; do
  os=${target%%:*}
  arch=${target##*:}
  echo "building rsscli $version $os/$arch"
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags="-s -w" \
    -o "dist/rsscli_${version}_${os}_${arch}" .
done

cd dist
shasum -a 256 rsscli_${version}_* > SHA256SUMS
shasum -a 256 -c SHA256SUMS
