package core

import (
	"database/sql"
	"errors"
	"strings"
)

const categoryColumns = `c.id, c.name, c.created_at, c.updated_at, c.trashed_at,
	(SELECT COUNT(*) FROM prompts p WHERE p.category_id = c.id AND p.trashed_at IS NULL)`

func scanCategory(row scanner) (Category, error) {
	var (
		c         Category
		created   string
		updated   string
		trashedAt sql.NullString
	)
	if err := row.Scan(&c.ID, &c.Name, &created, &updated, &trashedAt, &c.PromptCount); err != nil {
		return Category{}, err
	}
	c.CreatedAt = parseTime(created)
	c.UpdatedAt = parseTime(updated)
	c.TrashedAt = optionalTime(trashedAt)
	return c, nil
}

func categoryRef(id int64) RecordRef { return RecordRef{Type: TypeCategory, ID: id} }

func (s *Store) CreateCategory(name string) (Category, error) {
	const op = "create category"
	name = strings.TrimSpace(name)
	if name == "" {
		return Category{}, fail(op, "A category needs a name.", ErrEmptyName)
	}
	var created Category
	err := s.transact(op, "Couldn't create the category.", func(tx *sql.Tx) error {
		taken, err := liveNameTaken(tx, name, 0)
		if err != nil {
			return fail(op, "Couldn't create the category.", err)
		}
		if taken {
			return fail(op, "A category with that name already exists.", ErrNameTaken)
		}
		now := s.stamp()
		res, err := tx.Exec(`INSERT INTO categories (name, created_at, updated_at) VALUES (?, ?, ?)`, name, now, now)
		if err != nil {
			return fail(op, "Couldn't create the category.", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fail(op, "Couldn't create the category.", err)
		}
		created, err = readCategory(tx, id)
		return err
	})
	if err != nil {
		return Category{}, err
	}
	return created, nil
}

func (s *Store) SetCategoryName(id int64, name string) (Category, error) {
	const op = "rename category"
	name = strings.TrimSpace(name)
	if name == "" {
		return Category{}, fail(op, "A category needs a name.", ErrEmptyName, categoryRef(id))
	}
	var renamed Category
	err := s.transact(op, "Couldn't rename the category.", func(tx *sql.Tx) error {
		if _, err := readLiveCategory(tx, op, id); err != nil {
			return err
		}
		taken, err := liveNameTaken(tx, name, id)
		if err != nil {
			return fail(op, "Couldn't rename the category.", err, categoryRef(id))
		}
		if taken {
			return fail(op, "A category with that name already exists.", ErrNameTaken, categoryRef(id))
		}
		if _, err := tx.Exec(`UPDATE categories SET name = ?, updated_at = ? WHERE id = ?`, name, s.stamp(), id); err != nil {
			return fail(op, "Couldn't rename the category.", err, categoryRef(id))
		}
		renamed, err = readCategory(tx, id)
		return err
	})
	if err != nil {
		return Category{}, err
	}
	return renamed, nil
}

func (s *Store) TrashCategory(id int64) (Category, error) {
	const op = "trash category"
	var trashed Category
	err := s.transact(op, "Couldn't move the category to Trash.", func(tx *sql.Tx) error {
		if _, err := readLiveCategory(tx, op, id); err != nil {
			return err
		}
		now := s.stamp()
		if _, err := tx.Exec(`UPDATE categories SET trashed_at = ?, updated_at = ? WHERE id = ?`, now, now, id); err != nil {
			return fail(op, "Couldn't move the category to Trash.", err, categoryRef(id))
		}
		var err error
		trashed, err = readCategory(tx, id)
		return err
	})
	if err != nil {
		return Category{}, err
	}
	return trashed, nil
}

func (s *Store) ListCategories() ([]Category, error) {
	const op = "list categories"
	rows, err := s.db.Query(`SELECT ` + categoryColumns + ` FROM categories c
		WHERE c.trashed_at IS NULL ORDER BY c.name COLLATE NOCASE, c.id`)
	if err != nil {
		return nil, fail(op, "Couldn't load the categories.", err)
	}
	defer func() { _ = rows.Close() }()
	categories := []Category{}
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, fail(op, "Couldn't load the categories.", err)
		}
		categories = append(categories, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fail(op, "Couldn't load the categories.", err)
	}
	return categories, nil
}

func (s *Store) GetCategory(id int64) (Category, error) {
	const op = "get category"
	c, err := readCategory(s.db, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return Category{}, fail(op, "That category no longer exists.", ErrNotFound, categoryRef(id))
		}
		return Category{}, fail(op, "Couldn't load the category.", err, categoryRef(id))
	}
	return c, nil
}

func (s *Store) GetCategoryByName(name string) (Category, error) {
	const op = "get category by name"
	category, err := scanCategory(s.db.QueryRow(`SELECT `+categoryColumns+` FROM categories c
		WHERE c.trashed_at IS NULL AND c.name = ? COLLATE NOCASE
		ORDER BY c.id LIMIT 1`, name))
	if errors.Is(err, sql.ErrNoRows) {
		return Category{}, fail(op, "No category has that name.", ErrNotFound)
	}
	if err != nil {
		return Category{}, fail(op, "Couldn't load the category.", err)
	}
	return category, nil
}

func liveNameTaken(q querier, name string, exclude int64) (bool, error) {
	var count int
	err := q.QueryRow(`SELECT COUNT(*) FROM categories
		WHERE trashed_at IS NULL AND id <> ? AND name = ? COLLATE NOCASE`, exclude, name).Scan(&count)
	return count > 0, err
}

func readCategory(q querier, id int64) (Category, error) {
	c, err := scanCategory(q.QueryRow(`SELECT `+categoryColumns+` FROM categories c WHERE c.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Category{}, ErrNotFound
	}
	return c, err
}

func readLiveCategory(q querier, op string, id int64) (Category, error) {
	c, err := readCategory(q, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return Category{}, fail(op, "That category no longer exists.", ErrNotFound, categoryRef(id))
		}
		return Category{}, fail(op, "Couldn't load the category.", err, categoryRef(id))
	}
	if c.TrashedAt != nil {
		return Category{}, fail(op, "That category is in Trash.", ErrCategoryInTrash, categoryRef(id))
	}
	return c, nil
}
