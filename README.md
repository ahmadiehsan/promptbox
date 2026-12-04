# Promptbox

Promptbox is a personal application for storing prompts and turning one into the text the user needs, filled in. It has a desktop window, built with Gio, and a command line, over a local SQLite database.

## Install

Download the archive for your architecture from the [latest release](../../releases/latest), extract it, and run:

```console
tar -xzf promptbox_<version>_Linux_x86_64.tar.gz
./promptbox
```

Use the `arm64` archive on an ARM machine. The binary needs no Go toolchain and no SQLite package: the database engine is compiled into it.

Every run needs glibc 2.34 or newer and the shared libraries Gio is linked against. On Debian and Ubuntu:

```console
sudo apt-get install -y libegl1 libwayland-egl1 libwayland-client0 libwayland-cursor0 \
    libxkbcommon0 libxkbcommon-x11-0 libx11-6 libx11-xcb1 libxcursor1 libxfixes3
```

The window also needs a graphical session, over EGL with X11 or Wayland. A command needs no session and no display server.

## Build from source

The target platform is Linux on x86-64 and arm64. Building it needs:

- Go 1.26.
- A C toolchain, because Gio and the SQLite driver both build through CGO.
- The X11, Wayland and Vulkan development headers, for Gio.
- `just`.
- `uv`, whose `uvx` runs the pre-commit hooks.

Then build the binary and run it:

```console
just go build
./promptbox
```

## Command line

With no arguments the binary opens the desktop window. With an object and a verb it runs one command and exits.

```text
category  list [--json]
category  create  <name>
category  rename  <name> <new-name>
category  trash   <name>

prompt    list    <category> [--json]
prompt    show    <category> <title> | <prompt-id> [--json]
prompt    create  <category> <title> [--text <file>]
prompt    rename  <category> <title> | <prompt-id> <new-title>
prompt    edit    <category> <title> | <prompt-id> --text <file>
prompt    fill    <category> <title> | <prompt-id> [--variable name=value]…
prompt    trash   <category> <title> | <prompt-id>

variable  edit    <category> <title> | <prompt-id> <name>
                  [--kind text|boolean|choice] [--default <value>] [--options a,b]

trash     list [--json]
trash     restore          <type:id>…
trash     permanent-delete <type:id>…
trash     empty

search    <query>… [--json]
```

```console
./promptbox prompt fill deploy "prod deploy" --variable tone=formal | wl-copy
./promptbox search deploy --json
./promptbox trash list
```

`-db <path>` opens another database file.

The rules behind the commands — addressing, values, output, exit codes — are in the [Command Line guide](docs/cli.md).

## Commands

Every development command is a `just` recipe. Bare `just` lists the root recipes and the modules, and `just --list go` lists the Go recipes.

| Recipe                         | Command                                            |
| ------------------------------ | -------------------------------------------------- |
| `just go build`                | `go build`, which writes `./promptbox`             |
| `just go run`                  | `go run .`                                         |
| `just go test`                 | `go test ./...`                                    |
| `just go vet`                  | `go vet ./...`                                     |
| `just go fmt`                  | `go fmt ./...`                                     |
| `just go mod tidy`             | `go mod tidy`, and every other `go mod` subcommand |
| `just precommit install`       | `pre-commit install`, which enables the hooks      |
| `just precommit run <hook-id>` | `pre-commit run <hook-id>`                         |
| `just precommit run_all`       | `pre-commit run --all-files`                       |
| `just precommit manual`        | `pre-commit run --hook-stage manual --all-files`   |

Arguments reach the command, except for `just go run`, where they reach the app itself:

```console
just go run -db /tmp/scratch.db
```

## Releasing

A pushed tag such as `v2.4.5` publishes a version. The [Release guide](docs/release.md) holds the rules.
