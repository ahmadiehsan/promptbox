package cli

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"promptbox/core"
)

func findCategory(store *core.Store, name string) (core.Category, error) {
	category, err := store.GetCategoryByName(name)
	if err != nil {
		if errors.Is(err, core.ErrNotFound) {
			return core.Category{}, fmt.Errorf("no category named %q", name)
		}
		return core.Category{}, err
	}

	return category, nil
}

func findPrompt(store *core.Store, address []string) (core.Prompt, error) {
	switch len(address) {
	case 1:
		return promptByID(store, address[0])
	case 2:
		return promptByTitle(store, address[0], address[1])
	}

	return core.Prompt{}, usageFailure("a prompt needs a category and a title, or an ID")
}

func promptByID(store *core.Store, argument string) (core.Prompt, error) {
	id, ok := parseID(argument)
	if !ok {
		return core.Prompt{}, usageFailure(fmt.Sprintf("%q is not a prompt ID; give a category and a title", argument))
	}

	prompt, err := store.GetPrompt(id)
	if err != nil {
		if errors.Is(err, core.ErrNotFound) {
			return core.Prompt{}, fmt.Errorf("no prompt with ID %d", id)
		}
		return core.Prompt{}, err
	}

	return prompt, nil
}

func promptByTitle(store *core.Store, categoryName, title string) (core.Prompt, error) {
	category, err := findCategory(store, categoryName)
	if err != nil {
		return core.Prompt{}, err
	}

	prompts, err := store.ListPrompts(category.ID)
	if err != nil {
		return core.Prompt{}, err
	}

	matches := []core.Prompt{}
	for _, prompt := range prompts {
		if prompt.Title == title {
			matches = append(matches, prompt)
		}
	}

	switch len(matches) {
	case 0:
		return core.Prompt{}, fmt.Errorf("no prompt titled %q in category %q", title, category.Name)
	case 1:
		return store.GetPrompt(matches[0].ID)
	}

	ids := make([]string, len(matches))
	for at, match := range matches {
		ids[at] = strconv.FormatInt(match.ID, 10)
	}

	return core.Prompt{}, fmt.Errorf("%d prompts are titled %q in category %q: %s",
		len(matches), title, category.Name, strings.Join(ids, ", "))
}

func parseID(argument string) (int64, bool) {
	if argument == "" {
		return 0, false
	}

	for _, digit := range argument {
		if digit < '0' || digit > '9' {
			return 0, false
		}
	}

	id, err := strconv.ParseInt(argument, 10, 64)
	if err != nil {
		return 0, false
	}

	return id, true
}

const handleShape = `"category:9" or "prompt:4"`

type trashHandle struct {
	recordType core.RecordType
	id         int64
	argument   string
}

func parseHandles(args []string) ([]trashHandle, error) {
	if len(args) == 0 {
		return nil, usageFailure("at least one Trash handle is needed, as " + handleShape)
	}

	handles := make([]trashHandle, 0, len(args))
	for _, arg := range args {
		typeText, idText, found := strings.Cut(arg, ":")
		if !found {
			return nil, usageFailure(fmt.Sprintf("%q is not a Trash handle; write it as %s", arg, handleShape))
		}

		var recordType core.RecordType
		switch typeText {
		case string(core.TypeCategory):
			recordType = core.TypeCategory
		case string(core.TypePrompt):
			recordType = core.TypePrompt
		default:
			return nil, usageFailure(fmt.Sprintf("%q has an unknown type; write it as %s", arg, handleShape))
		}

		id, ok := parseID(idText)
		if !ok {
			return nil, usageFailure(fmt.Sprintf("%q has a non-numeric ID; write it as %s", arg, handleShape))
		}

		handles = append(handles, trashHandle{recordType: recordType, id: id, argument: arg})
	}

	return handles, nil
}

func trashRefs(items []core.TrashItem, handles []trashHandle) ([]core.RecordRef, error) {
	refs := make([]core.RecordRef, 0, len(handles))
	for _, handle := range handles {
		matched := false

		for _, item := range items {
			if item.Type == handle.recordType && item.ID == handle.id {
				refs = append(refs, item.Ref())
				matched = true
				break
			}
		}

		if !matched {
			return nil, fmt.Errorf("no Trash item with handle %q", handle.argument)
		}
	}

	return refs, nil
}
