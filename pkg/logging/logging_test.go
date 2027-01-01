/*
This is the text that must appear at the top of source files.
*/

package logging_test

import (
	"bytes"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
	"github.com/nawaphonOHM/whatever/v3/pkg/logging"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestLevel_Constants verifies the public level strings and their slog mappings.
// The table includes every supported level, including fatal.
func TestLevel_Constants(t *testing.T) {
	tests := []struct {
		name     string
		level    logging.Level
		expected string
	}{
		{"Trace", logging.LevelTrace, testLevelTrace},
		{"Debug", logging.LevelDebug, testLevelDebug},
		{"Info", logging.LevelInfo, testLevelInfo},
		{"Warn", logging.LevelWarn, testLevelWarn},
		{"Error", logging.LevelError, testLevelError},
		{"Fatal", logging.LevelFatal, testLevelFatal},
	}

	for i := range tests {
		tt := &tests[i]
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, string(tt.level))
			assert.Equal(t, tt.expected, tt.level.String())

			slogLvl, err := tt.level.SlogLevel()
			require.NoError(t, err)
			assert.NotEmpty(t, slogLvl.String())
		})
	}
}

// TestLogging_SeverityFunctions checks the messages and attributes for each severity.
// Trace-level capture ensures no nonfatal entry is filtered out.
func TestLogging_SeverityFunctions(t *testing.T) {
	buf := new(bytes.Buffer)
	cleanup := core.CaptureLogs(buf, logging.LevelTrace)

	defer cleanup()

	emitSeverityLogs()
	verifySeverityEntries(t, parseJSONLogs(t, buf.Bytes()))
}

// TestLogging_Flush verifies buffered logs remain available after flushing.
// Capture is restored when the test returns.
func TestLogging_Flush(t *testing.T) {
	buf := new(bytes.Buffer)
	cleanup := core.CaptureLogs(buf, logging.LevelInfo)

	defer cleanup()

	logging.Info("test flush message", "key_f", "val_f")
	logging.Flush()

	entries := parseJSONLogs(t, buf.Bytes())
	require.Len(t, entries, 1)
	assert.Equal(t, "test flush message", entries[0][testKeyMsg])
	assert.Equal(t, "val_f", entries[0]["key_f"])
}

// emitSeverityLogs logs once at each nonfatal severity.
func emitSeverityLogs() {
	logging.Trace("trace message", "key_t", "val_t")
	logging.Debug("debug message", "key_d", "val_d")
	logging.Info("info message", "key_i", "val_i")
	logging.Warn("warn message", "key_w", "val_w")
	logging.Error("error message", "key_e", "val_e")
}

// verifyTraceDebugInfo checks the first three severity entries and their attributes.
func verifyTraceDebugInfo(t *testing.T, entries []map[string]any) {
	t.Helper()
	assert.Equal(t, testLevelTrace, entries[0][testKeyLevel])
	assert.Equal(t, "trace message", entries[0][testKeyMsg])
	assert.Equal(t, "val_t", entries[0]["key_t"])

	assert.Equal(t, testLevelDebug, entries[1][testKeyLevel])
	assert.Equal(t, "debug message", entries[1][testKeyMsg])
	assert.Equal(t, "val_d", entries[1]["key_d"])

	assert.Equal(t, testLevelInfo, entries[2][testKeyLevel])
	assert.Equal(t, "info message", entries[2][testKeyMsg])
	assert.Equal(t, "val_i", entries[2]["key_i"])
}

// verifyWarnError checks the warning and error entries and their attributes.
func verifyWarnError(t *testing.T, entries []map[string]any) {
	t.Helper()
	assert.Equal(t, testLevelWarn, entries[testIndexThree][testKeyLevel])
	assert.Equal(t, "warn message", entries[testIndexThree][testKeyMsg])
	assert.Equal(t, "val_w", entries[testIndexThree]["key_w"])

	assert.Equal(t, testLevelError, entries[testIndexFour][testKeyLevel])
	assert.Equal(t, "error message", entries[testIndexFour][testKeyMsg])
	assert.Equal(t, "val_e", entries[testIndexFour]["key_e"])
}

// verifySeverityEntries checks the complete set of nonfatal severity entries.
func verifySeverityEntries(t *testing.T, entries []map[string]any) {
	t.Helper()

	require.Len(t, entries, testCountFive)
	verifyTraceDebugInfo(t, entries)
	verifyWarnError(t, entries)
}
