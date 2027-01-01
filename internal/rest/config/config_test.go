// This is the text that must appear at the top of source files.

package config_test

import (
	"testing"
	"time"

	"github.com/nawaphonOHM/whatever/v3/internal/rest/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	// TestConfig represents a test configuration structure with struct tags.
	TestConfig struct {
		Host        string        `env:"HOST" envDefault:"localhost"`
		DatabaseURL string        `env:"DATABASE_URL"`
		OptionalVal string        `env:"OPTIONAL_VAL" envDefault:"default_opt"`
		Timeout     time.Duration `env:"TIMEOUT" envDefault:"5s"`
		Port        int           `env:"PORT" envDefault:"8080"`
		Debug       bool          `env:"DEBUG" envDefault:"false"`
	}
)

const (
	// Environment key for the server port.
	envPort = "PORT"
	// Environment key for the server host.
	envHost = "HOST"
	// Environment key for the debug setting.
	envDebug = "DEBUG"
	// Environment key for the request timeout.
	envTimeout = "TIMEOUT"
	// Environment key for the database URL.
	envDBURL = "DATABASE_URL"
	// Environment key for the optional setting.
	envOptVal = "OPTIONAL_VAL"
	// Temporary environment files are restricted to their owner.
	filePerm0600 = 0o600
	// Struct default for the optional setting.
	defaultOptVal = "default_opt"
	// Overridden value for the optional setting.
	customOptVal = "custom_opt"
	// Database URL supplied by the environment.
	postgresURL = "postgres://user:pass@localhost:5432/db"
	// Database URL supplied by a test file.
	sqliteURL = "sqlite://test.db"
	// Default server host.
	localHostStr = "localhost"
	// Port from the struct default.
	defaultPortVal = 8080
	// Port from an environment override.
	overridePort = 9090
	// Port from a test environment file.
	dotEnvPort = 3000
	// Environment port that overrides a file.
	precedencePort = 4000
	// Environment port used when a file is missing.
	missingPort = 5000
	// Default timeout.
	testTimeout5s = 5 * time.Second
	// Timeout from an environment override.
	testTimeout10s = 10 * time.Second
	// Timeout from a test environment file.
	testTimeout15s = 15 * time.Second
)

// TestLoad_Defaults tests parsing config using only default tags.
func TestLoad_Defaults(t *testing.T) {
	for _, k := range []string{
		envPort, envHost, envDebug, envTimeout, envDBURL, envOptVal,
	} {
		t.Setenv(k, "")
	}

	cfg, err := config.Load[TestConfig]()
	require.NoError(t, err)
	require.NotNil(t, cfg)
	verifyDefaultConfig(t, cfg)
}

// TestLoad_EnvOverrides tests overriding struct defaults with system env.
func TestLoad_EnvOverrides(t *testing.T) {
	t.Setenv(envPort, "9090")
	t.Setenv(envHost, "0.0.0.0")
	t.Setenv(envDebug, "true")
	t.Setenv(envTimeout, "10s")
	t.Setenv(envDBURL, postgresURL)
	t.Setenv(envOptVal, customOptVal)

	cfg, err := config.Load[TestConfig]()
	require.NoError(t, err)
	require.NotNil(t, cfg)
	verifyOverrideConfig(t, cfg)
}

// TestLoad_InvalidTypeConversion tests error on invalid type conversions.
func TestLoad_InvalidTypeConversion(t *testing.T) {
	t.Setenv(envPort, "not-a-number")

	cfg, err := config.Load[TestConfig]()
	require.Error(t, err)
	assert.Nil(t, cfg)
}

// verifyDefaultConfig validates default values of parsed config.
func verifyDefaultConfig(t *testing.T, cfg *TestConfig) {
	t.Helper()
	assert.Equal(t, defaultPortVal, cfg.Port)
	assert.Equal(t, localHostStr, cfg.Host)
	assert.False(t, cfg.Debug)
	assert.Equal(t, testTimeout5s, cfg.Timeout)
	assert.Empty(t, cfg.DatabaseURL)
	assert.Equal(t, defaultOptVal, cfg.OptionalVal)
}

// verifyOverrideConfig validates overridden configuration values.
func verifyOverrideConfig(t *testing.T, cfg *TestConfig) {
	t.Helper()
	assert.Equal(t, overridePort, cfg.Port)
	assert.Equal(t, "0.0.0.0", cfg.Host)
	assert.True(t, cfg.Debug)
	assert.Equal(t, testTimeout10s, cfg.Timeout)
	assert.Equal(t, postgresURL, cfg.DatabaseURL)
	assert.Equal(t, customOptVal, cfg.OptionalVal)
}
