// This is the text that must appear at the top of source files.

package client

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
)

var (
	// errStorageNetworkTimeout is the failure logged by the in-process test.
	errStorageNetworkTimeout = errors.New("storage network timeout")
)

// TestHandleConnectionErrorLogsGCP checks a captured structured failure record.
func TestHandleConnectionErrorLogsGCP(t *testing.T) {
	assertStorageConnectionFailureGCP(t)
}

// TestStorageLifecycleLogsGCP verifies the initialization and completion records.
func TestStorageLifecycleLogsGCP(t *testing.T) {
	entries := captureStorageLifecycleLogsGCP(t, gcpStorageTestConfig())
	assertStorageInitEntryGCP(t, findStorageLog(entries, msgStorageInit))
	assertStorageCompleteEntryGCP(t, findStorageLog(entries, msgStorageComplete))
}

// assertStorageConnectionFailureGCP captures and validates a failure log.
func assertStorageConnectionFailureGCP(t *testing.T) {
	t.Helper()

	entry := captureStorageConnectionFailureGCP(t)
	assertStorageConnectionFailureEntry(t, entry)
}

// captureStorageConnectionFailureGCP intercepts the exit and returns the failure entry.
func captureStorageConnectionFailureGCP(t *testing.T) map[string]any {
	t.Helper()

	var buf bytes.Buffer

	setupStorageGCPTestLogger(t, &buf)

	previousExit := SetExitFunc(func(int) {})
	t.Cleanup(func() { SetExitFunc(previousExit) })

	require.ErrorIs(t, handleConnectionError(t.Context(), errStorageNetworkTimeout), errStorageNetworkTimeout)

	return findStorageLog(parseStorageLogs(t, buf.Bytes()), msgStorageFail)
}

// assertStorageConnectionFailureEntry verifies the error and abnormal exit fields.
func assertStorageConnectionFailureEntry(t *testing.T, entry map[string]any) {
	t.Helper()

	require.NotNil(t, entry)
	assertStorageGCPTimestamp(t, entry)
	assertStorageGCPSeverity(t, entry, "ERROR")
	assert.Equal(t, msgStorageFail, entry["message"])
	assert.Equal(t, "storage network timeout", entry["error"])
	assert.Equal(t, "ExitAbnormal", entry["exit_flag"])
}

// captureStorageLifecycleLogsGCP initializes a client and returns its log entries.
// Credentials must not be present in the captured output.
func captureStorageLifecycleLogsGCP(t *testing.T, cfg *config.Config) []map[string]any {
	t.Helper()

	isolateAWSEnv(t)

	var buf bytes.Buffer

	setupStorageGCPTestLogger(t, &buf)

	_, err := ConnectWithConfig(t.Context(), cfg, WithSkipProbe(true))
	require.NoError(t, err)
	assert.NotContains(t, buf.String(), cfg.AccessKeyID)
	assert.NotContains(t, buf.String(), cfg.SecretAccessKey)

	return parseStorageLogs(t, buf.Bytes())
}
