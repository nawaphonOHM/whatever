// This is the text that must appear at the top of source files.

package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/rest/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestLoad_DotEnvFile tests loading configuration from custom .env file.
func TestLoad_DotEnvFile(t *testing.T) {
	content := "PORT=3000\nHOST=127.0.0.1\nDEBUG=true\n" +
		"TIMEOUT=15s\nDATABASE_URL=sqlite://test.db\n"
	envFile := writeTempEnvFile(t, ".env.test", content)
	unsetEnv(t, envPort, envHost, envDebug, envTimeout, envDBURL)

	cfg, err := config.Load[TestConfig](envFile)
	require.NoError(t, err)
	require.NotNil(t, cfg)
	verifyDotEnvLoadedConfig(t, cfg)
}

// TestLoad_PrecedenceOrder tests system env overriding dotEnv file values.
// Values absent from both sources fall back to struct defaults.
func TestLoad_PrecedenceOrder(t *testing.T) {
	envContent := "PORT=3000\nHOST=from-env-file\n"
	envFile := writeTempEnvFile(t, ".env.precedence", envContent)
	t.Setenv(envPort, "4000")
	unsetEnv(t, envHost, envOptVal)

	cfg, err := config.Load[TestConfig](envFile)
	require.NoError(t, err)
	require.NotNil(t, cfg)

	assert.Equal(t, precedencePort, cfg.Port)
	assert.Equal(t, "from-env-file", cfg.Host)
	assert.Equal(t, defaultOptVal, cfg.OptionalVal)
}

// TestLoad_MissingDotEnvFile tests fallback when specified file does not exist.
func TestLoad_MissingDotEnvFile(t *testing.T) {
	t.Setenv(envPort, "5000")

	cfg, err := config.Load[TestConfig]("non_existent_file.env")
	require.NoError(t, err)
	require.NotNil(t, cfg)
	assert.Equal(t, missingPort, cfg.Port)
}

// writeTempEnvFile writes temporary env content and returns path.
// The file is private to the test and removed with its temporary directory.
func writeTempEnvFile(t *testing.T, name, content string) string {
	t.Helper()

	p := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(p, []byte(content), filePerm0600))

	return p
}

// verifyDotEnvLoadedConfig validates config loaded from test .env file.
func verifyDotEnvLoadedConfig(t *testing.T, cfg *TestConfig) {
	t.Helper()
	assert.Equal(t, dotEnvPort, cfg.Port)
	assert.Equal(t, "127.0.0.1", cfg.Host)
	assert.True(t, cfg.Debug)
	assert.Equal(t, testTimeout15s, cfg.Timeout)
	assert.Equal(t, sqliteURL, cfg.DatabaseURL)
}

// unsetEnv safely unsets environment variables and registers cleanup.
func unsetEnv(t *testing.T, keys ...string) {
	t.Helper()

	for _, key := range keys {
		orig, had := os.LookupEnv(key)
		require.NoError(t, os.Unsetenv(key))
		t.Cleanup(func() {
			if had {
				assert.NoError(t, os.Setenv(key, orig))
			} else {
				assert.NoError(t, os.Unsetenv(key))
			}
		})
	}
}
