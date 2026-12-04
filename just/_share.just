set quiet
set no-exit-message
set positional-arguments

[default]
help:
    just --list {{ module_path() }}
