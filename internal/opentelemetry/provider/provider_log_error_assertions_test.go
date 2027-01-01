// This is the text that must appear at the top of source files.

package provider

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/opentelemetry/config"
)

// assertDisabledProviderLogs captures and verifies logs for disabled telemetry.
func assertDisabledProviderLogs(t *testing.T, mode providerLogMode) {
	t.Helper()

	entries, err := captureProviderLogEntries(t, &config.Config{Enabled: false}, mode)
	require.NoError(t, err)
	assertDisabledProviderEntries(t, entries, mode.levelKey)
}

// assertDisabledProviderEntries checks the fallback and completion entries.
func assertDisabledProviderEntries(t *testing.T, entries []map[string]any, levelKey string) {
	t.Helper()
	assertDisabledEntry(t, findEntry(entries, msgDisabled), levelKey)
	assertDisabledEntry(t, findEntry(entries, msgProvComplete), levelKey)
}

// assertDisabledEntry checks the level and disabled flag of a lifecycle entry.
func assertDisabledEntry(t *testing.T, entry map[string]any, levelKey string) {
	t.Helper()
	require.NotNil(t, entry)
	assert.Equal(t, levelInfo, entry[levelKey])
	assert.Equal(t, false, entry["enabled"])
}

// assertProviderValidationFailure verifies the error and logs for invalid configuration.
func assertProviderValidationFailure(t *testing.T, mode providerLogMode) {
	t.Helper()

	cfg := &config.Config{ServiceName: "test-service", Protocol: config.ProtocolGRPC, Enabled: true}
	entries, err := captureProviderLogEntries(t, cfg, mode)
	require.Error(t, err)
	assertProviderValidationFailureEntry(t, findEntry(entries, msgValFail), mode.levelKey)
}

// assertProviderValidationFailureEntry checks the error level and error detail.
func assertProviderValidationFailureEntry(t *testing.T, entry map[string]any, levelKey string) {
	t.Helper()
	require.NotNil(t, entry)
	assert.Equal(t, levelError, entry[levelKey])
	assert.NotEmpty(t, entry["error"])
}
