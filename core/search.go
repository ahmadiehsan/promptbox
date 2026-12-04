package core

import (
	"database/sql"
	"sort"
	"strings"
)

type MatchField string

const (
	MatchTitle    MatchField = "title"
	MatchCategory MatchField = "category"
	MatchText     MatchField = "text"
	MatchVariable MatchField = "variable"
)

const SearchLimit = 20

type SearchResult struct {
	Prompt   Prompt     `json:"prompt"`
	Category Category   `json:"category"`
	Field    MatchField `json:"matched_field"`
	MatchID  int64      `json:"matched_record_id,omitempty"`
	Value    string     `json:"matched_value"`
	Score    int        `json:"-"`
}

var fieldWeight = map[MatchField]int{
	MatchTitle:    400,
	MatchCategory: 300,
	MatchText:     200,
	MatchVariable: 100,
}

func (s *Store) Search(query string) ([]SearchResult, error) {
	const op = "search"
	query = strings.TrimSpace(query)
	if query == "" {
		return []SearchResult{}, nil
	}
	needle := strings.ToLower(query)

	rows, err := s.db.Query(`SELECT ` + promptColumns + `, c.id, c.name
		FROM prompts p JOIN categories c ON c.id = p.category_id
		WHERE p.trashed_at IS NULL AND c.trashed_at IS NULL
		ORDER BY p.created_at, p.id`)
	if err != nil {
		return nil, fail(op, "Couldn't run the search.", err)
	}
	defer func() { _ = rows.Close() }()

	type candidate struct {
		prompt   Prompt
		category Category
	}
	candidates := []candidate{}
	index := map[int64]int{}
	for rows.Next() {
		var (
			p         Prompt
			created   string
			updated   string
			trashedAt sql.NullString
			category  Category
		)
		if err := rows.Scan(&p.ID, &p.CategoryID, &p.Title, &p.Text, &created, &updated,
			&trashedAt, &category.ID, &category.Name); err != nil {
			return nil, fail(op, "Couldn't run the search.", err)
		}
		p.CreatedAt = parseTime(created)
		p.UpdatedAt = parseTime(updated)
		p.TrashedAt = optionalTime(trashedAt)
		index[p.ID] = len(candidates)
		candidates = append(candidates, candidate{prompt: p, category: category})
	}
	if err := rows.Err(); err != nil {
		return nil, fail(op, "Couldn't run the search.", err)
	}

	variableRows, err := s.db.Query(`SELECT v.id, v.prompt_id, v.name
		FROM prompt_variables v
		JOIN prompts p ON p.id = v.prompt_id
		JOIN categories c ON c.id = p.category_id
		WHERE p.trashed_at IS NULL AND c.trashed_at IS NULL`)
	if err != nil {
		return nil, fail(op, "Couldn't run the search.", err)
	}
	defer func() { _ = variableRows.Close() }()
	type variableName struct {
		id   int64
		name string
	}
	variables := map[int64][]variableName{}
	for variableRows.Next() {
		var (
			id       int64
			promptID int64
			name     string
		)
		if err := variableRows.Scan(&id, &promptID, &name); err != nil {
			return nil, fail(op, "Couldn't run the search.", err)
		}
		variables[promptID] = append(variables[promptID], variableName{id: id, name: name})
	}
	if err := variableRows.Err(); err != nil {
		return nil, fail(op, "Couldn't run the search.", err)
	}

	results := []SearchResult{}
	for _, item := range candidates {
		text := plainText(item.prompt.Text)
		best := SearchResult{}
		consider := func(field MatchField, value string, matchID int64) {
			if value == "" || !strings.Contains(strings.ToLower(value), needle) {
				return
			}
			score := fieldWeight[field] + strength(value, query)
			if best.Field != "" && score <= best.Score {
				return
			}
			best = SearchResult{
				Prompt:   item.prompt,
				Category: item.category,
				Field:    field,
				MatchID:  matchID,
				Value:    value,
				Score:    score,
			}
		}
		consider(MatchTitle, item.prompt.Title, 0)
		consider(MatchCategory, item.category.Name, 0)
		consider(MatchText, text, 0)
		for _, variable := range variables[item.prompt.ID] {
			consider(MatchVariable, variable.name, variable.id)
		}
		if best.Field != "" {
			results = append(results, best)
		}
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Score != results[j].Score {
			return results[i].Score > results[j].Score
		}
		a, b := strings.ToLower(results[i].Prompt.Title), strings.ToLower(results[j].Prompt.Title)
		if a != b {
			return a < b
		}
		return results[i].Prompt.ID < results[j].Prompt.ID
	})
	if len(results) > SearchLimit {
		results = results[:SearchLimit]
	}
	return results, nil
}

func strength(value, query string) int {
	value, query = strings.ToLower(value), strings.ToLower(query)
	switch {
	case value == query:
		return 30
	case strings.HasPrefix(value, query):
		return 20
	case wordBoundaryMatch(value, query):
		return 10
	}
	return 0
}

func wordBoundaryMatch(value, query string) bool {
	for offset := 0; ; {
		index := strings.Index(value[offset:], query)
		if index < 0 {
			return false
		}
		at := offset + index
		if at == 0 || !isWordByte(value[at-1]) {
			return true
		}
		offset = at + 1
	}
}

func isWordByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= '0' && b <= '9'
}
