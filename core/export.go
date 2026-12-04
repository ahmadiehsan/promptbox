package core

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"time"
)

const snapshotMarker = "promptbox"

type Snapshot struct {
	Promptbox     string       `json:"promptbox"`
	SchemaVersion int          `json:"schema_version"`
	ExportedAt    time.Time    `json:"exported_at"`
	Data          SnapshotData `json:"data"`
}

type SnapshotData struct {
	Categories []SnapshotCategory `json:"categories"`
	Prompts    []SnapshotPrompt   `json:"prompts"`
	Variables  []SnapshotVariable `json:"variables"`
	Options    []SnapshotOption   `json:"options"`
}

type SnapshotCategory struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
	TrashedAt *string `json:"trashed_at"`
}

type SnapshotPrompt struct {
	ID         int64   `json:"id"`
	CategoryID int64   `json:"category_id"`
	Title      string  `json:"title"`
	Text       string  `json:"text"`
	CreatedAt  string  `json:"created_at"`
	UpdatedAt  string  `json:"updated_at"`
	TrashedAt  *string `json:"trashed_at"`
}

type SnapshotVariable struct {
	ID       int64        `json:"id"`
	PromptID int64        `json:"prompt_id"`
	Name     string       `json:"name"`
	Kind     VariableKind `json:"kind"`
	Default  *string      `json:"default_value"`
	Position int          `json:"position"`
}

type SnapshotOption struct {
	ID         int64  `json:"id"`
	VariableID int64  `json:"variable_id"`
	Value      string `json:"value"`
	Position   int    `json:"position"`
}

type Counts struct {
	Categories int `json:"categories"`
	Prompts    int `json:"prompts"`
}

func (c Counts) Empty() bool { return c.Categories == 0 && c.Prompts == 0 }

func ExportFileName(at time.Time) string {
	return fmt.Sprintf("promptbox-%s.json", at.Format("2006-01-02-1504"))
}

func (s *Store) Counts() (Counts, error) {
	const op = "count records"
	var c Counts
	err := s.db.QueryRow(`SELECT (SELECT COUNT(*) FROM categories), (SELECT COUNT(*) FROM prompts)`).
		Scan(&c.Categories, &c.Prompts)
	if err != nil {
		return Counts{}, fail(op, "Couldn't count the stored records.", err)
	}
	return c, nil
}

func (s *Store) Export(w io.Writer) error {
	const op = "export"
	version, err := s.schemaVersion()
	if err != nil {
		return fail(op, "Couldn't read the schema version.", err)
	}
	snapshot := Snapshot{Promptbox: snapshotMarker, SchemaVersion: version, ExportedAt: s.now()}
	if snapshot.Data, err = s.snapshotData(op); err != nil {
		return err
	}
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(snapshot); err != nil {
		return fail(op, "Couldn't write the export file.", err)
	}
	return nil
}

func (s *Store) Import(r io.Reader) error {
	const op = "import"
	var snapshot Snapshot
	decoder := json.NewDecoder(r)
	if err := decoder.Decode(&snapshot); err != nil {
		return fail(op, "That file is not a Promptbox export.", fmt.Errorf("%w: %v", ErrBadSnapshot, err))
	}
	if snapshot.Promptbox != snapshotMarker {
		return fail(op, "That file is not a Promptbox export.", ErrBadSnapshot)
	}
	if snapshot.SchemaVersion > len(migrations) {
		return fail(op, "That export was written by a newer version of Promptbox.",
			fmt.Errorf("%w: schema version %d", ErrBadSnapshot, snapshot.SchemaVersion))
	}
	return s.transact(op, "Couldn't import the file.", func(tx *sql.Tx) error {
		for _, table := range []string{"prompt_variable_options", "prompt_variables", "prompts", "categories"} {
			if _, err := tx.Exec(`DELETE FROM ` + table); err != nil {
				return fail(op, "Couldn't import the file.", err)
			}
		}
		for _, c := range snapshot.Data.Categories {
			_, err := tx.Exec(`INSERT INTO categories (id, name, created_at, updated_at, trashed_at) VALUES (?, ?, ?, ?, ?)`,
				c.ID, c.Name, c.CreatedAt, c.UpdatedAt, c.TrashedAt)
			if err != nil {
				return fail(op, "Couldn't import the file.", err, categoryRef(c.ID))
			}
		}
		for _, p := range snapshot.Data.Prompts {
			_, err := tx.Exec(`INSERT INTO prompts (id, category_id, title, text, created_at, updated_at, trashed_at)
				VALUES (?, ?, ?, ?, ?, ?, ?)`,
				p.ID, p.CategoryID, p.Title, p.Text, p.CreatedAt, p.UpdatedAt, p.TrashedAt)
			if err != nil {
				return fail(op, "Couldn't import the file.", err, promptRef(p.ID))
			}
		}
		for _, v := range snapshot.Data.Variables {
			_, err := tx.Exec(`INSERT INTO prompt_variables (id, prompt_id, name, kind, default_value, position) VALUES (?, ?, ?, ?, ?, ?)`,
				v.ID, v.PromptID, v.Name, v.Kind, v.Default, v.Position)
			if err != nil {
				return fail(op, "Couldn't import the file.", err, variableRef(v.ID))
			}
		}
		for _, o := range snapshot.Data.Options {
			_, err := tx.Exec(`INSERT INTO prompt_variable_options (id, variable_id, value, position) VALUES (?, ?, ?, ?)`,
				o.ID, o.VariableID, o.Value, o.Position)
			if err != nil {
				return fail(op, "Couldn't import the file.", err)
			}
		}
		return nil
	})
}

func (s *Store) snapshotData(op string) (SnapshotData, error) {
	data := SnapshotData{
		Categories: []SnapshotCategory{},
		Prompts:    []SnapshotPrompt{},
		Variables:  []SnapshotVariable{},
		Options:    []SnapshotOption{},
	}
	err := s.eachRow(op, `SELECT id, name, created_at, updated_at, trashed_at FROM categories ORDER BY id`,
		func(rows *sql.Rows) error {
			var c SnapshotCategory
			if err := rows.Scan(&c.ID, &c.Name, &c.CreatedAt, &c.UpdatedAt, &c.TrashedAt); err != nil {
				return err
			}
			data.Categories = append(data.Categories, c)
			return nil
		})
	if err != nil {
		return SnapshotData{}, err
	}
	err = s.eachRow(op, `SELECT id, category_id, title, text, created_at, updated_at, trashed_at
		FROM prompts ORDER BY id`,
		func(rows *sql.Rows) error {
			var p SnapshotPrompt
			if err := rows.Scan(&p.ID, &p.CategoryID, &p.Title, &p.Text, &p.CreatedAt, &p.UpdatedAt, &p.TrashedAt); err != nil {
				return err
			}
			data.Prompts = append(data.Prompts, p)
			return nil
		})
	if err != nil {
		return SnapshotData{}, err
	}
	err = s.eachRow(op, `SELECT id, prompt_id, name, kind, default_value, position
		FROM prompt_variables ORDER BY id`,
		func(rows *sql.Rows) error {
			var v SnapshotVariable
			if err := rows.Scan(&v.ID, &v.PromptID, &v.Name, &v.Kind, &v.Default, &v.Position); err != nil {
				return err
			}
			data.Variables = append(data.Variables, v)
			return nil
		})
	if err != nil {
		return SnapshotData{}, err
	}
	err = s.eachRow(op, `SELECT id, variable_id, value, position FROM prompt_variable_options ORDER BY id`,
		func(rows *sql.Rows) error {
			var o SnapshotOption
			if err := rows.Scan(&o.ID, &o.VariableID, &o.Value, &o.Position); err != nil {
				return err
			}
			data.Options = append(data.Options, o)
			return nil
		})
	if err != nil {
		return SnapshotData{}, err
	}
	return data, nil
}

func (s *Store) eachRow(op, query string, scan func(*sql.Rows) error) error {
	rows, err := s.db.Query(query)
	if err != nil {
		return fail(op, "Couldn't read the database.", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return fail(op, "Couldn't read the database.", err)
		}
	}
	if err := rows.Err(); err != nil {
		return fail(op, "Couldn't read the database.", err)
	}
	return nil
}
