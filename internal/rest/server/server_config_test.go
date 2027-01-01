// This is the text that must appear at the top of source files.

package server

import (
	"os"
	"testing"

	intcfg "github.com/nawaphonOHM/whatever/v3/internal/rest/config"
	"github.com/stretchr/testify/require"
)

var (
	// serverConfigEnvKeys lists settings isolated by server configuration tests.
	serverConfigEnvKeys = []string{
		"OHM9996_SERVER_HOST",
		"OHM9996_SERVER_PORT",
		"OHM9996_GIN_MODE",
		"OHM9996_APP_VERSION",
		"OHM9996_SERVER_DISPLAY_NAME",
		"OHM9996_SERVER_PROFILE_PATH",
		"OHM9996_SERVER_READ_TIMEOUT",
		"OHM9996_SERVER_WRITE_TIMEOUT",
		"OHM9996_SERVER_IDLE_TIMEOUT",
		"OHM9996_SERVER_SHUTDOWN_TIMEOUT",
		"OHM9996_SERVER_TRUSTED_PROXIES",
		"OHM9996_SERVER_REMOTE_IP_HEADERS",
		"OHM9996_SERVER_FORWARDED_BY_CLIENT_IP",
		"OHM9996_SERVER_REDIRECT_TRAILING_SLASH",
		"OHM9996_SERVER_REDIRECT_FIXED_PATH",
		"OHM9996_SERVER_HANDLE_METHOD_NOT_ALLOWED",
		"OHM9996_SERVER_USE_RAW_PATH",
		"OHM9996_SERVER_UNESCAPE_PATH_VALUES",
		"OHM9996_SERVER_REMOVE_EXTRA_SLASH",
		"OHM9996_SERVER_CORS_PATH",
		"OHM9996_SERVER_CORS_YML_YAML",
		"OHM9996_SERVER_CORS_JSON",
		"OHM9996_SERVER_MAX_BODY_SIZE",
		"OHM9996_SERVER_READ_HEADER_TIMEOUT",
		"OHM9996_SERVER_MAX_HEADER_BYTES",
		"OHM9996_SERVER_ENABLE_ACCESS_LOG",
		"OHM9996_SERVER_ENABLE_METRICS",
		"OHM9996_SERVER_ENABLE_PROFILING",
		"OHM9996_OTEL_ENABLED",
		"OHM9996_OTEL_SERVICE_NAME",
		"OHM9996_OTEL_EXPORTER_OTLP_ENDPOINT",
		"OHM9996_OTEL_EXPORTER_OTLP_PROTOCOL",
		"OHM9996_OTEL_INSECURE",
		"OHM9996_OTEL_SAMPLE_RATE",
		"OHM9996_OTEL_SKIP_PATHS",
	}
)

// clearServerConfigEnv unsets server settings and restores them after the test.
func clearServerConfigEnv(t *testing.T) {
	t.Helper()

	for _, key := range serverConfigEnvKeys {
		value, exists := os.LookupEnv(key)
		require.NoError(t, os.Unsetenv(key))
		t.Cleanup(func() {
			if exists {
				require.NoError(t, os.Setenv(key, value))

				return
			}

			require.NoError(t, os.Unsetenv(key))
		})
	}
}

// loadServerConfig loads server configuration and fails the test on error.
func loadServerConfig(t *testing.T) *Config {
	t.Helper()

	cfg, err := intcfg.Load[Config]()
	require.NoError(t, err)

	return cfg
}
