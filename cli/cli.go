package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"promptbox/core"
)

const usageText = `Usage: promptbox [-db <path>] <object> <verb> [arguments]

Run with no arguments to open the desktop window.

Objects:
  category  list
            create  <name>
            rename  <name> <new-name>
            trash   <name>

  prompt    list    <category>
            show    <category> <title> | <prompt-id>
            create  <category> <title> [--text <file>]
            rename  <category> <title> | <prompt-id> <new-title>
            edit    <category> <title> | <prompt-id> --text <file>
            fill    <category> <title> | <prompt-id> [--variable name=value]...
            trash   <category> <title> | <prompt-id>

  variable  edit    <category> <title> | <prompt-id> <name>
                    [--kind text|boolean|choice] [--default <value>] [--options a,b]

  trash     list
            restore          <handle>...
            permanent-delete <handle>...
            empty

  A Trash handle is category:<id> or prompt:<id>.

  search    <query>...

Global flag:
  -db <path>  database file to open, for testing

Reading commands accept --json: category list, prompt list, prompt show, trash list, search.
`

const categoryUsage = `Usage: promptbox category <verb> [arguments]

  list
  create  <name>
  rename  <name> <new-name>
  trash   <name>

list accepts --json.
`

const promptUsage = `Usage: promptbox prompt <verb> [arguments]

  list    <category>
  show    <category> <title> | <prompt-id>
  create  <category> <title> [--text <file>]
  rename  <category> <title> | <prompt-id> <new-title>
  edit    <category> <title> | <prompt-id> --text <file>
  fill    <category> <title> | <prompt-id> [--variable name=value]...
  trash   <category> <title> | <prompt-id>

list and show accept --json.
`

const variableUsage = `Usage: promptbox variable edit <category> <title> | <prompt-id> <name> [flags]

Flags:
  --kind text|boolean|choice
  --default <value>
  --options a,b
`

const trashUsage = `Usage: promptbox trash <verb> [arguments]

  list
  restore          <handle>...
  permanent-delete <handle>...
  empty

A Trash handle is category:<id> or prompt:<id>.

list accepts --json.
`

const searchUsage = `Usage: promptbox search [--json] <query>...
`

type commandRunner func(*core.Store, []string, io.Writer) error

type objectCommand struct {
	usage string
	run   commandRunner
}

var objectCommands = map[string]objectCommand{
	"category": {usage: categoryUsage, run: categoryCommand},
	"prompt":   {usage: promptUsage, run: promptCommand},
	"variable": {usage: variableUsage, run: variableCommand},
	"trash":    {usage: trashUsage, run: trashCommand},
	"search":   {usage: searchUsage, run: searchCommand},
}

func Run(args []string, databasePath string, stdout, stderr io.Writer) int {
	err := run(args, databasePath, stdout)
	if err == nil {
		return 0
	}

	var commandLine *commandLineError
	if errors.As(err, &commandLine) {
		if commandLine.message != "" {
			_, _ = fmt.Fprintf(stderr, "promptbox: %s\n", commandLine.message)
		}
		if commandLine.usage != "" {
			_, _ = io.WriteString(stderr, commandLine.usage)
		}
		return 2
	}

	var resolution *resolutionError
	if errors.As(err, &resolution) {
		for _, problem := range resolution.problems {
			_, _ = fmt.Fprintf(stderr, "promptbox: %s\n", problem)
		}
		return 1
	}

	reportFailure(stderr, err)
	return 1
}

func Usage(w io.Writer) {
	_, _ = io.WriteString(w, usageText)
}

func run(args []string, databasePath string, stdout io.Writer) (err error) {
	if len(args) == 0 {
		return &commandLineError{usage: usageText}
	}
	object, rest := args[0], args[1:]

	if object == "--help" || object == "-h" {
		_, _ = io.WriteString(stdout, usageText)
		return nil
	}

	command, known := objectCommands[object]
	if !known {
		return &commandLineError{message: fmt.Sprintf("unknown object %q", object), usage: usageText}
	}

	if wantsHelp(rest) {
		_, _ = io.WriteString(stdout, command.usage)
		return nil
	}

	if databasePath == "" {
		path, err := core.DatabasePath()
		if err != nil {
			return err
		}
		databasePath = path
	}

	store, err := core.Open(databasePath)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := store.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	return command.run(store, rest, stdout)
}

func wantsHelp(args []string) bool {
	for _, arg := range args {
		if arg == "--" {
			return false
		}
		if arg == "--help" || arg == "-h" {
			return true
		}
	}
	return false
}

type commandLineError struct {
	message string
	usage   string
}

func (e *commandLineError) Error() string { return e.message }

func usageFailure(message string) error {
	return &commandLineError{message: message}
}

func unknownVerb(object, verb, usage string) error {
	return &commandLineError{
		message: fmt.Sprintf("unknown verb %q for %s", verb, object),
		usage:   usage,
	}
}

type resolutionError struct {
	problems []string
}

func (e *resolutionError) Error() string { return strings.Join(e.problems, "; ") }

func reportFailure(w io.Writer, err error) {
	var coreError *core.Error
	if !errors.As(err, &coreError) {
		_, _ = fmt.Fprintf(w, "promptbox: %v\n", err)
		return
	}

	_, _ = fmt.Fprintf(w, "promptbox: %s\n", coreError.Message)
	if coreError.Stack == "" {
		return
	}
	detail := strings.TrimRight(coreError.Detail(), "\n")
	_, _ = fmt.Fprintf(w, "\n%s\n", detail)
}
