#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")/.."

changed=$(git status --porcelain)

if [ -z "$changed" ]; then
    exit 0
fi

echo "A hook rewrote a file. Run 'uvx pre-commit run --all-files' and commit the result." >&2
echo "$changed" >&2
exit 1
