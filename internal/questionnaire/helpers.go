package questionnaire

import (
	"fmt"
	"strings"

	"github.com/AlecAivazis/survey/v2"
)

// askMultiline prompts for a comma-separated list and returns trimmed tokens.
func askMultiline(message string) ([]string, error) {
	var raw string
	if err := survey.AskOne(&survey.Input{Message: message}, &raw); err != nil {
		return nil, fmt.Errorf("asking multiline input: %w", err)
	}
	return splitAndTrim(raw), nil
}

// splitAndTrim splits a comma-separated string and trims whitespace.
// Empty strings are excluded from the result.
func splitAndTrim(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
