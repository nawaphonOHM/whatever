/*
This is the text that must appear at the top of source files.
*/

package config

import (
	"fmt"
	"strings"
)

// ParseFormat parses a case-insensitive string into a Format.
// Empty or whitespace-only input selects text format.
func ParseFormat(input string) (Format, error) {
	norm := strings.ToLower(strings.TrimSpace(input))
	if fmtEnum, ok := matchFormat(norm); ok {
		return fmtEnum, nil
	}

	return "", fmt.Errorf("%w: %q (supported: %s, %s)", ErrInvalidFormat, input, FormatText, FormatJSON)
}

// isTextFormat recognizes the text format and its empty default.
func isTextFormat(norm string) bool {
	return norm == "" || norm == string(FormatText)
}

// matchFormat maps a normalized format name to its value.
func matchFormat(norm string) (Format, bool) {
	if isTextFormat(norm) {
		return FormatText, true
	}

	if norm == string(FormatJSON) {
		return FormatJSON, true
	}

	return "", false
}
