package cli

import (
	"fmt"
	"strings"
)

type parsedArguments struct {
	positionals []string
	flags       map[string][]string
}

func (p parsedArguments) given(name string) bool {
	_, ok := p.flags[name]
	return ok
}

func (p parsedArguments) last(name string) string {
	values := p.flags[name]
	if len(values) == 0 {
		return ""
	}
	return values[len(values)-1]
}

func parseArguments(args []string, valuedFlags, booleanFlags map[string]bool) (parsedArguments, error) {
	parsed := parsedArguments{flags: map[string][]string{}}

	for at := 0; at < len(args); at++ {
		arg := args[at]

		if arg == "--" {
			parsed.positionals = append(parsed.positionals, args[at+1:]...)
			break
		}

		name, isFlag := flagName(arg)
		if !isFlag {
			parsed.positionals = append(parsed.positionals, arg)
			continue
		}

		value, hasValue := "", false
		if before, after, found := strings.Cut(name, "="); found {
			name, value, hasValue = before, after, true
		}

		switch {
		case booleanFlags[name]:
			if hasValue {
				return parsedArguments{}, usageFailure(fmt.Sprintf("flag --%s takes no value", name))
			}
			parsed.flags[name] = append(parsed.flags[name], "true")
		case valuedFlags[name]:
			if !hasValue {
				at++
				if at == len(args) {
					return parsedArguments{}, usageFailure(fmt.Sprintf("flag needs an argument: --%s", name))
				}
				value = args[at]
			}
			parsed.flags[name] = append(parsed.flags[name], value)
		default:
			return parsedArguments{}, usageFailure(fmt.Sprintf("unknown flag --%s", name))
		}
	}

	return parsed, nil
}

func flagName(arg string) (string, bool) {
	if arg == "-" || !strings.HasPrefix(arg, "-") {
		return "", false
	}

	name := strings.TrimPrefix(strings.TrimPrefix(arg, "-"), "-")
	return name, name != ""
}
