// This is the text that must appear at the top of source files.

package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// testEnvEnabled is the environment variable controlling telemetry.
	testEnvEnabled = "OHM9996_OTEL_ENABLED"
	// testEnvServiceName is the environment variable specifying the service name.
	testEnvServiceName = "OHM9996_OTEL_SERVICE_NAME"
	// testEnvEndpoint is the environment variable specifying the exporter endpoint.
	testEnvEndpoint = "OHM9996_OTEL_EXPORTER_OTLP_ENDPOINT"
	// testEnvProtocol is the environment variable specifying the exporter protocol.
	testEnvProtocol = "OHM9996_OTEL_EXPORTER_OTLP_PROTOCOL"
	// testEnvInsecure is the environment variable controlling transport security.
	testEnvInsecure = "OHM9996_OTEL_INSECURE"
	// testEnvSampleRate is the environment variable specifying the sampling rate.
	testEnvSampleRate = "OHM9996_OTEL_SAMPLE_RATE"
	// testEnvSkipPaths is the environment variable specifying excluded paths.
	testEnvSkipPaths = "OHM9996_OTEL_SKIP_PATHS"

	// testServiceName is the default service name expected by tests.
	testServiceName = "whatever-service"
	// testDefaultEndpoint is the default exporter endpoint expected by tests.
	testDefaultEndpoint = "localhost:4317"
	// testCustomServiceName is a non-default service name used in tests.
	testCustomServiceName = "billing-service"
	// testCustomEndpoint is a non-default exporter endpoint used in tests.
	testCustomEndpoint = "collector.internal:4318"
	// testHealthPath is a health-check path used in tests.
	testHealthPath = "/health"
	// testReadyPath is a readiness-check path used in tests.
	testReadyPath = "/ready"
	// testMetricsPath is a metrics endpoint path used in tests.
	testMetricsPath = "/metrics"
	// testSampleRateQuarter is a 25 percent sampling rate.
	testSampleRateQuarter = 0.25
	// testSampleRateHalf is a 50 percent sampling rate.
	testSampleRateHalf = 0.5
	// testSampleRateHigh is a 75 percent sampling rate.
	testSampleRateHigh = 0.75
)

// TestDefaultConfig verifies DefaultConfig constructor outputs expected values.
func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	require.NotNil(t, cfg)
	verifyDefaultConfig(t, cfg)
	assert.NoError(t, cfg.Validate())
}

// TestSetDefaults verifies SetDefaults resets config fields to defaults.
func TestSetDefaults(t *testing.T) {
	cfg := &Config{
		Enabled:     false,
		ServiceName: "custom",
		Endpoint:    "custom:4317",
		Protocol:    ProtocolHTTP,
		Insecure:    false,
		SampleRate:  testSampleRateQuarter,
		SkipPaths:   []string{"/a"},
	}
	cfg.SetDefaults()
	verifyDefaultConfig(t, cfg)
}

// unsetEnv unsets an environment variable and restores it during test cleanup.
func unsetEnv(t *testing.T, key string) {
	t.Helper()

	if val, ok := os.LookupEnv(key); ok {
		require.NoError(t, os.Unsetenv(key))
		t.Cleanup(func() {
			require.NoError(t, os.Setenv(key, val))
		})
	}
}

// clearEnv clears all OpenTelemetry environment variables.
func clearEnv(t *testing.T) {
	t.Helper()

	for _, key := range []string{
		testEnvEnabled,
		testEnvServiceName,
		testEnvEndpoint,
		testEnvProtocol,
		testEnvInsecure,
		testEnvSampleRate,
		testEnvSkipPaths,
	} {
		unsetEnv(t, key)
	}
}

// verifyDefaultConfig asserts default configuration values.
func verifyDefaultConfig(t *testing.T, cfg *Config) {
	t.Helper()
	assert.True(t, cfg.Enabled)
	assert.Equal(t, testServiceName, cfg.ServiceName)
	assert.Equal(t, testDefaultEndpoint, cfg.Endpoint)
	assert.Equal(t, ProtocolGRPC, cfg.Protocol)
	assert.True(t, cfg.Insecure)
	assert.Equal(t, DefaultSampleRate, cfg.SampleRate)
	assert.Nil(t, cfg.SkipPaths)
	assert.True(t, cfg.IsGRPC())
	assert.False(t, cfg.IsHTTP())
}
