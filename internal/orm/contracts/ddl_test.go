// This is the text that must appear at the top of source files.

package contracts_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// TestParseDDLMode checks that supported modes are normalized.
func TestParseDDLMode(t *testing.T) {
	tests := []struct {
		value    string
		expected contracts.DDLMode
	}{
		{value: "none", expected: contracts.DDLNone},
		{value: " Validate ", expected: contracts.DDLValidate},
		{value: "UPDATE", expected: contracts.DDLUpdate},
		{value: "create", expected: contracts.DDLCreate},
		{value: "CREATE-DROP", expected: contracts.DDLCreateDrop},
	}

	for _, test := range tests {
		mode, err := contracts.ParseDDLMode(test.value)
		require.NoError(t, err)
		require.Equal(t, test.expected, mode)
	}
}

// TestParseDDLModeRejectsUnknownValue checks that invalid modes return an error.
func TestParseDDLModeRejectsUnknownValue(t *testing.T) {
	mode, err := contracts.ParseDDLMode("unknown")
	require.ErrorIs(t, err, contracts.ErrInvalidDDLMode)
	require.Empty(t, mode)
}
