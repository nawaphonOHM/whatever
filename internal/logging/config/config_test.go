/*
This is the text that must appear at the top of source files.
*/

package config_test

import (
	"os"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultConfig(t *testing.T) {
	cfg := config.DefaultConfig()
	require.NotNil(t, cfg)
	verifyDefaultConfig(t, cfg)
	assert.NoError(t, cfg.Validate())
}

func TestSetDefaults(t *testing.T) {
	cfg := &config.Config{
		Output:                  testStderr,
		Level:                   "debug",
		Format:                  testJSON,
		AddSource:               true,
		DisableTraceCorrelation: true,
		CloudProvider:           config.CloudProviderGCP,
	}
	cfg.SetDefaults()
	verifyDefaultConfig(t, cfg)
}

func TestLoad_Defaults(t *testing.T) {
	clearEnv(t)

	cfg, err := config.Load()
	require.NoError(t, err)
	require.NotNil(t, cfg)
	verifyDefaultConfig(t, cfg)
}

func TestLoad_InvalidFormat(t *testing.T) {
	clearEnv(t)
	t.Setenv(testEnvFormat, "xml")

	cfg, err := config.Load()
	require.Error(t, err)
	assert.Nil(t, cfg)
	assert.ErrorIs(t, err, config.ErrInvalidFormat)
}

func TestLoad_InvalidLevel(t *testing.T) {
	clearEnv(t)
	t.Setenv(testEnvLevel, "invalid_level")

	cfg, err := config.Load()
	require.Error(t, err)
	assert.Nil(t, cfg)
	assert.ErrorIs(t, err, config.ErrInvalidLevel)
}

func TestLoad_InvalidOutput(t *testing.T) {
	clearEnv(t)
	t.Setenv(testEnvOutput, "invalid_dest_name")

	cfg, err := config.Load()
	require.Error(t, err)
	assert.Nil(t, cfg)
	assert.ErrorIs(t, err, config.ErrInvalidOutput)
}

func TestLoad_InvalidTypeConversion(t *testing.T) {
	clearEnv(t)
	t.Setenv(testEnvAddSource, "not-a-bool")

	cfg, err := config.Load()
	require.Error(t, err)
	assert.Nil(t, cfg)
}

// verifyDefaultLevel checks both representations of the default level.
func verifyDefaultLevel(t *testing.T, cfg *config.Config) {
	t.Helper()

	lvl, err := cfg.ParsedLevel()
	require.NoError(t, err)
	assert.Equal(t, config.LevelInfo, lvl)

	slvl, err := cfg.ParsedSlogLevel()
	require.NoError(t, err)
	assert.Equal(t, config.SlogLevelInfo, slvl)
}

// verifyDefaultOutput checks the resolved default output.
func verifyDefaultOutput(t *testing.T, cfg *config.Config) {
	t.Helper()

	fmtEnum, err := cfg.ParsedFormat()
	require.NoError(t, err)
	assert.Equal(t, config.FormatText, fmtEnum)

	out, err := cfg.ResolveOutput()
	require.NoError(t, err)
	assert.Equal(t, os.Stdout, out)
}

// verifyDefaultConfig asserts default configuration values.
func verifyDefaultConfig(t *testing.T, cfg *config.Config) {
	t.Helper()
	assert.Equal(t, config.DefaultOutput, cfg.Output)
	assert.Equal(t, config.DefaultLevel, cfg.Level)
	assert.Equal(t, config.DefaultFormat, cfg.Format)
	assert.Equal(t, config.DefaultAddSource, cfg.AddSource)
	assert.Equal(t, config.DefaultDisableTraceCorrelation, cfg.DisableTraceCorrelation)
	assert.Equal(t, config.DefaultCloudProvider, cfg.CloudProvider)
	assert.False(t, cfg.IsGCP())
	verifyDefaultLevel(t, cfg)
	verifyDefaultOutput(t, cfg)
}
