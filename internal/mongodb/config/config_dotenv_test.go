// This is the text that must appear at the top of source files.

package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// testFilePerm restricts temporary dotenv files to their owner.
	testFilePerm = 0o600
	// testDotEnvPort is the port written to the dotenv fixture.
	testDotEnvPort = 27017
	// testDotEnvMaxPool is the maximum pool size in the dotenv fixture.
	testDotEnvMaxPool = 150
)

// TestConfig_Load_DotEnvFile tests loading configuration from a dotenv file.
// Values in the temporary file exercise both connection and pool settings.
func TestConfig_Load_DotEnvFile(t *testing.T) {
	envPath := createDotEnvFile(t)
	cfg, err := LoadConfig(envPath)
	require.NoError(t, err)
	require.NotNil(t, cfg)
	verifyDotEnvLoadedConfig(t, cfg)
	assert.NoError(t, cfg.Validate())
}

// TestConfig_Load_InvalidTypeConversion tests type conversion failure on load.
func TestConfig_Load_InvalidTypeConversion(t *testing.T) {
	setupValidBaseEnv(t)
	t.Setenv(testEnvPort, "invalid-port")

	cfg, err := LoadConfig()
	require.Error(t, err)
	assert.Nil(t, cfg)
	assert.Contains(t, err.Error(), "failed to load mongodb config")
}

// TestConfig_Load_InvalidValidation tests validation failure on load.
func TestConfig_Load_InvalidValidation(t *testing.T) {
	setupValidBaseEnv(t)
	t.Setenv(testEnvProtocol, "invalid-proto")

	cfg, err := LoadConfig()
	require.Error(t, err)
	assert.Nil(t, cfg)
	assert.Contains(t, err.Error(), "invalid mongodb config")
}

// createDotEnvFile writes a temporary dotenv configuration file.
func createDotEnvFile(t *testing.T) string {
	t.Helper()

	tmpDir := t.TempDir()
	envPath := filepath.Join(tmpDir, ".env.mongodb")
	content := []byte(`
OHM9996_MONGODB_HOST=dotenv-host
OHM9996_MONGODB_PORT=27017
OHM9996_MONGODB_DATABASE=dotenv_db
OHM9996_MONGODB_USERNAME=dotenv_user
OHM9996_MONGODB_PASSWORD=dotenv_pass
OHM9996_MONGODB_AUTH_SOURCE=admin
OHM9996_MONGODB_APP_NAME=dotenv-app
OHM9996_MONGODB_PROTOCOL=mongodb
OHM9996_MONGODB_UUID_REPRESENTATION=standard
OHM9996_MONGODB_MAX_POOL_SIZE=150
`)
	err := os.WriteFile(envPath, content, testFilePerm)
	require.NoError(t, err)

	return envPath
}

// verifyDotEnvIdentityFields asserts identity-related configuration fields.
func verifyDotEnvIdentityFields(t *testing.T, cfg *Config) {
	t.Helper()
	assert.Equal(t, "dotenv-host", cfg.Host)
	assert.Equal(t, testDotEnvPort, cfg.Port)
	assert.Equal(t, "dotenv_db", cfg.Database)
	assert.Equal(t, "dotenv_user", cfg.Username)
	assert.Equal(t, "dotenv_pass", cfg.Password)
	assert.Equal(t, "admin", cfg.AuthSource)
}

// verifyDotEnvOptionFields asserts options and operational settings fields.
func verifyDotEnvOptionFields(t *testing.T, cfg *Config) {
	t.Helper()
	assert.Equal(t, "dotenv-app", cfg.AppName)
	assert.Equal(t, "mongodb", cfg.Protocol)
	assert.Equal(t, "standard", cfg.UUIDRepresentation)
	assert.Equal(t, uint64(testDotEnvMaxPool), cfg.MaxPoolSize)
}

// verifyDotEnvLoadedConfig asserts loaded configuration fields match dotenv contents.
func verifyDotEnvLoadedConfig(t *testing.T, cfg *Config) {
	t.Helper()
	verifyDotEnvIdentityFields(t, cfg)
	verifyDotEnvOptionFields(t, cfg)
}

// setupValidBaseEnv sets up valid connection and credential environment variables.
func setupValidBaseEnv(t *testing.T) {
	t.Helper()
	t.Setenv(testEnvHost, "localhost")
	t.Setenv(testEnvPort, "27017")
	t.Setenv(testEnvUsername, "testuser")
	t.Setenv(testEnvPassword, "testpass")
}
