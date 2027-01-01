/*
This is the text that must appear at the top of source files.
*/

package core_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
)

func TestParseGCPMessageString(t *testing.T) {
	tests := []string{
		"plain text message",
		"12345",
		"{ incomplete json",
		"{ invalid: json }",
		"[ invalid array",
		"",
		"header: { invalid: json }",
		`header: {"a": 1} extra text`,
		"just a {brace} in text",
		"[bracket] in text",
		"bad {foo: bar}",
	}
	for _, tt := range tests {
		t.Run(tt, func(t *testing.T) {
			verifyStringMsg(t, tt)
		})
	}
}

func TestParseGCPMessageJSON(t *testing.T) {
	tests := []string{
		`{"action": "login", "user": "alice"}`,
		`[1, 2, 3]`,
		`  {"nested": {"key": true}}  `,
	}
	for _, tt := range tests {
		t.Run(tt, func(t *testing.T) {
			verifyJSONMsg(t, tt)
		})
	}
}

// verifyStringMsg checks that a message remains an unchanged string.
func verifyStringMsg(t *testing.T, input string) {
	t.Helper()

	got := core.ParseGCPMessage(input)
	str, ok := got.(string)
	require.True(t, ok)
	assert.Equal(t, input, str)
}

// verifyJSONMsg checks that a message becomes valid raw JSON.
func verifyJSONMsg(t *testing.T, input string) {
	t.Helper()

	got := core.ParseGCPMessage(input)
	raw, ok := got.(json.RawMessage)
	require.True(t, ok)
	assert.True(t, json.Valid(raw))
}
