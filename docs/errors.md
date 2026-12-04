# Errors Guide

Every user-visible error has two layers:

1. A short, plain-language sentence saying what failed. For example: *Couldn't save the prompt.*
2. A **Show more** control that expands the technical detail in place: the underlying error, the failing operation, the affected record identifiers, and a stack trace where one is available. **Show less** collapses it.

Rules:

- The technical detail is collapsed by default; the user opts in.
- It is selectable and copyable, so it can be pasted straight into a fix.
- Expanding it opens no new window, page or modal and does not push the workspace aside.
- A successful save shows nothing. Surface an error only when a user action failed or data could not be persisted.
- Keep the friendly layer short; length belongs in the expanded layer.
- No always-visible status bar exists for save state.
- Never swallow an error to keep the UI clean.
