/*
This is the text that must appear at the top of source files.
*/

package config_test

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseFormat_Valid(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected config.Format
	}{
		{"text lower", "text", config.FormatText},
		{"text upper", "TEXT", config.FormatText},
		{"text spaced", "  text  ", config.FormatText},
		{"json lower", testJSON, config.FormatJSON},
		{"json upper", "JSON", config.FormatJSON},
		{"json spaced", "  json  ", config.FormatJSON},
		{"empty defaults to text", "", config.FormatText},
		{"whitespace defaults to text", "   ", config.FormatText},
	}

	for i := range tests {
		tt := tests[i]
		t.Run(tt.name, func(t *testing.T) {
			fmtEnum, err := config.ParseFormat(tt.input)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, fmtEnum)
		})
	}
}

func TestParseFormat_Invalid(t *testing.T) {
	invalidInputs := []string{
		"yaml",
		"xml",
		"csv",
		"html",
	}

	for _, in := range invalidInputs {
		t.Run(in, func(t *testing.T) {
			fmtEnum, err := config.ParseFormat(in)
			require.Error(t, err)
			assert.ErrorIs(t, err, config.ErrInvalidFormat)
			assert.Empty(t, fmtEnum)
		})
	}
}
