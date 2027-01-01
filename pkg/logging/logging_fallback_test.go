/*
This is the text that must appear at the top of source files.
*/

package logging_test

import (
	"bytes"
	"context"
	"log/slog"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
	"github.com/nawaphonOHM/whatever/v3/pkg/logging"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestLogging_LogAndLogAttrs checks generic messages and structured attributes.
// It covers both the key-value and [slog.Attr] logging APIs.
func TestLogging_LogAndLogAttrs(t *testing.T) {
	buf := new(bytes.Buffer)
	cleanup := core.CaptureLogs(buf, logging.LevelTrace)

	defer cleanup()

	ctx := t.Context()
	logging.Log(ctx, logging.LevelWarn, "generic log warn", "k1", "v1")
	logging.LogAttrs(ctx, logging.LevelError, "generic log attrs", slog.String(testKeyAttr, "attr_v"))

	verifyLogAndLogAttrsEntries(t, parseJSONLogs(t, buf.Bytes()))
}

// TestLogging_LogInvalidLevelFallback verifies invalid levels become info.
// Both generic logging entry points must retain the message and attributes.
func TestLogging_LogInvalidLevelFallback(t *testing.T) {
	buf := new(bytes.Buffer)
	cleanup := core.CaptureLogs(buf, logging.LevelDebug)

	defer cleanup()

	ctx := t.Context()
	invalidLvl := logging.Level("INVALID_LEVEL")
	logging.Log(ctx, invalidLvl, "fallback message")
	logging.LogAttrs(ctx, invalidLvl, "fallback attrs", slog.Int(testKeyNumber, testAnswerInt))

	verifyFallbackEntries(t, parseJSONLogs(t, buf.Bytes()))
}

// TestLogging_NilContextSafety exercises every context-aware entry point with nil.
// All seven calls must return normally and emit a log entry.
func TestLogging_NilContextSafety(t *testing.T) {
	buf := new(bytes.Buffer)
	cleanup := core.CaptureLogs(buf, logging.LevelTrace)

	defer cleanup()

	var nilCtx context.Context

	assert.NotPanics(t, func() {
		emitNilContextLogs(nilCtx)
	})

	assert.Len(t, parseJSONLogs(t, buf.Bytes()), testCountSeven)
}

// verifyLogAndLogAttrsEntries checks the generic log and attribute entries.
func verifyLogAndLogAttrsEntries(t *testing.T, entries []map[string]any) {
	t.Helper()
	require.Len(t, entries, 2)
	assert.Equal(t, testLevelWarn, entries[0][testKeyLevel])
	assert.Equal(t, "generic log warn", entries[0][testKeyMsg])
	assert.Equal(t, "v1", entries[0]["k1"])
	assert.Equal(t, testLevelError, entries[1][testKeyLevel])
	assert.Equal(t, "generic log attrs", entries[1][testKeyMsg])
	assert.Equal(t, "attr_v", entries[1][testKeyAttr])
}

// verifyFallbackEntries checks that invalid levels fall back to info.
func verifyFallbackEntries(t *testing.T, entries []map[string]any) {
	t.Helper()
	require.Len(t, entries, 2)
	assert.Equal(t, testLevelInfo, entries[0][testKeyLevel])
	assert.Equal(t, "fallback message", entries[0][testKeyMsg])
	assert.Equal(t, testLevelInfo, entries[1][testKeyLevel])
	assert.Equal(t, "fallback attrs", entries[1][testKeyMsg])
	assert.InDelta(t, float64(testAnswerInt), entries[1][testKeyNumber], 0)
}

// emitNilContextLogs exercises each context-aware function with a nil context.
func emitNilContextLogs(ctx context.Context) {
	logging.TraceContext(ctx, "trace nil ctx")
	logging.DebugContext(ctx, "debug nil ctx")
	logging.InfoContext(ctx, "info nil ctx")
	logging.WarnContext(ctx, "warn nil ctx")
	logging.ErrorContext(ctx, "error nil ctx")
	logging.Log(ctx, logging.LevelInfo, "log nil ctx")
	logging.LogAttrs(ctx, logging.LevelInfo, "logattrs nil ctx")
}
