package core

var migrations = []string{
	`CREATE TABLE categories (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		name       TEXT NOT NULL,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		trashed_at TEXT
	);
	CREATE UNIQUE INDEX categories_live_name ON categories(name COLLATE NOCASE) WHERE trashed_at IS NULL;

	CREATE TABLE prompts (
		id          INTEGER PRIMARY KEY AUTOINCREMENT,
		category_id INTEGER NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
		title       TEXT NOT NULL,
		text        TEXT NOT NULL DEFAULT '',
		created_at  TEXT NOT NULL,
		updated_at  TEXT NOT NULL,
		trashed_at  TEXT
	);
	CREATE INDEX prompts_category ON prompts(category_id);
	CREATE INDEX prompts_created ON prompts(created_at, id);

	CREATE TABLE prompt_variables (
		id            INTEGER PRIMARY KEY AUTOINCREMENT,
		prompt_id     INTEGER NOT NULL REFERENCES prompts(id) ON DELETE CASCADE,
		name          TEXT NOT NULL,
		kind          TEXT NOT NULL DEFAULT 'text',
		default_value TEXT,
		position      INTEGER NOT NULL
	);
	CREATE UNIQUE INDEX prompt_variables_name ON prompt_variables(prompt_id, name);
	CREATE INDEX prompt_variables_prompt ON prompt_variables(prompt_id, position);

	CREATE TABLE prompt_variable_options (
		id          INTEGER PRIMARY KEY AUTOINCREMENT,
		variable_id INTEGER NOT NULL REFERENCES prompt_variables(id) ON DELETE CASCADE,
		value       TEXT NOT NULL,
		position    INTEGER NOT NULL
	);
	CREATE INDEX prompt_variable_options_variable ON prompt_variable_options(variable_id, position);`,
}
