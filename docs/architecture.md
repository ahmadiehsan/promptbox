# Architecture Guide

Rules for the stack, the boundary between the core and its interfaces, and the invariants that outlive any one screen.

## Stack

- **Go** for the application.
- **Gio** for the desktop UI. The application has to draw its own title bar, size an editor to the value it replaces, anchor a popover, and highlight a search match; a toolkit that owns window decoration or lacks a popover layer cannot meet those rules.
- **SQLite** through `github.com/mattn/go-sqlite3`, one local file, no server. The driver is the C library and needs CGO, which Gio already needs.
- **Linux on x86-64 and arm64.** Windows and macOS are out of scope for the first version; nothing in the design rules them out later.

## The core and its interfaces

- **Every rule lives in `core/`**, which imports nothing from the UI and can be compiled and tested without it.
- **One operation per user action.** Each rule is one exported core operation, and the read queries are part of the same API. A second interface calls these operations rather than reimplementing them.
- **Resolution is a core operation.** It takes a prompt and the supplied values and returns the final text together with what still blocks it. Copy's enabled state is that answer, never a second check written beside it.
- **Operations are self-contained and interface-neutral.** Each takes plain values, validates them, persists in one transaction, and returns a plain result plus an error. It reads no widget state, depends on nothing selected on screen, and formats no message for a human.
- **Selection and filled values are interface state.** Which prompt is open and what is typed into a fill field belong to the UI; the core is addressed by identifiers and by the values passed in.
- **Interfaces are thin adapters.** The UI contains no rule the core does not enforce: no second validation, cascade, placeholder parser or search ranking. A behaviour changes in one place.
- **Testability is the check.** An operation that cannot be called and asserted on without building UI objects has the separation wrong.
- **A second interface** is a new package that converts calls into operation inputs. It holds no rule, keeps no state between calls, and imports nothing from the UI. The command line in `cli/` is that interface; the [Command Line guide](cli.md) holds its rules.

## Data invariants

- Ownership runs category → prompt → variable → option. The [Trash guide](trash.md) holds what deletion does with it.
- The prompt text is the only record of which variables a prompt declares. Variable rows follow the text on every save, so a variable cannot exist without its placeholder or disagree with one.
- A trashed category marks itself, not each descendant: its prompts are in Trash through it. A prompt trashed on its own carries its own marker, because its category is still active.

## Local and fast

- The application makes no network request and opens no port.
- Startup speed, low idle CPU and memory use, and instant local interaction matter as much as features.
- Saves are event-driven; there is no periodic auto-save timer.
