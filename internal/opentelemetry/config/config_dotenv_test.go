// This is the text that must appear at the top of source files.

package config

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	loggingconfig "github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
)

const (
	// testDotEnvPerm restricts the temporary environment file to its owner.
	testDotEnvPerm = 0o600
	// testDotEnvServiceName is the service name written to the environment file.
	testDotEnvServiceName = "file-loaded-service"
	// testDotEnvEndpoint is the collector URL written to the environment file.
	testDotEnvEndpoint = "http://otel-collector:4318"
)

// TestLoad_DotEnvFile tests loading configuration from a dotenv file.
func TestLoad_DotEnvFile(t *testing.T) {
	clearEnv(t)

	envPath := createDotEnvFile(t)
	cfg, err := Load(envPath)
	require.NoError(t, err)
	require.NotNil(t, cfg)
	verifyDotEnvLoadedConfig(t, cfg)
	assert.NoError(t, cfg.Validate())
}

func TestLoad_LogsLifecycleChoices(t *testing.T) {
	clearEnv(t)

	previous := core.Default()

	var output bytes.Buffer

	testLogger := core.NewText(&output, loggingconfig.LevelInfo)
	core.SetDefault(testLogger)
	t.Cleanup(func() {
		core.SetDefault(previous)
		require.NoError(t, testLogger.Close())
	})

	_, err := Load()
	require.NoError(t, err)
	testLogger.Flush()

	assertLifecycleLogs(t, output.String())
}

// createDotEnvFile writes a temporary dotenv configuration file.
func createDotEnvFile(t *testing.T) string {
	t.Helper()

	tmpDir := t.TempDir()
	envPath := filepath.Join(tmpDir, ".env.otel")
	content := []byte(`
OHM9996_OTEL_ENABLED=true
OHM9996_OTEL_SERVICE_NAME=file-loaded-service
OHM9996_OTEL_EXPORTER_OTLP_ENDPOINT=http://otel-collector:4318
OHM9996_OTEL_EXPORTER_OTLP_PROTOCOL=http
OHM9996_OTEL_INSECURE=true
OHM9996_OTEL_SAMPLE_RATE=0.25
OHM9996_OTEL_SKIP_PATHS=/health,/ready
`)
	require.NoError(t, os.WriteFile(envPath, content, testDotEnvPerm))

	return envPath
}

// verifyDotEnvLoadedConfig asserts loaded configuration fields match dotenv contents.
func verifyDotEnvLoadedConfig(t *testing.T, cfg *Config) {
	t.Helper()
	assert.True(t, cfg.Enabled)
	assert.Equal(t, testDotEnvServiceName, cfg.ServiceName)
	assert.Equal(t, testDotEnvEndpoint, cfg.Endpoint)
	assert.Equal(t, ProtocolHTTP, cfg.Protocol)
	assert.True(t, cfg.Insecure)
	assert.Equal(t, testSampleRateQuarter, cfg.SampleRate)
	assert.Equal(t, []string{testHealthPath, testReadyPath}, cfg.SkipPaths)
	assert.True(t, cfg.IsHTTP())
}

// assertLifecycleLogs verifies the configuration lifecycle and selected protocol are logged.
func assertLifecycleLogs(t *testing.T, logs string) {
	t.Helper()

	for _, message := range []string{
		"entering OpenTelemetry configuration initialization state",
		"using default OpenTelemetry environment configuration resolution",
		"OpenTelemetry configuration choices",
		"OpenTelemetry configuration initialization complete",
	} {
		require.Contains(t, logs, message)
	}

	require.Contains(t, logs, "protocol=grpc")
}
