#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")/.."

if [ $# -ne 1 ]; then
    echo "usage: $0 <tag>" >&2
    exit 1
fi

tag=$1
version=${tag#v}
checksums="dist/promptbox_${version}_checksums.txt"

scripts/print_version.sh "$tag" >/dev/null

(
    cd dist
    sha256sum -- *.tar.gz > "promptbox_${version}_checksums.txt"
)

if gh release view "$tag" >/dev/null 2>&1; then
    gh release edit "$tag" --notes "$(scripts/print_release_notes.sh "$tag")"
    gh release upload "$tag" dist/*.tar.gz "$checksums" --clobber
else
    gh release create "$tag" \
        --verify-tag \
        --title "$tag" \
        --notes "$(scripts/print_release_notes.sh "$tag")" \
        dist/*.tar.gz "$checksums"
fi
