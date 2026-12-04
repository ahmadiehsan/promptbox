import "_share.just"
import "_working_dir.just"

build *args:
    go build "$@"

run *args:
    go run . "$@"

test *args:
    go test ./... "$@"

vet *args:
    go vet "$@" ./...

fmt *args:
    go fmt "$@" ./...

mod *args:
    go mod "$@"
