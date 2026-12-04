# Library Guide

Rules for categories, prompts, their text, variables, filling and copying.

## Categories

- A category name is unique among categories not in Trash.
- Creation is inline: a temporary row in the sidebar, committed on Enter or a click outside. An empty name, or one already taken by an active category, discards the row silently.
- A category has no detail panel of its own. The header strip above the prompt list is its detail area, and its name edits in place there.

## Prompts

- Creation is inline in the current category's prompt list, committed the same way. An empty title discards the row.
- Every editable prompt field is edited where it is shown. There is no Edit button and no separate edit page.
- The title is required; a prompt saved without text is a legitimate draft.

## Prompt text

- Plain multi-line text: what the user came to reuse. No formatting, no rendering.
- Always editable, never click-to-edit, so typing costs one click. Enter inserts a newline.
- It may be empty; empty text cannot be copied. Emptying it stores empty text rather than deleting the prompt.
- It is the only place variables are declared.

## Variables

- A variable is a named hole in the prompt text, filled before the prompt is copied.
- The text is the only place its name is written. Variables follow the text: a new placeholder gains a row, a removed placeholder loses its row and settings in the same save. This is what stops a variable existing without a placeholder, a placeholder without a variable, or two spellings of one name.
- A placeholder is `{{name}}`: two opening braces, the name, two closing braces. Names are case-sensitive and use letters, digits, `_`, `-` or `.`; anything else is literal text. A repeated name is one variable.
- The kind is Text, Boolean or Choice. A new variable is Text with no default.
- A choice needs at least one option before it can be copied, and its default must be one of its options. Changing the options clears a default that is no longer among them.
- Removing a choice's last option keeps the previous list.
- A variable with no default must be filled. A boolean always has a value.
- Variables belong to the prompt: they are never trashed, searched or stored on their own.
- The variables section folds. It starts open when a prompt is created and closed when a saved one is opened; its heading toggles it.
- A search that matched a variable opens the section, so the highlighted row is visible.

## Filling and copying

- Filled values are interface state. Never stored, exported or searched; they reset when the prompt closes or the application restarts. The saved prompt holds the prompt text and the variable settings, never a particular filled value.
- Copy is unavailable while the prompt text is empty and while any variable lacks a value. While unavailable, a short line names the next action: *Add prompt text* or *Fill 2 fields*.
- Copy replaces every placeholder with its value in one pass, writing `true` or `false` for a boolean. The result is never stored, never added to a history, never sent.
- A prompt with no variables is copied as its text, unchanged.

## Required and optional

- Category name and prompt title are required. Prompt text and every variable setting are optional.
- An incomplete prompt stays visible and editable; only Copy is blocked, and it says why.
- Clearing a required name keeps the previous value, so the field never ends up blank and the user never retypes what they did not mean to delete.
- Empty optional fields add no clutter.
