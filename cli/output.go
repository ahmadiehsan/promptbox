package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"promptbox/core"
)

type categoryOutput struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Prompts int    `json:"prompts"`
}

type promptOutput struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

type variableOutput struct {
	Name    string   `json:"name"`
	Kind    string   `json:"kind"`
	Default string   `json:"default,omitempty"`
	Options []string `json:"options,omitempty"`
}

type promptDetailOutput struct {
	ID        int64            `json:"id"`
	Category  string           `json:"category"`
	Title     string           `json:"title"`
	Text      string           `json:"text"`
	Variables []variableOutput `json:"variables"`
}

type searchOutput struct {
	PromptID     int64  `json:"prompt_id"`
	Title        string `json:"title"`
	Category     string `json:"category"`
	CategoryID   int64  `json:"category_id"`
	MatchedField string `json:"matched_field"`
	MatchedValue string `json:"matched_value"`
}

func writeJSON(w io.Writer, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}

	_, err = w.Write(append(data, '\n'))
	return err
}

func writeRow(w io.Writer, fields ...string) error {
	_, err := io.WriteString(w, strings.TrimRight(strings.Join(fields, "\t"), "\t")+"\n")
	return err
}

func writeCategoryList(w io.Writer, categories []core.Category, asJSON bool) error {
	if asJSON {
		rows := make([]categoryOutput, 0, len(categories))
		for _, category := range categories {
			rows = append(rows, categoryOutputOf(category))
		}
		return writeJSON(w, rows)
	}

	if err := writeRow(w, "ID", "NAME", "PROMPTS"); err != nil {
		return err
	}

	for _, category := range categories {
		row := categoryOutputOf(category)
		if err := writeRow(w, strconv.FormatInt(row.ID, 10), row.Name, strconv.Itoa(row.Prompts)); err != nil {
			return err
		}
	}

	return nil
}

func categoryOutputOf(category core.Category) categoryOutput {
	return categoryOutput{ID: category.ID, Name: category.Name, Prompts: category.PromptCount}
}

func writePromptList(w io.Writer, prompts []core.Prompt, asJSON bool) error {
	if asJSON {
		rows := make([]promptOutput, 0, len(prompts))
		for _, prompt := range prompts {
			rows = append(rows, promptOutput{ID: prompt.ID, Title: prompt.Title})
		}
		return writeJSON(w, rows)
	}

	if err := writeRow(w, "ID", "TITLE"); err != nil {
		return err
	}

	for _, prompt := range prompts {
		if err := writeRow(w, strconv.FormatInt(prompt.ID, 10), prompt.Title); err != nil {
			return err
		}
	}

	return nil
}

func writePromptDetail(w io.Writer, prompt core.Prompt, categoryName string, asJSON bool) error {
	if asJSON {
		detail := promptDetailOutput{
			ID:        prompt.ID,
			Category:  categoryName,
			Title:     prompt.Title,
			Text:      prompt.Text,
			Variables: []variableOutput{},
		}
		for _, variable := range prompt.Variables {
			detail.Variables = append(detail.Variables, variableOutput{
				Name:    variable.Name,
				Kind:    string(variable.Kind),
				Default: variable.Default,
				Options: variable.Options,
			})
		}
		return writeJSON(w, detail)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "id: %d\n", prompt.ID)
	fmt.Fprintf(&b, "category: %s\n", categoryName)
	fmt.Fprintf(&b, "title: %s\n", prompt.Title)

	if len(prompt.Variables) > 0 {
		b.WriteString("variables:\n")

		for _, variable := range prompt.Variables {
			details := string(variable.Kind)
			if variable.Default != "" {
				details += ", default " + variable.Default
			}
			if len(variable.Options) > 0 {
				details += ", options " + strings.Join(variable.Options, ", ")
			}
			fmt.Fprintf(&b, "  %s (%s)\n", variable.Name, details)
		}
	}

	b.WriteString("\n")
	b.WriteString(prompt.Text)
	if prompt.Text != "" && !strings.HasSuffix(prompt.Text, "\n") {
		b.WriteString("\n")
	}

	_, err := io.WriteString(w, b.String())
	return err
}

func writeTrashList(w io.Writer, items []core.TrashItem, asJSON bool) error {
	if asJSON {
		return writeJSON(w, items)
	}

	if err := writeRow(w, "ID", "TYPE", "LABEL", "CATEGORY", "NOTE"); err != nil {
		return err
	}

	for _, item := range items {
		note := ""
		if !item.Restorable {
			note = item.Blocked
		}
		if err := writeRow(w, strconv.FormatInt(item.ID, 10), string(item.Type),
			item.Label, item.CategoryName, note); err != nil {
			return err
		}
	}

	return nil
}

func writeSearchResults(w io.Writer, results []core.SearchResult, asJSON bool) error {
	if asJSON {
		rows := make([]searchOutput, 0, len(results))
		for _, result := range results {
			rows = append(rows, searchOutput{
				PromptID:     result.Prompt.ID,
				Title:        result.Prompt.Title,
				Category:     result.Category.Name,
				CategoryID:   result.Category.ID,
				MatchedField: string(result.Field),
				MatchedValue: result.Value,
			})
		}
		return writeJSON(w, rows)
	}

	if err := writeRow(w, "ID", "CATEGORY", "TITLE", "FIELD"); err != nil {
		return err
	}

	for _, result := range results {
		if err := writeRow(w, strconv.FormatInt(result.Prompt.ID, 10), result.Category.Name,
			result.Prompt.Title, string(result.Field)); err != nil {
			return err
		}
	}

	return nil
}
