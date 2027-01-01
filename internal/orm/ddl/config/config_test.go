// This is the text that must appear at the top of source files.

package config

import (
	"os"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

func TestLoadConfigDefaultsToNone(t *testing.T) {
	key := "OHM9996_ORM_DDL_MODE"
	previous, exists := os.LookupEnv(key)
	require.NoError(t, os.Unsetenv(key))
	t.Cleanup(func() {
		if exists {
			require.NoError(t, os.Setenv(key, previous))

			return
		}

		require.NoError(t, os.Unsetenv(key))
	})

	config, err := LoadConfig("missing-ddl-config.env")
	require.NoError(t, err)
	require.Equal(t, string(contracts.DDLNone), config.Mode)
}

func TestLoadConfigRejectsInvalidMode(t *testing.T) {
	t.Setenv("OHM9996_ORM_DDL_MODE", "invalid")

	_, err := LoadConfig("missing-ddl-config.env")
	require.ErrorIs(t, err, contracts.ErrInvalidDDLMode)
}

func TestValidateAcceptsTrimmedMode(t *testing.T) {
	require.NoError(t, (&Config{Mode: " Update "}).Validate())
}
