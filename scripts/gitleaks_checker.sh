#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")/.."

if ! git rev-parse --git-dir >/dev/null 2>&1; then
    echo "This is not a git checkout, so there is no history to scan." >&2
    exit 1
fi

if ! git rev-parse --verify --quiet HEAD >/dev/null; then
    echo "No commit to scan."
    exit 0
fi

status=0
go run github.com/zricethezav/gitleaks/v8@v8.30.1 git --redact --verbose --exit-code 2 || status=$?

case "$status" in
0)
    ;;
2)
    echo "A secret is in the history. Rewrite the commit that carries it, then run the checks again." >&2
    exit 1
    ;;
*)
    echo "The history scan did not run. Check that go is installed and the gitleaks module builds." >&2
    exit 1
    ;;
esac
