package core

import "time"

type Category struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	PromptCount int        `json:"prompt_count"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	TrashedAt   *time.Time `json:"trashed_at,omitempty"`
}

type VariableKind string

const (
	VariableText    VariableKind = "text"
	VariableBoolean VariableKind = "boolean"
	VariableChoice  VariableKind = "choice"
)

func (k VariableKind) Valid() bool {
	return k == VariableText || k == VariableBoolean || k == VariableChoice
}

func (k VariableKind) Label() string {
	switch k {
	case VariableBoolean:
		return "Boolean"
	case VariableChoice:
		return "Choice"
	}
	return "Text"
}

type Variable struct {
	ID       int64        `json:"id"`
	PromptID int64        `json:"prompt_id"`
	Name     string       `json:"name"`
	Kind     VariableKind `json:"kind"`
	Default  string       `json:"default"`
	Options  []string     `json:"options,omitempty"`
	Position int          `json:"position"`
}

func (v Variable) resolve(values map[string]string) (value string, ok bool, invalid bool) {
	supplied, given := values[v.Name]
	if !given {
		supplied = v.Default
	}

	switch v.Kind {
	case VariableBoolean:
		if given {
			if supplied != "true" && supplied != "false" {
				return "", false, true
			}

			return supplied, true, false
		}

		if supplied != "true" {
			supplied = "false"
		}

		return supplied, true, false
	case VariableChoice:
		switch {
		case supplied == "":
			return "", false, false
		case contains(v.Options, supplied):
			return supplied, true, false
		case given:
			return "", false, true
		}

		return "", false, false
	}

	return supplied, supplied != "", false
}

type Prompt struct {
	ID         int64      `json:"id"`
	CategoryID int64      `json:"category_id"`
	Title      string     `json:"title"`
	Text       string     `json:"text"`
	Variables  []Variable `json:"variables,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	TrashedAt  *time.Time `json:"trashed_at,omitempty"`
}

type Resolution struct {
	Text      string
	Missing   []string
	Unknown   []string
	Invalid   []string
	EmptyText bool
}

func (r Resolution) Ready() bool {
	return !r.EmptyText && len(r.Missing) == 0 && len(r.Unknown) == 0 && len(r.Invalid) == 0
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
