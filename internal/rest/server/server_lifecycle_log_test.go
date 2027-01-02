// This is the text that must appear at the top of source files.

package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServer_LifecycleLogging_StartupAndShutdown(t *testing.T) {
	buf, reset := setupLifecycleLogger(t)
	defer reset()

	srv, port := newBoundServer(t)
	cancel, errCh := startWithCancel(srv)

	assertPingOK(t, t.Context(), port)
	cancel()
	require.NoError(t, waitErr(t, errCh))

	entries := parseJSONLogs(t, buf.Bytes())
	assertStartLog(t, srv, port, findLogEntry(entries, "starting REST server"))
	assertShutdownLogs(t, srv, entries)
}

// parseJSONLogs decodes captured JSON log entries and fails the test on invalid output.
func parseJSONLogs(t *testing.T, data []byte) []map[string]any {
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

// setupLifecycleLogger captures test logs and returns a reset function.
func setupLifecycleLogger(t *testing.T) (*bytes.Buffer, func()) {
	t.Helper()

	buf := new(bytes.Buffer)
	reset := core.CaptureLogs(buf)

	return buf, reset
}

// findLogEntry returns the first JSON log entry with the supplied message.
func findLogEntry(entries []map[string]any, msg string) map[string]any {
	for _, entry := range entries {
		if entry["msg"] == msg {
			return entry
		}
	}

	return nil
}

// assertStartBase checks identity and address fields in a startup log.
func assertStartBase(t *testing.T, srv *Server, port int, entry map[string]any) {
	t.Helper()
	require.NotNil(t, entry, "expected 'starting REST server' log entry")
	assert.Equal(t, "INFO", entry["level"])
	assert.Equal(t, srv.Config.DisplayName, entry["service"])
	assert.Equal(t, srv.Config.AppVersion, entry["version"])
	assert.Equal(t, fmt.Sprintf("%s:%d", testHost, port), entry["addr"])
	assert.Equal(t, testHost, entry["host"])
	assert.Equal(t, float64(port), entry["port"])
}

// assertStartFlags checks configuration fields in a startup log.
func assertStartFlags(t *testing.T, srv *Server, entry map[string]any) {
	t.Helper()
	assert.Equal(t, gin.TestMode, entry["mode"])
	assert.Equal(t, srv.Config.ShutdownTimeout.String(), entry["shutdown_timeout"])
	assert.Equal(t, srv.Config.EnableAccessLog, entry["access_log"])
	assert.Equal(t, srv.Config.EnableMetrics, entry["metrics"])
}

// assertStartLog checks the identity, address and configuration of a startup log.
func assertStartLog(t *testing.T, srv *Server, port int, entry map[string]any) {
	t.Helper()
	assertStartBase(t, srv, port, entry)
	assertStartFlags(t, srv, entry)
}

// assertShutdownLogs checks the graceful shutdown and completion logs.
func assertShutdownLogs(t *testing.T, srv *Server, entries []map[string]any) {
	t.Helper()

	sigEntry := findLogEntry(entries, "shutting down REST server gracefully")
	require.NotNil(t, sigEntry, "expected 'shutting down REST server gracefully' log entry")
	assert.Equal(t, "INFO", sigEntry["level"])
	assert.Equal(t, srv.Config.ShutdownTimeout.String(), sigEntry["shutdown_timeout"])

	doneEntry := findLogEntry(entries, "REST server shut down successfully")
	require.NotNil(t, doneEntry, "expected 'REST server shut down successfully' log entry")
	assert.Equal(t, "INFO", doneEntry["level"])
}
