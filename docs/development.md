# Development Guide

Rules for changing Promptbox.

## Commands

Run commands through the `just` recipes listed in the [README](../README.md), never the tools they wrap. Automation — a hook, a CI step or a script — calls the tool directly and never `just`.

A check lives in `.pre-commit-config.yaml` and nowhere else. CI runs the same hooks through `scripts/run_checks.sh`, so a hook added to the list needs no workflow change. A slow check declares the manual stage, and the script runs that stage too.

- The checks reach a hook by stage: `hooks_checker` fails when a hook declares a stage `scripts/run_checks.sh` never runs, when no stage is left for it to run in, or when the config holds no hook at all.
- `hooks_checker` fails too when `.github/workflows/checks.yaml` stops calling `scripts/run_checks.sh`, or when that workflow runs `pre-commit run` itself.
- Two hooks guard secrets: `gitleaks` scans what a commit stages, and `gitleaks_checker` scans every commit of every ref, which is why it sits in the manual stage.

## Working on a rule

- Every rule belongs in `core/`, once. The [Architecture guide](architecture.md) holds the boundary and the testability check.
- Test the core directly around data integrity: operations, foreign keys, transactions and their results.
- Test placeholder parsing and resolution with the cases that define them: a repeated name is one variable, a malformed group is literal text, a missing value is reported, a default counts as a value, and the substitution is exact. Copy calls that operation rather than reimplementing it.
- Keep an export-then-import test: export, empty the database, import, and assert the result reproduces the original exactly, Trash included.

## Building

- Build a control once and reuse it. The product uses few controls in many places, and building one twice is the same defect as writing a rule twice.
- Every text input is one control: `ui/field.go` owns the box, the focus ring, the text cursor, the press area and the click-away rule. A call site names its metrics, its editor and its anchor, and brushes nothing else.
- Every click is one control: `pressArea` owns the hand cursor, so a clickable is laid out through it rather than calling `Clickable.Layout` itself.
- Add no framework, service, abstraction, configuration system or dependency that a rule here does not justify.
- Add no model client, template engine or HTTP layer: placeholders are a rule of this product, not a dependency.
- Polish layout and wording only after behaviour is correct.

## Documentation

When a rule changes, change the page that states it in the same change. A page that disagrees with the code is out of date, and a reader who finds one wrong sentence trusts the rest less.

A new subject gets a page under `docs/` and a row in the [AGENTS.md](../AGENTS.md) table; a guide with no row is invisible.
