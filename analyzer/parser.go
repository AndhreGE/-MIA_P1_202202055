package analyzer

import (
	"fmt"
	"strings"
)

type Command struct {
	Name   string
	Params map[string]string
	Flags  map[string]bool
}

func Parse(input string) (Command, error) {
	cleanInput := removeComment(input)

	tokens, err := splitTokens(cleanInput)
	if err != nil {
		return Command{}, err
	}

	cmd := Command{
		Params: make(map[string]string),
		Flags:  make(map[string]bool),
	}

	if len(tokens) == 0 {
		return cmd, nil
	}

	cmd.Name = strings.ToLower(tokens[0])

	for _, token := range tokens[1:] {
		if !strings.HasPrefix(token, "-") {
			return cmd, fmt.Errorf("parámetro inválido: %s", token)
		}

		token = strings.TrimPrefix(token, "-")

		if token == "" {
			return cmd, fmt.Errorf("parámetro vacío")
		}

		parts := strings.SplitN(token, "=", 2)

		key := strings.ToLower(strings.TrimSpace(parts[0]))
		if key == "" {
			return cmd, fmt.Errorf("parámetro vacío")
		}

		if len(parts) == 1 {
			cmd.Flags[key] = true
		} else {
			cmd.Params[key] = strings.TrimSpace(parts[1])
		}
	}

	return cmd, nil
}

func removeComment(input string) string {
	inQuotes := false

	for i, r := range input {
		switch r {
		case '"':
			inQuotes = !inQuotes

		case '#':
			if !inQuotes {
				return input[:i]
			}
		}
	}

	return input
}

func splitTokens(input string) ([]string, error) {
	var tokens []string
	var current strings.Builder
	inQuotes := false

	flush := func() {
		if current.Len() > 0 {
			tokens = append(tokens, current.String())
			current.Reset()
		}
	}

	for _, r := range input {
		switch r {
		case '"':
			inQuotes = !inQuotes

		case ' ', '\t', '\n', '\r':
			if inQuotes {
				current.WriteRune(r)
			} else {
				flush()
			}

		default:
			current.WriteRune(r)
		}
	}

	if inQuotes {
		return nil, fmt.Errorf("comillas dobles sin cerrar")
	}

	flush()

	return tokens, nil
}
