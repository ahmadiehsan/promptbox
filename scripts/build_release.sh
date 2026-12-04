#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")/.."

if [ $# -ne 2 ]; then
    echo "usage: $0 <tag> <arch>" >&2
    exit 1
fi

tag=$1
arch=$2
version=${tag#v}

rm -rf dist
mkdir -p dist

CGO_ENABLED=1 go build -trimpath -ldflags "-s -w" -o dist/promptbox .
cp README.md dist/
tar -czf "dist/promptbox_${version}_Linux_${arch}.tar.gz" -C dist promptbox README.md
