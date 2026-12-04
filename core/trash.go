package core

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const TrashLifetime = 30 * 24 * time.Hour

type TrashItem struct {
	Type            RecordType `json:"type"`
	ID              int64      `json:"id"`
	Label           string     `json:"label"`
	CategoryName    string     `json:"category_name,omitempty"`
	CategoryInTrash bool       `json:"category_in_trash,omitempty"`
	TrashedAt       time.Time  `json:"trashed_at"`
	Restorable      bool       `json:"restorable"`
	Blocked         string     `json:"blocked,omitempty"`
}

func (i TrashItem) Ref() RecordRef { return RecordRef{Type: i.Type, ID: i.ID} }

const trashQuery = `
	SELECT * FROM (
		SELECT 'category' AS type, c.id AS id, c.name AS label, '' AS category_name,
			0 AS category_in_trash, c.trashed_at AS trashed_at,
			EXISTS(SELECT 1 FROM categories o WHERE o.trashed_at IS NULL AND o.id <> c.id AND o.name = c.name COLLATE NOCASE) AS name_held
		FROM categories c WHERE c.trashed_at IS NOT NULL
		UNION ALL
		SELECT 'prompt', p.id, p.title, c.name, c.trashed_at IS NOT NULL, p.trashed_at, 0
		FROM prompts p JOIN categories c ON c.id = p.category_id WHERE p.trashed_at IS NOT NULL
	)
	ORDER BY julianday(trashed_at) DESC, id DESC`

func readTrash(q querier, op string) ([]TrashItem, error) {
	rows, err := q.Query(trashQuery)
	if err != nil {
		return nil, fail(op, "Couldn't load Trash.", err)
	}
	defer func() { _ = rows.Close() }()
	items := []TrashItem{}
	for rows.Next() {
		var (
			item       TrashItem
			recordType string
			trashedAt  string
			nameHeld   bool
		)
		if err := rows.Scan(&recordType, &item.ID, &item.Label, &item.CategoryName,
			&item.CategoryInTrash, &trashedAt, &nameHeld); err != nil {
			return nil, fail(op, "Couldn't load Trash.", err)
		}
		item.Type = RecordType(recordType)
		item.TrashedAt = parseTime(trashedAt)
		item.Restorable = true
		switch {
		case item.CategoryInTrash:
			item.Restorable = false
			item.Blocked = "The category of this prompt is in Trash."
		case item.Type == TypeCategory && nameHeld:
			item.Restorable = false
			item.Blocked = "Another category holds this name."
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fail(op, "Couldn't load Trash.", err)
	}
	return items, nil
}

func (s *Store) ListTrash() ([]TrashItem, error) {
	return readTrash(s.db, "list trash")
}

func (s *Store) TrashCount() (int, error) {
	const op = "count trash"
	var count int
	err := s.db.QueryRow(`SELECT
		(SELECT COUNT(*) FROM categories WHERE trashed_at IS NOT NULL) +
		(SELECT COUNT(*) FROM prompts WHERE trashed_at IS NOT NULL)`).Scan(&count)
	if err != nil {
		return 0, fail(op, "Couldn't count the items in Trash.", err)
	}
	return count, nil
}

func (s *Store) Restore(items []RecordRef) error {
	const op = "restore"
	if len(items) == 0 {
		return fail(op, "Nothing is selected.", ErrNotFound)
	}
	return s.transact(op, "Couldn't restore the selection.", func(tx *sql.Tx) error {
		if err := checkRestorable(tx, op, items); err != nil {
			return err
		}
		now := s.stamp()
		for _, item := range items {
			table, err := trashTable(op, item)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(`UPDATE `+table+` SET trashed_at = NULL, updated_at = ? WHERE id = ?`, now, item.ID); err != nil {
				return fail(op, "Couldn't restore the selection.", err, item)
			}
		}
		return nil
	})
}

func (s *Store) PermanentlyDelete(items []RecordRef) error {
	const op = "permanently delete"
	if len(items) == 0 {
		return fail(op, "Nothing is selected.", ErrNotFound)
	}
	return s.transact(op, "Couldn't delete the selection.", func(tx *sql.Tx) error {
		for _, item := range items {
			table, err := trashTable(op, item)
			if err != nil {
				return err
			}
			res, err := tx.Exec(`DELETE FROM `+table+` WHERE id = ? AND trashed_at IS NOT NULL`, item.ID)
			if err != nil {
				return fail(op, "Couldn't delete the selection.", err, item)
			}
			affected, err := res.RowsAffected()
			if err != nil {
				return fail(op, "Couldn't delete the selection.", err, item)
			}
			if affected == 0 {
				var remaining int
				if err := tx.QueryRow(`SELECT COUNT(*) FROM `+table+` WHERE id = ?`, item.ID).Scan(&remaining); err != nil {
					return fail(op, "Couldn't delete the selection.", err, item)
				}
				if remaining > 0 {
					return fail(op, "That item is not in Trash.", ErrNotInTrash, item)
				}
			}
		}
		return nil
	})
}

func (s *Store) EmptyTrash() error {
	const op = "empty trash"
	return s.transact(op, "Couldn't empty Trash.", func(tx *sql.Tx) error {
		for _, table := range []string{"prompts", "categories"} {
			if _, err := tx.Exec(`DELETE FROM ` + table + ` WHERE trashed_at IS NOT NULL`); err != nil {
				return fail(op, "Couldn't empty Trash.", err)
			}
		}
		return nil
	})
}

func (s *Store) CleanupTrash(lifetime time.Duration) (int, error) {
	const op = "clean up trash"
	cutoff := s.now().Add(-lifetime).Format(time.RFC3339Nano)
	removed := 0
	err := s.transact(op, "Couldn't clean up Trash.", func(tx *sql.Tx) error {
		for _, table := range []string{"prompts", "categories"} {
			res, err := tx.Exec(`DELETE FROM `+table+` WHERE trashed_at IS NOT NULL AND trashed_at < ?`, cutoff)
			if err != nil {
				return fail(op, "Couldn't clean up Trash.", err)
			}
			affected, err := res.RowsAffected()
			if err != nil {
				return fail(op, "Couldn't clean up Trash.", err)
			}
			removed += int(affected)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return removed, nil
}

func checkRestorable(tx *sql.Tx, op string, items []RecordRef) error {
	trash, err := readTrash(tx, op)
	if err != nil {
		return err
	}
	byRef := map[RecordRef]TrashItem{}
	for _, item := range trash {
		byRef[item.Ref()] = item
	}
	for _, item := range items {
		found, ok := byRef[item]
		if !ok {
			return fail(op, "That item is not in Trash.", ErrNotInTrash, item)
		}
		if found.Restorable {
			continue
		}
		if found.CategoryInTrash {
			return fail(op, found.Blocked, ErrCategoryInTrash, item)
		}
		return fail(op, found.Blocked, ErrNameTaken, item)
	}
	return nil
}

func trashTable(op string, item RecordRef) (string, error) {
	switch item.Type {
	case TypeCategory:
		return "categories", nil
	case TypePrompt:
		return "prompts", nil
	}
	return "", fail(op, "Only categories and prompts are in Trash.",
		fmt.Errorf("%w: %s", errors.ErrUnsupported, item.Type), item)
}
