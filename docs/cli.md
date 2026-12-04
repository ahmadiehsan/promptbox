# Command Line Guide

Rules for the command line, the product's second interface. The commands themselves are listed in the [README](../README.md); this page holds what they mean.

## One core, two interfaces

The command line is a thin adapter over `core/`, like the desktop UI. It declares a surface, turns arguments into operation calls, and formats the results. It holds no rule of its own: no second validation, no second placeholder parser, no second search ranking. A behaviour change happens in the core and both interfaces get it.

Anything the command line cannot do is a decision, not a gap:

- **Export and Import** stay in the Settings view and nowhere else. A backup is a decision the person makes deliberately, never a line in a script ([Settings guide](settings.md)).
- **The theme** describes one desktop, so no command reads or writes it.
- **The clipboard** is the desktop UI's output. The command line writes the resolved text to standard output and lets the caller pipe it.
- **Trash cleanup** has no command: it stays part of the desktop application's shutdown, and a command never deletes anything Trash did not already hold at the moment it ran ([Trash guide](trash.md)).

## Addressing

- **A category** is named by its name, matched the way uniqueness is checked: ASCII letters ignore case, every other character matches exactly. Names are unique among the categories that are not in Trash, so a name needs no ID.
- **A prompt** is named by its category and its title, or by its ID alone. A title is matched exactly.
- **A Trash item** is named by its type and its ID together — `prompt:4`, `category:9` — because the two tables number their rows independently, so an ID alone names two records. `trash list` shows both columns a handle is made from.
- Prompt titles repeat by design, so two prompts in one category can share a title. A command that meets this fails and lists the IDs rather than choosing one.
- IDs survive Export and Import, so a script can keep one ([Settings guide](settings.md)).

## Values

- A value is passed as `--variable name=value`, once per variable. The first `=` splits the pair.
- A variable with no supplied value takes its default. The core applies the default; the command line does not.
- A boolean takes `true` or `false` and nothing else. `yes`, `1` and `on` are refused rather than read as `false`.
- A value for a name the prompt text does not declare is refused. So is a choice value outside its options. Both are reported instead of being dropped, because a script that silently publishes the wrong text is worse than one that fails.
- Filled values are never stored. They describe one use of a prompt, exactly as in the [Library guide](library.md).
- `--text` takes a file path, or `-` for standard input. A command reads the file before it creates or changes a prompt, so a missing file leaves the library untouched.

## Output

- `prompt fill` writes the resolved text exactly, with no added newline, so the bytes match what Copy would have put on the clipboard. A prompt that cannot be filled writes nothing to standard output and names the reason on standard error.
- The reading commands print a tab-separated table, or JSON with `--json`: `category list`, `prompt list`, `prompt show`, `trash list` and `search`. The JSON carries what a later command needs: a category's name and prompt count, a prompt's title, `prompt show`'s category, text and each variable's name, kind, default and options, `trash list`'s type, category, deletion time and blocked reason, and `search`'s prompt ID, category, matched field and matched value.
- `prompt show` prints the prompt's fields, then a blank line, then the text. A non-empty text ends on a newline so the next shell line starts clean; `fill` is the command that writes the exact bytes.
- Nothing else writes to standard output, help aside.

## Failure

| Exit code | Meaning |
| --- | --- |
| `0` | The command did what it said, or help was requested |
| `1` | The command ran and the operation failed |
| `2` | The command line itself was wrong: an unknown object or verb, a missing argument, a bad flag |

- Every message line starts `promptbox: ` and goes to standard error. A failed command writes nothing to standard output.
- A failed `fill` names what blocks it, one line per problem: empty text, unknown variables, invalid values, then missing variables.
- An expected failure prints its short message. An unexpected one prints its message, a blank line, then the technical detail, because a terminal has the room the desktop UI gives to **Show more**.
- `variable edit` applies its flags in order: kind, then options, then default. A flag that fails leaves the ones before it applied; `prompt show` reports what the variable holds now.

## Help

- `promptbox --help` and `promptbox <object> --help` print usage to standard output and exit `0`.
- `promptbox <object>` with no verb is a usage error: that object's usage goes to standard error and the exit code is `2`.
- `-db <path>` comes before the object and opens another database file. It is the only global flag.
- With no arguments at all, the binary opens the desktop window.

## Running beside the window

The database opens with WAL and a busy timeout, so a command and the desktop window can use it at the same time. The window reloads when it regains focus, which is how it shows a change made from the command line.
