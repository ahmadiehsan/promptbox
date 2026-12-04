# Promptbox

A single-user, local-first desktop tool for keeping prompt templates and getting one of them filled and copied. The vocabulary below keeps apart what the user saves from what the user types once.

## Language

### The library

**Category**:
A named group that holds prompts.
_Avoid_: Folder, group, collection

**Category name**:
The label of a category, unique among the categories that are not in Trash.
_Avoid_: Title, key

**Prompt**:
A title and a prompt text, stored in one category.
_Avoid_: Template, snippet, item

**Prompt title**:
The label of a prompt, required and free to repeat across prompts.
_Avoid_: Name, heading

**Prompt text**:
The reusable text of a prompt, and the only place its variables are named.
_Avoid_: Body, content, template

**Variable**:
A named hole in a prompt text that is filled before the prompt is copied.
_Avoid_: Placeholder, field, parameter, slot

**Placeholder**:
The `{{name}}` group inside a prompt text that declares one variable.
_Avoid_: Token, tag, macro

**Variable kind**:
Which of the three fill controls a variable uses: text, boolean or choice.
_Avoid_: Type, control type

**Default**:
The value a fill field starts at.
_Avoid_: Initial value, preset

**Option**:
One value in a choice variable's ordered list.
_Avoid_: Value, entry

### Workspace

**Detail area**:
A place where a value is edited where it is shown.
_Avoid_: Editor panel, form

**List area**:
A place where a click selects a row and never edits it.
_Avoid_: Tree, table

**Default view**:
The state with no category and no prompt open, which is how the application starts and where Esc returns.
_Avoid_: Home, start screen, blank state

**In-place editing**:
Turning a value in a detail area into an editor where it stands.
_Avoid_: Edit mode, edit dialog

**Inline creation**:
Adding a category or prompt through a temporary row inside its list.
_Avoid_: New-item dialog, create modal

**Category header strip**:
The category's detail area, a single row above the prompt list.
_Avoid_: Category bar, toolbar

**Menu row**:
A sidebar row that takes the user to a destination, such as Trash or Settings.
_Avoid_: Button, action row

### Filling and copying

**Fill field**:
The control that takes one value for one variable.
_Avoid_: Input, form field, answer

**Filled value**:
A value the user supplies for one use of a prompt; it is never stored.
_Avoid_: Answer, saved value, entry

**Resolution**:
The rule that turns a prompt and its filled values into the resolved text, or names what still blocks it.
_Avoid_: Rendering, interpolation, substitution

**Resolved text**:
The text Resolution produces from a prompt and its filled values; the product's only output.
_Avoid_: Filled prompt, result, answer

**Copy**:
The action that puts resolved text on the clipboard.
_Avoid_: Export, generate

### Search

**Matched field**:
The field a search result matched on: a prompt title, a category name, a prompt text or a variable name.
_Avoid_: Hit, match type, match reason

### Trash

**Trash**:
The recovery area holding trashed categories and prompts.
_Avoid_: Recycle Bin, bin, archive

**Active**:
The state of a category or prompt that is not in Trash.
_Avoid_: Live, visible, present

**Trash** (verb):
To move a category or prompt to Trash.
_Avoid_: Delete, remove

**Permanent delete**:
To destroy a trashed item and everything under it, with no way back.
_Avoid_: Delete, purge, destroy

_Delete_ alone is ambiguous here: the product's *Delete Category* control trashes, and its *Permanent Delete* destroys. Say which one is meant.

**Restore**:
To return a trashed item to normal use.
_Avoid_: Undelete, recover, bring back

**Empty Trash**:
Permanently deleting everything Trash holds.

**Label**:
What a Trash row shows for an item: a category's name or a prompt's title.
_Avoid_: Title, name, when the item may be either

### Data and settings

**Snapshot**:
The complete stored data, trashed items included, written as one file.
_Avoid_: Backup, dump, export file

**Export**:
Writing a snapshot to a file.
_Avoid_: Backup

**Import**:
Replacing all stored data with the contents of a snapshot file.
_Avoid_: Restore, backup

**Theme mode**:
One of System, Light or Night, the only preference the application keeps.
_Avoid_: Dark mode, appearance, skin
