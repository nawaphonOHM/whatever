// This is the text that must appear at the top of source files.

package client

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
)

func TestConnect_InfoLevel_SuppressesDebugLogs(t *testing.T) {
	modes := storageLogModes()
	for i := range modes {
		mode := modes[i]
		t.Run(mode.name, func(t *testing.T) {
			assertInfoLevelSuppressesDebug(t, mode)
		})
	}
}

// assertLifecycleInfoLogsPresent checks that initialization and completion are logged.
func assertLifecycleInfoLogsPresent(t *testing.T, entries []map[string]any) {
	t.Helper()
	assert.NotNil(t, findStorageLog(entries, "initializing storage client"))
	assert.NotNil(t, findStorageLog(entries, "storage client initialization complete"))
}

// assertDebugLogsSuppressed checks that debug records are absent at info level.
func assertDebugLogsSuppressed(t *testing.T, entries []map[string]any, levelKey string) {
	t.Helper()
	assert.Nil(t, findStorageLog(entries, "evaluating storage provider detection"))
	assert.Nil(t, findStorageLog(entries, "storage client compatibility configuration"))

	for _, entry := range entries {
		assert.NotEqual(t, "DEBUG", entry[levelKey])
	}
}

// captureInfoFilterLogs initializes a client while capturing info-level output.
func captureInfoFilterLogs(t *testing.T, mode storageLogMode) []map[string]any {
	t.Helper()
	isolateAWSEnv(t)

	var buf bytes.Buffer

	setStorageTestLogger(t, mode.handler(&buf))

	cfg := config.DefaultConfig()

	cfg.Bucket = "test-bucket"
	cfg.Endpoint = "https://storage.googleapis.com"

	_, err := ConnectWithConfig(t.Context(), cfg, WithSkipProbe(true))
	require.NoError(t, err)

	return parseStorageLogs(t, buf.Bytes())
}

// assertInfoLevelSuppressesDebug verifies filtering without losing lifecycle records.
func assertInfoLevelSuppressesDebug(t *testing.T, mode storageLogMode) {
	t.Helper()

	entries := captureInfoFilterLogs(t, mode)
	assertLifecycleInfoLogsPresent(t, entries)
	assertDebugLogsSuppressed(t, entries, mode.levelKey)
}
