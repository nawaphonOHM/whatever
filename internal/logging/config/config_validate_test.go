/*
This is the text that must appear at the top of source files.
*/

package config_test

import (
	"path/filepath"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidate_NilConfig(t *testing.T) {
	var cfg *config.Config

	err := cfg.Validate()
	require.ErrorIs(t, err, config.ErrNilConfig)
}

func TestValidate_InvalidFields(t *testing.T) {
	t.Run("invalid format", func(t *testing.T) {
		cfg := config.DefaultConfig()

		cfg.Format = "yaml"
		require.ErrorIs(t, cfg.Validate(), config.ErrInvalidFormat)
	})

	t.Run("invalid level", func(t *testing.T) {
		cfg := config.DefaultConfig()

		cfg.Level = "verbose"
		require.ErrorIs(t, cfg.Validate(), config.ErrInvalidLevel)
	})

	t.Run("invalid output", func(t *testing.T) {
		cfg := config.DefaultConfig()

		cfg.Output = "unsupported_sink"
		require.ErrorIs(t, cfg.Validate(), config.ErrInvalidOutput)
	})
}

func TestValidate_FileOutput(t *testing.T) {
	t.Run("invalid file output path", func(t *testing.T) {
		cfg := config.DefaultConfig()

		cfg.Output = "/nonexistent_dir_99999/app.log"
		require.ErrorIs(t, cfg.Validate(), config.ErrInvalidOutput)
	})

	t.Run("valid file output path", func(t *testing.T) {
		logPath := filepath.Join(t.TempDir(), "test.log")
		cfg := config.DefaultConfig()

		cfg.Output = logPath
		require.NoError(t, cfg.Validate())
	})
}

func TestParsedHelpers_NilConfig(t *testing.T) {
	var cfg *config.Config

	lvl, err := cfg.ParsedLevel()
	assert.ErrorIs(t, err, config.ErrNilConfig)
	assert.Empty(t, lvl)

	slvl, err := cfg.ParsedSlogLevel()
	assert.ErrorIs(t, err, config.ErrNilConfig)
	assert.Equal(t, config.SlogLevelInfo, slvl)

	fmtEnum, err := cfg.ParsedFormat()
	assert.ErrorIs(t, err, config.ErrNilConfig)
	assert.Empty(t, fmtEnum)
}
