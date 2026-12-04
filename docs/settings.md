# Settings Guide

Settings holds the theme, Export and Import, and nothing else. It is not a home for future options, and a new option there still has to justify itself.

## Theme

- Three modes: System, Light, Night.
- System is the default and the first-run state. It follows the operating system's light/dark preference and keeps following it while that preference changes. Light and Night ignore the system preference until System is chosen again.
- The choice is stored in the configuration file, not the database, because it describes this desktop rather than the user's data.
- Both themes are complete: every surface, border, text colour and state colour is defined for each, and no screen falls back to a colour that works in one theme only.
- System must look unlike the Light and Night states it resolves to, so the three modes are distinguishable at a glance.

## Export

- Export writes one JSON object carrying a schema version, the moment it was written, and the data.
- It is a full snapshot: active and trashed categories and prompts, their text, variables, options and every timestamp. Nothing is filtered, because an export that drops the Trash is not a backup. Filled values were never stored, so they are absent.
- The file is named `promptbox-YYYY-MM-DD-HHMM.json`, so successive backups sort by date and do not overwrite one another.
- Export is reachable from Settings and nowhere else. Backup is a decision the person makes deliberately, not an operation a tool can reach.

## Import

- Import replaces everything: the file's contents take the place of the database's, in one transaction. It lands completely or the existing data is untouched.
- It refuses a file that is not JSON, not a Promptbox export, or written by a newer schema than this build understands.
- When the database holds data, the user is shown how many categories and prompts will be lost and must confirm. An empty database imports without asking.
- Import restores the original row IDs, so an ID written down before a round trip names the same record after it.
- Import never merges. Merging would need records identifiable across two files, which costs the schema permanently to serve a case a single-user local tool does not have. Replace-all serves moving data between machines and getting it back.
