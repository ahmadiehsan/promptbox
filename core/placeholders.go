package core

import (
	"sort"
	"strings"
)

const (
	placeholderOpen  = "{{"
	placeholderClose = "}}"
)

func placeholderName(group string) string {
	name := strings.TrimSuffix(strings.TrimPrefix(group, placeholderOpen), placeholderClose)
	if name == "" {
		return ""
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '_', r == '-', r == '.':
		default:
			return ""
		}
	}
	return name
}

func eachPlaceholder(text string, visit func(start, end int, name string) bool) {
	for at := 0; at < len(text); {
		open := strings.Index(text[at:], placeholderOpen)
		if open < 0 {
			return
		}
		open += at
		close := strings.Index(text[open+len(placeholderOpen):], placeholderClose)
		if close < 0 {
			return
		}
		close += open + len(placeholderOpen) + len(placeholderClose)
		name := placeholderName(text[open:close])
		if name == "" {
			at = open + len(placeholderOpen)
			continue
		}
		if !visit(open, close, name) {
			return
		}
		at = close
	}
}

func ParsePlaceholders(text string) []string {
	names := []string{}
	seen := map[string]bool{}
	eachPlaceholder(text, func(_, _ int, name string) bool {
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
		return true
	})
	return names
}

func plainText(text string) string {
	var b strings.Builder
	at := 0
	eachPlaceholder(text, func(start, end int, _ string) bool {
		b.WriteString(text[at:start])
		b.WriteByte(' ')
		at = end
		return true
	})
	b.WriteString(text[at:])
	return b.String()
}

func Resolve(prompt Prompt, values map[string]string) Resolution {
	resolution := Resolution{
		Missing:   []string{},
		Unknown:   []string{},
		Invalid:   []string{},
		EmptyText: strings.TrimSpace(prompt.Text) == "",
	}
	filled := map[string]string{}
	declared := map[string]bool{}

	for _, variable := range prompt.Variables {
		declared[variable.Name] = true
		value, ok, invalid := variable.resolve(values)

		if invalid {
			resolution.Invalid = append(resolution.Invalid, variable.Name)
			continue
		}

		if !ok {
			resolution.Missing = append(resolution.Missing, variable.Name)
			continue
		}

		filled[variable.Name] = value
	}

	for name := range values {
		if !declared[name] {
			resolution.Unknown = append(resolution.Unknown, name)
		}
	}

	sort.Strings(resolution.Unknown)

	var b strings.Builder
	at := 0
	eachPlaceholder(prompt.Text, func(start, end int, name string) bool {
		b.WriteString(prompt.Text[at:start])
		b.WriteString(filled[name])
		at = end
		return true
	})
	b.WriteString(prompt.Text[at:])
	resolution.Text = b.String()
	return resolution
}
