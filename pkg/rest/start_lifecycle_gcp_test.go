// This is the text that must appear at the top of source files.

package rest

import (
	"bytes"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStartREST_LifecycleLogging_GCPFormat(t *testing.T) {
	buf, reset := setupPublicGCPLogger(t)
	defer reset()

	port := getFreePort(t)
	setStartEnv(t, port)

	errCh := startRESTAsync(t, newTestE2EBlueprint())

	assertStatusOK(t, pingURL(port))
	cancelAndWait(t, errCh)

	entries := parseJSONLogEntries(t, buf.Bytes())
	assertPublicGCPStartLog(t, port, findPublicGCPLog(entries, "starting REST server"))
	assertPublicGCPShutdownLogs(t, entries)
}

// setupPublicGCPLogger captures GCP-formatted log entries until reset is called.
func setupPublicGCPLogger(t *testing.T) (*bytes.Buffer, func()) {
	t.Helper()

	buf := new(bytes.Buffer)
	handler := core.NewGCPHandler(buf, nil)
	reset := core.SetTestLogger(core.NewWithHandler(handler))

	return buf, reset
}

// findPublicGCPLog finds a GCP log entry by message, or returns nil.
func findPublicGCPLog(entries []map[string]any, msg string) map[string]any {
	for _, entry := range entries {
		if entry["message"] == msg {
			return entry
		}
	}

	return nil
}

// assertPublicGCPStartLog verifies fields in the GCP startup log entry.
func assertPublicGCPStartLog(t *testing.T, port int, entry map[string]any) {
	t.Helper()
	require.NotNilf(t, entry, "expected GCP 'starting REST server' log entry")
	assert.Equal(t, "INFO", entry["severity"])
	assert.Equal(t, "application", entry["service"])
	assert.Equal(t, "1.0.0", entry["version"])
	assert.Equal(t, testHost, entry["host"])
	assert.InDelta(t, float64(port), entry["port"], 0)
	assert.Equal(t, gin.TestMode, entry["mode"])
	assert.Equal(t, "10s", entry["shutdown_timeout"])
}

// assertPublicGCPShutdownLogs verifies GCP shutdown and completion entries.
func assertPublicGCPShutdownLogs(t *testing.T, entries []map[string]any) {
	t.Helper()

	sigEntry := findPublicGCPLog(entries, "shutting down REST server gracefully")
	require.NotNilf(t, sigEntry, "expected GCP 'shutting down REST server gracefully' log entry")
	assert.Equal(t, "INFO", sigEntry["severity"])
	assert.Equal(t, "10s", sigEntry["shutdown_timeout"])

	doneEntry := findPublicGCPLog(entries, "REST server shut down successfully")
	require.NotNilf(t, doneEntry, "expected GCP 'REST server shut down successfully' log entry")
	assert.Equal(t, "INFO", doneEntry["severity"])
}
