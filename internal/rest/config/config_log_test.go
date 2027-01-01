// This is the text that must appear at the top of source files.

package config_test

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/rest/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	// DefaultsConfig supplies a default before environment parsing.
	DefaultsConfig struct {
		ConfigTestDefaultsValue string `env:"CONFIG_TEST_DEFAULTS_VALUE"`
	}
)

// SetDefaults initializes the value before environment parsing.
func (dc *DefaultsConfig) SetDefaults() {
	dc.ConfigTestDefaultsValue = "configured default"
}

// TestLoad_SetDefaults checks default initialization and environment precedence.
func TestLoad_SetDefaults(t *testing.T) {
	t.Setenv("CONFIG_TEST_DEFAULTS_VALUE", "")

	cfg, err := config.Load[DefaultsConfig]("non_existent_file.env")
	require.NoError(t, err)
	require.NotNil(t, cfg)
	assert.Equal(t, "configured default", cfg.ConfigTestDefaultsValue)

	t.Setenv("CONFIG_TEST_DEFAULTS_VALUE", "override")

	cfg, err = config.Load[DefaultsConfig]("non_existent_file.env")
	require.NoError(t, err)
	require.NotNil(t, cfg)
	assert.Equal(t, "override", cfg.ConfigTestDefaultsValue)
}

// TestConfig_Load_IsSilent ensures startup configuration does not leak to logs.
func TestConfig_Load_IsSilent(t *testing.T) {
	buf := new(bytes.Buffer)
	orig := slog.Default()

	slog.SetDefault(slog.New(slog.NewJSONHandler(buf, nil)))

	defer slog.SetDefault(orig)

	cfg, err := config.Load[TestConfig]()
	require.NoError(t, err)
	require.NotNil(t, cfg)
	assert.Emptyf(t, buf.String(), "%s", "rest/config.Load must not emit logs directly to avoid pre-init text leaks")
}
