# A command line over the same core

Promptbox shipped with one interface, the desktop UI, and a core deliberately shaped so a second one costs an adapter. Filling a prompt is the product's daily action, and a shell is where that action often belongs, so the second interface is a command line: `cli/` parses an object-first surface (`promptbox prompt fill …`, the shape of `docker image ls`), calls the core operations, and formats their results. It prints the resolved text instead of copying it, because a clipboard needs a live process to keep its content; Export and Import stay in Settings, because a backup should be a deliberate act and never a line in a script.

## Considered options

- **A read-only command line** (list, show, search, fill). Rejected: it makes a library that can only grow from the window, while every write already exists as a core operation.
- **A separate binary.** Rejected: one build, one name and one database path; no argument opens the window, an object runs a command.
- **Verb-first grammar** (`promptbox fill …`). Rejected in favour of object first, which is how the user asked for it and how Docker demonstrates it at scale.
- **A `--copy` flag** that shells out to `wl-copy` or `xclip`. Rejected: a dependency the product cannot test, for a job one pipe already does.
- **Docker's vocabulary** (`rm`, `ls`). Rejected: the glossary bans *delete* alone as ambiguous, so the surface says `trash` and then `trash permanent-delete`; and the product's own word is the prompt list, not `ls`.

## Consequences

- `core.Resolve` reports three kinds of blocker — unknown name, invalid value, missing value. A command line can pass a name the prompt does not declare and a boolean that is neither `true` nor `false`, and both would otherwise resolve in silence to the wrong text.
- The clipboard stays the desktop UI's output, so **Copy** keeps its glossary meaning and the command line never uses the word.
- Export and Import remain in Settings only, so no script can write a snapshot.
