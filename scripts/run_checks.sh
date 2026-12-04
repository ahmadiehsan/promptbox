#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")/.."

uvx pre-commit run --all-files --show-diff-on-failure
uvx pre-commit run --hook-stage manual --all-files --show-diff-on-failure
