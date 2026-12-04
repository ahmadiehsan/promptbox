# Trash Guide

- Only categories and prompts are trashed. Variables and choice options are parts of a prompt and are removed outright with it.
- Trashing an item is immediate and needs no confirmation, because it is reversible.
- Trash is one list of categories and prompts, multi-selectable, and its rows never edit.
- Restoring a category restores what is still inside it. Restoring a prompt returns it to its category with its text, variables and options.
- A prompt whose category is in Trash cannot be restored on its own, and its row says why. Restoring the category leaves that prompt's own trashing in place: restoring the parent must not undo a choice the user made separately. Never recreate a category silently or leave a prompt without a parent.
- A category cannot be restored while another active category holds its name. Neither is renamed to fit; Restore is unavailable for that row and says why.
- If any selected item cannot be restored, Restore is unavailable. Never restore part of a selection and drop the rest quietly.
- Permanent deletion and Empty Trash require confirmation. The product has exactly one confirmation pattern.
- Items are eligible for automatic permanent deletion after 30 days. Cleanup runs at shutdown, never at startup; startup speed outranks timely cleanup.
- The database holds no orphan record. Permanently deleting a category removes its prompts, their variables and options; deleting a prompt removes its variables and options. The whole tree goes or nothing does, in one transaction.
- Trash marking is distinct from permanent deletion: trashing a category does not copy a marker onto every child row.
