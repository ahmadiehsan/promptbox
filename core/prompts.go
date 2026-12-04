package core

import (
	"database/sql"
	"errors"
	"strings"
)

const promptColumns = `p.id, p.category_id, p.title, p.text, p.created_at, p.updated_at, p.trashed_at`

func scanPrompt(row scanner) (Prompt, error) {
	var (
		p         Prompt
		created   string
		updated   string
		trashedAt sql.NullString
	)
	if err := row.Scan(&p.ID, &p.CategoryID, &p.Title, &p.Text, &created, &updated, &trashedAt); err != nil {
		return Prompt{}, err
	}
	p.CreatedAt = parseTime(created)
	p.UpdatedAt = parseTime(updated)
	p.TrashedAt = optionalTime(trashedAt)
	return p, nil
}

func promptRef(id int64) RecordRef { return RecordRef{Type: TypePrompt, ID: id} }

func (s *Store) CreatePrompt(categoryID int64, title string) (Prompt, error) {
	const op = "create prompt"
	title = strings.TrimSpace(title)
	if title == "" {
		return Prompt{}, fail(op, "A prompt needs a title.", ErrEmptyTitle, categoryRef(categoryID))
	}
	var created Prompt
	err := s.transact(op, "Couldn't create the prompt.", func(tx *sql.Tx) error {
		if _, err := readLiveCategory(tx, op, categoryID); err != nil {
			return err
		}
		now := s.stamp()
		res, err := tx.Exec(`INSERT INTO prompts (category_id, title, created_at, updated_at) VALUES (?, ?, ?, ?)`,
			categoryID, title, now, now)
		if err != nil {
			return fail(op, "Couldn't create the prompt.", err, categoryRef(categoryID))
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fail(op, "Couldn't create the prompt.", err, categoryRef(categoryID))
		}
		created, err = readPrompt(tx, id)
		return err
	})
	if err != nil {
		return Prompt{}, err
	}
	return created, nil
}

func (s *Store) SetPromptTitle(id int64, title string) (Prompt, error) {
	const op = "set prompt title"
	title = strings.TrimSpace(title)
	if title == "" {
		return Prompt{}, fail(op, "A prompt needs a title.", ErrEmptyTitle, promptRef(id))
	}
	var updated Prompt
	err := s.transact(op, "Couldn't rename the prompt.", func(tx *sql.Tx) error {
		if _, err := readLivePrompt(tx, op, id); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE prompts SET title = ?, updated_at = ? WHERE id = ?`, title, s.stamp(), id); err != nil {
			return fail(op, "Couldn't rename the prompt.", err, promptRef(id))
		}
		var err error
		updated, err = readPrompt(tx, id)
		return err
	})
	if err != nil {
		return Prompt{}, err
	}
	return updated, nil
}

func (s *Store) SetPromptText(id int64, text string) (Prompt, error) {
	const op = "set prompt text"
	var updated Prompt
	err := s.transact(op, "Couldn't save the prompt text.", func(tx *sql.Tx) error {
		if _, err := readLivePrompt(tx, op, id); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE prompts SET text = ?, updated_at = ? WHERE id = ?`, text, s.stamp(), id); err != nil {
			return fail(op, "Couldn't save the prompt text.", err, promptRef(id))
		}
		if err := syncVariables(tx, id, text); err != nil {
			return fail(op, "Couldn't save the prompt text.", err, promptRef(id))
		}
		var err error
		updated, err = readPromptDetail(tx, id)
		return err
	})
	if err != nil {
		return Prompt{}, err
	}
	return updated, nil
}

func (s *Store) TrashPrompt(id int64) (Prompt, error) {
	const op = "trash prompt"
	var trashed Prompt
	err := s.transact(op, "Couldn't move the prompt to Trash.", func(tx *sql.Tx) error {
		if _, err := readLivePrompt(tx, op, id); err != nil {
			return err
		}
		now := s.stamp()
		if _, err := tx.Exec(`UPDATE prompts SET trashed_at = ?, updated_at = ? WHERE id = ?`, now, now, id); err != nil {
			return fail(op, "Couldn't move the prompt to Trash.", err, promptRef(id))
		}
		var err error
		trashed, err = readPrompt(tx, id)
		return err
	})
	if err != nil {
		return Prompt{}, err
	}
	return trashed, nil
}

func (s *Store) ListPrompts(categoryID int64) ([]Prompt, error) {
	const op = "list prompts"
	if _, err := readLiveCategory(s.db, op, categoryID); err != nil {
		return nil, err
	}
	rows, err := s.db.Query(`SELECT `+promptColumns+` FROM prompts p
		JOIN categories c ON c.id = p.category_id
		WHERE p.category_id = ? AND p.trashed_at IS NULL AND c.trashed_at IS NULL
		ORDER BY p.created_at, p.id`, categoryID)
	if err != nil {
		return nil, fail(op, "Couldn't load the prompts.", err)
	}
	defer func() { _ = rows.Close() }()
	prompts := []Prompt{}
	for rows.Next() {
		p, err := scanPrompt(rows)
		if err != nil {
			return nil, fail(op, "Couldn't load the prompts.", err)
		}
		prompts = append(prompts, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fail(op, "Couldn't load the prompts.", err)
	}
	return prompts, nil
}

func (s *Store) GetPrompt(id int64) (Prompt, error) {
	const op = "get prompt"
	prompt, err := readPromptDetail(s.db, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return Prompt{}, fail(op, "That prompt no longer exists.", ErrNotFound, promptRef(id))
		}
		return Prompt{}, fail(op, "Couldn't load the prompt.", err, promptRef(id))
	}
	if prompt.TrashedAt != nil {
		return Prompt{}, fail(op, "That prompt is in Trash.", ErrNotFound, promptRef(id))
	}
	category, err := readCategory(s.db, prompt.CategoryID)
	if err != nil {
		return Prompt{}, fail(op, "Couldn't load the prompt's category.", err, promptRef(id))
	}
	if category.TrashedAt != nil {
		return Prompt{}, fail(op, "That prompt's category is in Trash.", ErrCategoryInTrash, promptRef(id), categoryRef(prompt.CategoryID))
	}
	return prompt, nil
}

func readPrompt(q querier, id int64) (Prompt, error) {
	p, err := scanPrompt(q.QueryRow(`SELECT `+promptColumns+` FROM prompts p WHERE p.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Prompt{}, ErrNotFound
	}
	return p, err
}

func readPromptDetail(q querier, id int64) (Prompt, error) {
	p, err := readPrompt(q, id)
	if err != nil {
		return Prompt{}, err
	}
	p.Variables, err = readVariables(q, id)
	return p, err
}

func readLivePrompt(q querier, op string, id int64) (Prompt, error) {
	p, err := readPrompt(q, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return Prompt{}, fail(op, "That prompt no longer exists.", ErrNotFound, promptRef(id))
		}
		return Prompt{}, fail(op, "Couldn't load the prompt.", err, promptRef(id))
	}
	if p.TrashedAt != nil {
		return Prompt{}, fail(op, "That prompt is in Trash.", ErrNotFound, promptRef(id))
	}
	category, err := readCategory(q, p.CategoryID)
	if err != nil {
		return Prompt{}, fail(op, "Couldn't load the prompt's category.", err, promptRef(id))
	}
	if category.TrashedAt != nil {
		return Prompt{}, fail(op, "That prompt's category is in Trash.", ErrCategoryInTrash, promptRef(id), categoryRef(p.CategoryID))
	}
	return p, nil
}
