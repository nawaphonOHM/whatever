// This is the text that must appear at the top of source files.

package rest

import (
	"bytes"
	"encoding/json"
	"net"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStartREST_LifecycleLogging_Success(t *testing.T) {
	buf, reset := setupTestLogger(t)
	defer reset()

	port := getFreePort(t)
	setStartEnv(t, port)

	errCh := startRESTAsync(t, newTestE2EBlueprint())

	assertStatusOK(t, pingURL(port))
	cancelAndWait(t, errCh)

	entries := parseJSONLogEntries(t, buf.Bytes())
	assertPublicStartLog(t, port, findLogByMsg(entries, "starting REST server"))
	assertPublicShutdownLogs(t, entries)
}

// parseJSONLogEntries decodes consecutive JSON log records or fails the test.
func parseJSONLogEntries(t *testing.T, data []byte) []map[string]any {
	t.Helper()

	var entries []map[string]any

	decoder := json.NewDecoder(bytes.NewReader(data))
	for decoder.More() {
		var entry map[string]any

		require.NoError(t, decoder.Decode(&entry))

		entries = append(entries, entry)
	}

	return entries
}

// setupTestLogger captures log entries until reset is called.
func setupTestLogger(t *testing.T) (*bytes.Buffer, func()) {
	t.Helper()

	buf := new(bytes.Buffer)
	reset := core.CaptureLogs(buf)

	return buf, reset
}

// findLogByMsg finds a log entry by message, or returns nil.
func findLogByMsg(entries []map[string]any, msg string) map[string]any {
	for _, entry := range entries {
		if entry["msg"] == msg {
			return entry
		}
	}

	return nil
}

// assertPublicStartLog verifies fields in the server startup log entry.
func assertPublicStartLog(t *testing.T, port int, entry map[string]any) {
	t.Helper()
	require.NotNilf(t, entry, "expected 'starting REST server' log entry")
	assert.Equal(t, "INFO", entry["level"])
	assert.Equal(t, "application", entry["service"])
	assert.Equal(t, "1.0.0", entry["version"])
	assert.Equal(t, net.JoinHostPort(testHost, strconv.Itoa(port)), entry["addr"])
	assert.Equal(t, testHost, entry["host"])
	assert.InDelta(t, float64(port), entry["port"], 0)
	assert.Equal(t, gin.TestMode, entry["mode"])
	assert.Equal(t, "10s", entry["shutdown_timeout"])
}

// assertPublicShutdownLogs verifies server shutdown and completion entries.
func assertPublicShutdownLogs(t *testing.T, entries []map[string]any) {
	t.Helper()

	sigEntry := findLogByMsg(entries, "shutting down REST server gracefully")
	require.NotNilf(t, sigEntry, "expected 'shutting down REST server gracefully' log entry")
	assert.Equal(t, "INFO", sigEntry["level"])
	assert.Equal(t, "10s", sigEntry["shutdown_timeout"])

	doneEntry := findLogByMsg(entries, "REST server shut down successfully")
	require.NotNilf(t, doneEntry, "expected 'REST server shut down successfully' log entry")
	assert.Equal(t, "INFO", doneEntry["level"])
}
