package core

import (
	"database/sql"
	"strings"
)

func variableRef(id int64) RecordRef { return RecordRef{Type: TypeVariable, ID: id} }

func readVariables(q querier, promptID int64) ([]Variable, error) {
	rows, err := q.Query(`SELECT id, prompt_id, name, kind, default_value, position
		FROM prompt_variables WHERE prompt_id = ? ORDER BY position, id`, promptID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	variables := []Variable{}
	byID := map[int64]int{}
	for rows.Next() {
		var (
			v         Variable
			kind      string
			defaultAt sql.NullString
		)
		if err := rows.Scan(&v.ID, &v.PromptID, &v.Name, &kind, &defaultAt, &v.Position); err != nil {
			return nil, err
		}
		v.Kind = VariableKind(kind)
		if defaultAt.Valid {
			v.Default = defaultAt.String
		}
		byID[v.ID] = len(variables)
		variables = append(variables, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(variables) == 0 {
		return variables, nil
	}

	optionRows, err := q.Query(`SELECT o.variable_id, o.value
		FROM prompt_variable_options o
		JOIN prompt_variables v ON v.id = o.variable_id
		WHERE v.prompt_id = ? ORDER BY o.variable_id, o.position, o.id`, promptID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = optionRows.Close() }()
	for optionRows.Next() {
		var (
			variableID int64
			value      string
		)
		if err := optionRows.Scan(&variableID, &value); err != nil {
			return nil, err
		}
		if at, ok := byID[variableID]; ok {
			variables[at].Options = append(variables[at].Options, value)
		}
	}
	if err := optionRows.Err(); err != nil {
		return nil, err
	}
	return variables, nil
}

func syncVariables(tx *sql.Tx, promptID int64, text string) error {
	names := ParsePlaceholders(text)
	existing := map[string]int64{}
	rows, err := tx.Query(`SELECT id, name FROM prompt_variables WHERE prompt_id = ?`, promptID)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var (
			id   int64
			name string
		)
		if err := rows.Scan(&id, &name); err != nil {
			return err
		}
		existing[name] = id
	}
	if err := rows.Err(); err != nil {
		return err
	}

	keep := map[string]bool{}
	for _, name := range names {
		keep[name] = true
	}
	for name, id := range existing {
		if keep[name] {
			continue
		}
		if _, err := tx.Exec(`DELETE FROM prompt_variables WHERE id = ?`, id); err != nil {
			return err
		}
	}
	for position, name := range names {
		if id, ok := existing[name]; ok {
			if _, err := tx.Exec(`UPDATE prompt_variables SET position = ? WHERE id = ?`, position, id); err != nil {
				return err
			}
			continue
		}
		if _, err := tx.Exec(`INSERT INTO prompt_variables (prompt_id, name, kind, position) VALUES (?, ?, 'text', ?)`,
			promptID, name, position); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) SetVariableKind(promptID int64, name string, kind VariableKind) (Prompt, error) {
	const op = "set variable kind"
	if !kind.Valid() {
		return Prompt{}, fail(op, "That is not a variable kind.", ErrInvalidKind, promptRef(promptID))
	}
	return s.updateVariable(op, "Couldn't save the variable kind.", promptID, name, func(tx *sql.Tx, variable Variable) error {
		if kind == variable.Kind {
			return nil
		}
		if _, err := tx.Exec(`UPDATE prompt_variables SET kind = ?, default_value = NULL WHERE id = ?`,
			string(kind), variable.ID); err != nil {
			return err
		}
		if kind != VariableChoice {
			if _, err := tx.Exec(`DELETE FROM prompt_variable_options WHERE variable_id = ?`, variable.ID); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) SetVariableDefault(promptID int64, name, value string) (Prompt, error) {
	const op = "set variable default"
	value = strings.TrimSpace(value)
	return s.updateVariable(op, "Couldn't save the variable default.", promptID, name, func(tx *sql.Tx, variable Variable) error {
		switch variable.Kind {
		case VariableBoolean:
			if value != "" && value != "true" && value != "false" {
				return fail(op, "A boolean default is on or off.", ErrInvalidDefault, variableRef(variable.ID))
			}
		case VariableChoice:
			if value != "" && !contains(variable.Options, value) {
				return fail(op, "A choice default must be one of its options.", ErrInvalidDefault, variableRef(variable.ID))
			}
		}
		_, err := tx.Exec(`UPDATE prompt_variables SET default_value = ? WHERE id = ?`, nullText(value), variable.ID)
		return err
	})
}

func (s *Store) SetVariableOptions(promptID int64, name string, options []string) (Prompt, error) {
	const op = "set variable options"
	cleaned := []string{}
	for _, option := range options {
		option = strings.TrimSpace(option)
		if option == "" || contains(cleaned, option) {
			continue
		}
		cleaned = append(cleaned, option)
	}
	return s.updateVariable(op, "Couldn't save the variable options.", promptID, name, func(tx *sql.Tx, variable Variable) error {
		if variable.Kind != VariableChoice {
			return fail(op, "Only a choice has options.", ErrInvalidKind, variableRef(variable.ID))
		}
		if len(cleaned) == 0 && len(variable.Options) > 0 {
			return nil
		}
		if _, err := tx.Exec(`DELETE FROM prompt_variable_options WHERE variable_id = ?`, variable.ID); err != nil {
			return err
		}
		for position, option := range cleaned {
			if _, err := tx.Exec(`INSERT INTO prompt_variable_options (variable_id, value, position) VALUES (?, ?, ?)`,
				variable.ID, option, position); err != nil {
				return err
			}
		}
		if variable.Default != "" && !contains(cleaned, variable.Default) {
			if _, err := tx.Exec(`UPDATE prompt_variables SET default_value = NULL WHERE id = ?`, variable.ID); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) updateVariable(op, message string, promptID int64, name string, change func(*sql.Tx, Variable) error) (Prompt, error) {
	var updated Prompt
	err := s.transact(op, message, func(tx *sql.Tx) error {
		if _, err := readLivePrompt(tx, op, promptID); err != nil {
			return err
		}
		variables, err := readVariables(tx, promptID)
		if err != nil {
			return fail(op, message, err, promptRef(promptID))
		}
		variable, ok := variableNamed(variables, name)
		if !ok {
			return fail(op, "That variable is not in the prompt text.", ErrUnknownVariable, promptRef(promptID))
		}
		if err := change(tx, variable); err != nil {
			if _, ok := err.(*Error); ok {
				return err
			}
			return fail(op, message, err, variableRef(variable.ID))
		}
		if _, err := tx.Exec(`UPDATE prompts SET updated_at = ? WHERE id = ?`, s.stamp(), promptID); err != nil {
			return fail(op, message, err, promptRef(promptID))
		}
		updated, err = readPromptDetail(tx, promptID)
		return err
	})
	if err != nil {
		return Prompt{}, err
	}
	return updated, nil
}

func variableNamed(variables []Variable, name string) (Variable, bool) {
	for _, variable := range variables {
		if variable.Name == name {
			return variable, true
		}
	}
	return Variable{}, false
}

func nullText(value string) any {
	if value == "" {
		return nil
	}
	return value
}
