// This is the text that must appear at the top of source files.

package client

import (
	"bytes"
	"log"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/central"
	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
)

// validGCPSeverity reports whether a severity belongs to the GCP logging enum.
func validGCPSeverity(severity string) bool {
	severities := map[string]struct{}{
		"DEBUG": {}, "INFO": {}, "NOTICE": {}, "WARNING": {},
		"ERROR": {}, "CRITICAL": {}, "ALERT": {}, "EMERGENCY": {},
	}

	_, valid := severities[severity]

	return valid
}

// assertDefaultWorkerFollowsSlogDefault verifies that logger reset restores dynamic lookup.
func assertDefaultWorkerFollowsSlogDefault(t *testing.T) {
	t.Helper()

	var canaryBuf bytes.Buffer

	canaryLogger := slog.New(slog.NewTextHandler(&canaryBuf, nil))
	orig := slog.Default()

	slog.SetDefault(canaryLogger)
	assert.Equalf(
		t, canaryLogger, central.DefaultWorker().Logger(), "default worker must dynamically track slog.Default()",
	)

	slog.SetDefault(orig)
}

// setupStorageGCPTestLogger installs a GCP handler and restores all logging globals.
func setupStorageGCPTestLogger(t *testing.T, buf *bytes.Buffer) {
	t.Helper()

	origDefault, origWriter, origFlags := slog.Default(), log.Writer(), log.Flags()

	central.DefaultWorker().ResetLogger()
	slog.SetDefault(slog.New(core.NewGCPHandler(buf, nil)))
	log.SetOutput(buf)
	log.SetFlags(0)
	t.Cleanup(func() {
		slog.SetDefault(origDefault)
		log.SetOutput(origWriter)
		log.SetFlags(origFlags)
		central.DefaultWorker().ResetLogger()
		assertDefaultWorkerFollowsSlogDefault(t)
	})
}

// assertStorageGCPSeverity validates both the expected severity and the GCP enum.
func assertStorageGCPSeverity(t *testing.T, entry map[string]any, expected string) {
	t.Helper()

	sev, ok := entry[logFieldSeverity].(string)
	require.Truef(t, ok, "expected severity string, got %T: %v", entry[logFieldSeverity], entry[logFieldSeverity])
	assert.NotEqualf(t, "DEFAULT", sev, "GCP severity must not be DEFAULT")
	assert.Equal(t, expected, sev)
	assert.Truef(t, validGCPSeverity(sev), "severity %q is not in standard GCP severity enum", sev)
}

// assertStorageGCPTimestamp requires a valid UTC timestamp in the log entry.
func assertStorageGCPTimestamp(t *testing.T, entry map[string]any) {
	t.Helper()

	ts, ok := entry["timestamp"].(string)
	require.Truef(t, ok, "expected timestamp string, got %T: %v", entry["timestamp"], entry["timestamp"])

	parsed, err := time.Parse(time.RFC3339Nano, ts)
	require.NoErrorf(t, err, "timestamp %q is not valid RFC3339", ts)
	assert.Equalf(t, time.UTC, parsed.Location(), "timestamp location must be UTC")
}
