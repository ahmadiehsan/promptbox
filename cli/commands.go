package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"promptbox/core"
)

var stdin io.Reader = os.Stdin

func categoryCommand(store *core.Store, args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return &commandLineError{usage: categoryUsage}
	}
	verb, rest := args[0], args[1:]

	switch verb {
	case "list":
		return categoryList(store, rest, stdout)
	case "create":
		return categoryCreate(store, rest)
	case "rename":
		return categoryRename(store, rest)
	case "trash":
		return categoryTrash(store, rest)
	}

	return unknownVerb("category", verb, categoryUsage)
}

func categoryList(store *core.Store, args []string, stdout io.Writer) error {
	parsed, err := parseArguments(args, nil, map[string]bool{"json": true})
	if err != nil {
		return err
	}
	if len(parsed.positionals) != 0 {
		return usageFailure("category list takes no arguments")
	}

	categories, err := store.ListCategories()
	if err != nil {
		return err
	}

	return writeCategoryList(stdout, categories, parsed.given("json"))
}

func categoryCreate(store *core.Store, args []string) error {
	parsed, err := parseArguments(args, nil, nil)
	if err != nil {
		return err
	}
	if len(parsed.positionals) != 1 {
		return usageFailure("category create needs a name")
	}

	_, err = store.CreateCategory(parsed.positionals[0])
	return err
}

func categoryRename(store *core.Store, args []string) error {
	parsed, err := parseArguments(args, nil, nil)
	if err != nil {
		return err
	}
	if len(parsed.positionals) != 2 {
		return usageFailure("category rename needs a name and the new name")
	}

	category, err := findCategory(store, parsed.positionals[0])
	if err != nil {
		return err
	}

	_, err = store.SetCategoryName(category.ID, parsed.positionals[1])
	return err
}

func categoryTrash(store *core.Store, args []string) error {
	parsed, err := parseArguments(args, nil, nil)
	if err != nil {
		return err
	}
	if len(parsed.positionals) != 1 {
		return usageFailure("category trash needs a name")
	}

	category, err := findCategory(store, parsed.positionals[0])
	if err != nil {
		return err
	}

	_, err = store.TrashCategory(category.ID)
	return err
}

func promptCommand(store *core.Store, args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return &commandLineError{usage: promptUsage}
	}
	verb, rest := args[0], args[1:]

	switch verb {
	case "list":
		return promptList(store, rest, stdout)
	case "show":
		return promptShow(store, rest, stdout)
	case "create":
		return promptCreate(store, rest)
	case "rename":
		return promptRename(store, rest)
	case "edit":
		return promptEdit(store, rest)
	case "fill":
		return promptFill(store, rest, stdout)
	case "trash":
		return promptTrash(store, rest)
	}

	return unknownVerb("prompt", verb, promptUsage)
}

func promptList(store *core.Store, args []string, stdout io.Writer) error {
	parsed, err := parseArguments(args, nil, map[string]bool{"json": true})
	if err != nil {
		return err
	}
	if len(parsed.positionals) != 1 {
		return usageFailure("prompt list needs a category")
	}

	category, err := findCategory(store, parsed.positionals[0])
	if err != nil {
		return err
	}

	prompts, err := store.ListPrompts(category.ID)
	if err != nil {
		return err
	}

	return writePromptList(stdout, prompts, parsed.given("json"))
}

func promptShow(store *core.Store, args []string, stdout io.Writer) error {
	parsed, err := parseArguments(args, nil, map[string]bool{"json": true})
	if err != nil {
		return err
	}

	prompt, err := findPrompt(store, parsed.positionals)
	if err != nil {
		return err
	}

	category, err := store.GetCategory(prompt.CategoryID)
	if err != nil {
		return err
	}

	return writePromptDetail(stdout, prompt, category.Name, parsed.given("json"))
}

func promptCreate(store *core.Store, args []string) error {
	parsed, err := parseArguments(args, map[string]bool{"text": true}, nil)
	if err != nil {
		return err
	}
	if len(parsed.positionals) != 2 {
		return usageFailure("prompt create needs a category and a title")
	}

	text, hasText, err := readTextFlag(parsed)
	if err != nil {
		return err
	}

	category, err := findCategory(store, parsed.positionals[0])
	if err != nil {
		return err
	}

	prompt, err := store.CreatePrompt(category.ID, parsed.positionals[1])
	if err != nil {
		return err
	}

	if !hasText {
		return nil
	}

	_, err = store.SetPromptText(prompt.ID, text)
	return err
}

func promptRename(store *core.Store, args []string) error {
	parsed, err := parseArguments(args, nil, nil)
	if err != nil {
		return err
	}
	positionals := parsed.positionals
	if len(positionals) != 2 && len(positionals) != 3 {
		return usageFailure("prompt rename needs a category, a title and the new title, or an ID and the new title")
	}
	if len(positionals) == 2 {
		if _, ok := parseID(positionals[0]); !ok {
			return usageFailure("prompt rename needs a category, a title and the new title, or an ID and the new title")
		}
	}

	prompt, err := findPrompt(store, positionals[:len(positionals)-1])
	if err != nil {
		return err
	}

	_, err = store.SetPromptTitle(prompt.ID, positionals[len(positionals)-1])
	return err
}

func promptEdit(store *core.Store, args []string) error {
	parsed, err := parseArguments(args, map[string]bool{"text": true}, nil)
	if err != nil {
		return err
	}

	text, hasText, err := readTextFlag(parsed)
	if err != nil {
		return err
	}
	if !hasText {
		return usageFailure("prompt edit needs --text <file>")
	}

	prompt, err := findPrompt(store, parsed.positionals)
	if err != nil {
		return err
	}

	_, err = store.SetPromptText(prompt.ID, text)
	return err
}

func promptFill(store *core.Store, args []string, stdout io.Writer) error {
	parsed, err := parseArguments(args, map[string]bool{"variable": true}, nil)
	if err != nil {
		return err
	}

	values, err := variableValues(parsed.flags["variable"])
	if err != nil {
		return err
	}

	prompt, err := findPrompt(store, parsed.positionals)
	if err != nil {
		return err
	}

	resolution := core.Resolve(prompt, values)
	if !resolution.Ready() {
		return &resolutionError{problems: resolutionProblems(resolution)}
	}

	_, err = io.WriteString(stdout, resolution.Text)
	return err
}

func promptTrash(store *core.Store, args []string) error {
	parsed, err := parseArguments(args, nil, nil)
	if err != nil {
		return err
	}

	prompt, err := findPrompt(store, parsed.positionals)
	if err != nil {
		return err
	}

	_, err = store.TrashPrompt(prompt.ID)
	return err
}

func variableValues(pairs []string) (map[string]string, error) {
	values := map[string]string{}
	for _, pair := range pairs {
		name, value, ok := strings.Cut(pair, "=")
		if !ok {
			return nil, usageFailure("--variable needs name=value")
		}
		if _, taken := values[name]; taken {
			return nil, usageFailure(fmt.Sprintf("--variable %s is given twice", name))
		}
		values[name] = value
	}

	return values, nil
}

func resolutionProblems(resolution core.Resolution) []string {
	problems := []string{}
	if resolution.EmptyText {
		problems = append(problems, "prompt text is empty")
	}
	if len(resolution.Unknown) > 0 {
		problems = append(problems, "unknown variables: "+strings.Join(resolution.Unknown, ", "))
	}
	if len(resolution.Invalid) > 0 {
		problems = append(problems, "invalid values: "+strings.Join(resolution.Invalid, ", "))
	}
	if len(resolution.Missing) > 0 {
		problems = append(problems, "missing variables: "+strings.Join(resolution.Missing, ", "))
	}

	return problems
}

func variableCommand(store *core.Store, args []string, _ io.Writer) error {
	if len(args) == 0 {
		return &commandLineError{usage: variableUsage}
	}
	verb, rest := args[0], args[1:]

	if verb != "edit" {
		return unknownVerb("variable", verb, variableUsage)
	}

	return variableEdit(store, rest)
}

func variableEdit(store *core.Store, args []string) error {
	parsed, err := parseArguments(args,
		map[string]bool{"kind": true, "default": true, "options": true}, nil)
	if err != nil {
		return err
	}
	positionals := parsed.positionals
	if len(positionals) != 2 && len(positionals) != 3 {
		return usageFailure("variable edit needs a category, a title and a variable name, or an ID and a variable name")
	}
	if len(positionals) == 2 {
		if _, ok := parseID(positionals[0]); !ok {
			return usageFailure("variable edit needs a variable name")
		}
	}
	if !parsed.given("kind") && !parsed.given("default") && !parsed.given("options") {
		return usageFailure("variable edit needs --kind, --default or --options")
	}

	name := positionals[len(positionals)-1]
	prompt, err := findPrompt(store, positionals[:len(positionals)-1])
	if err != nil {
		return err
	}

	if parsed.given("kind") {
		kind := core.VariableKind(parsed.last("kind"))
		if _, err := store.SetVariableKind(prompt.ID, name, kind); err != nil {
			return err
		}
	}

	if parsed.given("options") {
		if _, err := store.SetVariableOptions(prompt.ID, name, strings.Split(parsed.last("options"), ",")); err != nil {
			return err
		}
	}

	if parsed.given("default") {
		if _, err := store.SetVariableDefault(prompt.ID, name, parsed.last("default")); err != nil {
			return err
		}
	}

	return nil
}

func trashCommand(store *core.Store, args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return &commandLineError{usage: trashUsage}
	}
	verb, rest := args[0], args[1:]

	switch verb {
	case "list":
		return trashList(store, rest, stdout)
	case "restore":
		return trashRestore(store, rest)
	case "permanent-delete":
		return trashPermanentDelete(store, rest)
	case "empty":
		return trashEmpty(store, rest)
	}

	return unknownVerb("trash", verb, trashUsage)
}

func trashList(store *core.Store, args []string, stdout io.Writer) error {
	parsed, err := parseArguments(args, nil, map[string]bool{"json": true})
	if err != nil {
		return err
	}
	if len(parsed.positionals) != 0 {
		return usageFailure("trash list takes no arguments")
	}

	items, err := store.ListTrash()
	if err != nil {
		return err
	}

	return writeTrashList(stdout, items, parsed.given("json"))
}

func trashRestore(store *core.Store, args []string) error {
	refs, err := trashSelection(store, args)
	if err != nil {
		return err
	}

	return store.Restore(refs)
}

func trashPermanentDelete(store *core.Store, args []string) error {
	refs, err := trashSelection(store, args)
	if err != nil {
		return err
	}

	return store.PermanentlyDelete(refs)
}

func trashSelection(store *core.Store, args []string) ([]core.RecordRef, error) {
	parsed, err := parseArguments(args, nil, nil)
	if err != nil {
		return nil, err
	}

	handles, err := parseHandles(parsed.positionals)
	if err != nil {
		return nil, err
	}

	items, err := store.ListTrash()
	if err != nil {
		return nil, err
	}

	return trashRefs(items, handles)
}

func trashEmpty(store *core.Store, args []string) error {
	parsed, err := parseArguments(args, nil, nil)
	if err != nil {
		return err
	}
	if len(parsed.positionals) != 0 {
		return usageFailure("trash empty takes no arguments")
	}

	return store.EmptyTrash()
}

func searchCommand(store *core.Store, args []string, stdout io.Writer) error {
	parsed, err := parseArguments(args, nil, map[string]bool{"json": true})
	if err != nil {
		return err
	}

	query := strings.Join(parsed.positionals, " ")
	if strings.TrimSpace(query) == "" {
		return &commandLineError{message: "search needs a query", usage: searchUsage}
	}

	results, err := store.Search(query)
	if err != nil {
		return err
	}

	return writeSearchResults(stdout, results, parsed.given("json"))
}

func readTextFlag(parsed parsedArguments) (string, bool, error) {
	if !parsed.given("text") {
		return "", false, nil
	}

	path := parsed.last("text")
	if path == "-" {
		data, err := io.ReadAll(stdin)
		if err != nil {
			return "", false, fmt.Errorf("couldn't read standard input: %v", err)
		}
		return string(data), true, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", false, fmt.Errorf("couldn't read the text: %v", err)
	}

	return string(data), true, nil
}
