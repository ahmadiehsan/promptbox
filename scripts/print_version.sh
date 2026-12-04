#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")/.."

if [ $# -ne 1 ]; then
    echo "usage: $0 <tag>" >&2
    exit 1
fi

tag=$1
head=$(git rev-parse HEAD)

if [ "$(git rev-parse -q --verify "refs/tags/${tag}^{commit}")" != "$head" ]; then
    echo "tag ${tag} does not name the checked-out commit; tag the commit you release" >&2
    exit 1
fi

echo "$tag"
