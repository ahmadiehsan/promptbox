import "_share.just"
import "_working_dir.just"

install *args:
    uvx pre-commit install "$@"

run *args:
    uvx pre-commit run "$@"

run_all *args:
    uvx pre-commit run --all-files "$@"

manual *args:
    uvx pre-commit run --hook-stage manual --all-files "$@"
