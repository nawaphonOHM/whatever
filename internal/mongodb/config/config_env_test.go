// This is the text that must appear at the top of source files.

package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestConfig_Load_EnvOverrides tests loading config with environment variables.
// Every supported override is checked independently of the default values.
func TestConfig_Load_EnvOverrides(t *testing.T) {
	setupCustomEnv(t)

	cfg, err := LoadConfig()
	require.NoError(t, err)
	require.NotNil(t, cfg)
	verifyLoadedBaseFields(t, cfg)
	verifyLoadedRuntimeFields(t, cfg)
	assert.NoError(t, cfg.Validate())
}

// TestConfig_Load_MinimalEnv tests loading config with only mandatory host set.
func TestConfig_Load_MinimalEnv(t *testing.T) {
	setupEmptyEnv(t)
	t.Setenv(testEnvHost, "localhost")

	cfg, err := LoadConfig()
	require.NoError(t, err)
	require.NotNil(t, cfg)
	verifyMinimalConfig(t, cfg)
	assert.NoError(t, cfg.Validate())
}

// setupCustomEnv sets custom values for all mongodb environment variables.
func setupCustomEnv(t *testing.T) {
	t.Helper()

	envVars := map[string]string{
		testEnvHost:                   "db.internal",
		testEnvPort:                   "27018",
		testEnvProtocol:               "mongodb",
		testEnvDatabase:               "orders_db",
		testEnvUsername:               "myuser",
		testEnvPassword:               "mypassword",
		testEnvAuthSource:             "admin",
		testEnvAppName:                "order-service",
		testEnvUUIDRepresentation:     "standard",
		testEnvConnectTimeout:         "15s",
		testEnvServerSelectionTimeout: "3s",
		testEnvSocketTimeout:          "20s",
		testEnvMaxConnIdleTime:        "5m",
		testEnvMaxPoolSize:            "200",
		testEnvMinPoolSize:            "10",
	}
	for k, v := range envVars {
		t.Setenv(k, v)
	}
}

// verifyLoadedBaseFields checks connection values loaded from the environment.
func verifyLoadedBaseFields(t *testing.T, cfg *Config) {
	t.Helper()
	assert.Equal(t, "db.internal", cfg.Host)
	assert.Equal(t, testCustomPort, cfg.Port)
	assert.Equal(t, "mongodb", cfg.Protocol)
	assert.Equal(t, "orders_db", cfg.Database)
	assert.Equal(t, "myuser", cfg.Username)
	assert.Equal(t, "mypassword", cfg.Password)
	assert.Equal(t, "admin", cfg.AuthSource)
	assert.Equal(t, "order-service", cfg.AppName)
	assert.Equal(t, "standard", cfg.UUIDRepresentation)
}

// verifyLoadedRuntimeFields checks timeout and pool values loaded from the environment.
func verifyLoadedRuntimeFields(t *testing.T, cfg *Config) {
	t.Helper()
	verifyRuntimeFields(t, cfg, TimeoutFields{
		ConnectTimeout:         testCustomConnectSec * time.Second,
		ServerSelectionTimeout: testCustomSelectSec * time.Second,
		SocketTimeout:          testCustomSocketSec * time.Second,
		MaxConnIdleTime:        testCustomIdleMin * time.Minute,
	}, PoolFields{
		MaxPoolSize: testCustomMaxPoolVal,
		MinPoolSize: testCustomMinPoolVal,
	})
}

// verifyMinimalConfig checks defaults when only the host is set.
func verifyMinimalConfig(t *testing.T, cfg *Config) {
	t.Helper()
	assert.Equal(t, "localhost", cfg.Host)
	assert.Equal(t, defaultPort, cfg.Port)
	assert.Equal(t, ProtocolMongoDB, cfg.Protocol)
	assert.Empty(t, cfg.Username)
	assert.Empty(t, cfg.Password)
	assert.Equal(t, testDefaultTimeoutSec*time.Second, cfg.ConnectTimeout)
	assert.Equal(t, uint64(testDefaultMaxPoolVal), cfg.MaxPoolSize)
}
