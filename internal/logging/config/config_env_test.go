/*
This is the text that must appear at the top of source files.
*/

package config_test

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_EnvOverrides(t *testing.T) {
	setEnvOverrides(t)

	cfg, err := config.Load()
	require.NoError(t, err)
	require.NotNil(t, cfg)
	verifyEnvOverridesFields(t, cfg)
	verifyEnvOverridesParsed(t, cfg)
}

func TestLoad_DotEnvFile(t *testing.T) {
	clearEnv(t)

	cfg, err := config.Load(createDotEnvFile(t))
	require.NoError(t, err)
	require.NotNil(t, cfg)
	verifyDotEnvConfig(t, cfg)
}

// setEnvOverrides installs non-default logging environment values.
func setEnvOverrides(t *testing.T) {
	t.Helper()
	t.Setenv(testEnvOutput, testStderr)
	t.Setenv(testEnvLevel, testDebug)
	t.Setenv(testEnvFormat, testJSON)
	t.Setenv(testEnvAddSource, "true")
	t.Setenv(testEnvDisableTraceCorrelation, "true")
}

// verifyEnvOverridesFields checks the loaded environment values.
func verifyEnvOverridesFields(t *testing.T, cfg *config.Config) {
	t.Helper()
	assert.Equal(t, testStderr, cfg.Output)
	assert.Equal(t, testDebug, cfg.Level)
	assert.Equal(t, string(config.FormatJSON), cfg.Format)
	assert.True(t, cfg.AddSource)
	assert.True(t, cfg.DisableTraceCorrelation)
}

// verifyEnvOverridesLevel checks the parsed environment level.
func verifyEnvOverridesLevel(t *testing.T, cfg *config.Config) {
	t.Helper()

	lvl, err := cfg.ParsedLevel()
	require.NoError(t, err)
	assert.Equal(t, config.LevelDebug, lvl)

	slvl, err := cfg.ParsedSlogLevel()
	require.NoError(t, err)
	assert.Equal(t, config.SlogLevelDebug, slvl)
}

// verifyEnvOverridesOutput checks the resolved environment output.
func verifyEnvOverridesOutput(t *testing.T, cfg *config.Config) {
	t.Helper()

	fmtEnum, err := cfg.ParsedFormat()
	require.NoError(t, err)
	assert.Equal(t, config.FormatJSON, fmtEnum)

	out, err := cfg.ResolveOutput()
	require.NoError(t, err)
	assert.Equal(t, os.Stderr, out)
}

// verifyEnvOverridesParsed checks parsed environment values.
func verifyEnvOverridesParsed(t *testing.T, cfg *config.Config) {
	t.Helper()
	verifyEnvOverridesLevel(t, cfg)
	verifyEnvOverridesOutput(t, cfg)
}

// createDotEnvFile writes a temporary dotenv fixture.
func createDotEnvFile(t *testing.T) string {
	t.Helper()

	envPath := filepath.Join(t.TempDir(), ".env.logging")
	content := []byte("OHM9996_LOGGING_OUTPUT=discard\n" +
		"OHM9996_LOGGING_LEVEL=warn\n" +
		"OHM9996_LOGGING_FORMAT=json\n" +
		"OHM9996_LOGGING_ADD_SOURCE=true\n" +
		"OHM9996_LOGGING_DISABLE_TRACE_CORRELATION=false\n")
	require.NoError(t, os.WriteFile(envPath, content, testDotEnvPerm))

	return envPath
}

// verifyDotEnvConfig checks the loaded dotenv values.
func verifyDotEnvConfig(t *testing.T, cfg *config.Config) {
	t.Helper()
	assert.Equal(t, testDiscard, cfg.Output)
	assert.Equal(t, "warn", cfg.Level)
	assert.Equal(t, string(config.FormatJSON), cfg.Format)
	assert.True(t, cfg.AddSource)
	assert.False(t, cfg.DisableTraceCorrelation)

	out, err := cfg.ResolveOutput()
	require.NoError(t, err)
	assert.Equal(t, io.Discard, out)
}
