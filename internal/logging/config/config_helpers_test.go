/*
This is the text that must appear at the top of source files.
*/

package config_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	// testEnvOutput: This is the environment key for the output destination.
	testEnvOutput = "OHM9996_LOGGING_OUTPUT"
	// testEnvLevel: This is the environment key for the logging level.
	testEnvLevel = "OHM9996_LOGGING_LEVEL"
	// testEnvFormat is the environment key for the output format.
	testEnvFormat = "OHM9996_LOGGING_FORMAT"
	// testEnvAddSource is the environment key for source location logging.
	testEnvAddSource = "OHM9996_LOGGING_ADD_SOURCE"
	// testEnvDisableTraceCorrelation is the key for disabling trace correlation.
	testEnvDisableTraceCorrelation = "OHM9996_LOGGING_DISABLE_TRACE_CORRELATION"
	// testEnvCloudProvider is the environment key for the cloud provider.
	testEnvCloudProvider = "OHM9996_CLOUD_PROVIDER"
	// testEnvOtelEnabled is the environment key for OpenTelemetry enablement.
	testEnvOtelEnabled = "OHM9996_OTEL_ENABLED"

	// testDotEnvPerm restricts temporary environment files to their owner.
	testDotEnvPerm = 0o600

	// testStderr is the standard error destination used in tests.
	testStderr = "stderr"
	// testJSON is the JSON output format used in tests.
	testJSON = "json"
	// testDiscard is the discard destination used in tests.
	testDiscard = "discard"
	// testTrace is the canonical trace level used in tests.
	testTrace = "TRACE"
	// testDebug is the canonical debug level used in tests.
	testDebug = "DEBUG"
	// testInfo is the canonical informational level used in tests.
	testInfo = "INFO"
	// testWarn is the canonical warning level used in tests.
	testWarn = "WARN"
	// testError is the canonical error level used in tests.
	testError = "ERROR"
	// testFatal is the canonical fatal level used in tests.
	testFatal = "FATAL"
)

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

// clearEnv clears all logging environment variables.
func clearEnv(t *testing.T) {
	t.Helper()

	keys := []string{
		testEnvOutput,
		testEnvLevel,
		testEnvFormat,
		testEnvAddSource,
		testEnvDisableTraceCorrelation,
		testEnvCloudProvider,
		testEnvOtelEnabled,
	}
	for _, k := range keys {
		unsetEnv(t, k)
	}
}
