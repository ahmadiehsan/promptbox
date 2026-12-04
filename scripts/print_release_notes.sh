#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")/.."

if [ $# -ne 1 ]; then
    echo "usage: $0 <tag>" >&2
    exit 1
fi

tag=$1
previous=$(git describe --tags --abbrev=0 --match 'v[0-9]*' "${tag}^" 2>/dev/null || true)

echo "## What's Changed"
echo

if [ -n "$previous" ]; then
    git log --no-merges --format='- %s (%h)' "${previous}..${tag}"
else
    git log --no-merges --format='- %s (%h)' "$tag"
fi
