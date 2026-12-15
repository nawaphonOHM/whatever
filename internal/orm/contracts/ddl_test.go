package contracts

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseDDLMode(t *testing.T) {
	tests := []struct {
		value string
		want  DDLMode
	}{
		{value: "none", want: DDLNone},
		{value: " Validate ", want: DDLValidate},
		{value: "UPDATE", want: DDLUpdate},
		{value: "create", want: DDLCreate},
		{value: "CREATE-DROP", want: DDLCreateDrop},
	}
	for _, test := range tests {
		mode, err := ParseDDLMode(test.value)
		require.NoError(t, err)
		require.Equal(t, test.want, mode)
	}
}

func TestParseDDLModeRejectsUnknownValue(t *testing.T) {
	_, err := ParseDDLMode("unknown")
	require.ErrorIs(t, err, ErrInvalidDDLMode)
}
