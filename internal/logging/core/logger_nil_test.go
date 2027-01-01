/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLogger_Slog_And_NilSafety(t *testing.T) {
	// False positive: passing and exercising nil Logger is intentional nil-safety coverage;
	// proof: TestLogger_Slog_And_NilSafety in logger_nil_test.go.
	var nilLogger *Logger

	verifyNilLoggerProperties(t, nilLogger)
	exerciseNilSimpleLogs(nilLogger)
	exerciseNilContextLogs(t.Context(), nilLogger)

	l := New()
	assert.Equal(t, l.Logger, l.Slog())
	assert.NotNil(t, l.Handler())
	assert.NoError(t, l.Close())
}

func TestLogger_NilContext_Safe(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := NewJSON(buf, config.LevelTrace)

	var nilCtx context.Context

	logger.TraceContext(nilCtx, "trace msg")
	logger.DebugContext(nilCtx, "debug msg")
	logger.InfoContext(nilCtx, "info msg")
	logger.WarnContext(nilCtx, "warn msg")
	logger.ErrorContext(nilCtx, "error msg")

	lines := strings.Split(strings.TrimSpace(buf.String()), testNewline)
	assert.Len(t, lines, testFiveCount)
}

// exerciseNilContextLogs calls the context-aware methods on a nil logger.
func exerciseNilContextLogs(ctx context.Context, nilLogger *Logger) {
	nilLogger.TraceContext(ctx, testMsg)
	nilLogger.DebugContext(ctx, testMsg)
	nilLogger.InfoContext(ctx, testMsg)
	nilLogger.WarnContext(ctx, testMsg)
	nilLogger.ErrorContext(ctx, testMsg)
	nilLogger.FatalContext(ctx, testMsg)
	nilLogger.Log(ctx, config.SlogLevelInfo, testMsg)
	nilLogger.LogAttrs(ctx, config.SlogLevelInfo, testMsg)
}

// exerciseNilSimpleLogs calls the convenience methods on a nil logger.
func exerciseNilSimpleLogs(nilLogger *Logger) {
	nilLogger.Trace(testMsg)
	nilLogger.Debug(testMsg)
	nilLogger.Info(testMsg)
	nilLogger.Warn(testMsg)
	nilLogger.Error(testMsg)
	nilLogger.Fatal(testMsg)
}

// verifyNilLoggerProperties checks accessor, lifecycle, and derived logger behavior for nil.
func verifyNilLoggerProperties(t *testing.T, nilLogger *Logger) {
	t.Helper()
	assert.NotNil(t, nilLogger.Slog())
	assert.Nil(t, nilLogger.Handler())
	assert.NotNil(t, nilLogger.ExitFunc())
	nilLogger.SetExitFunc(nil)
	require.NoError(t, nilLogger.Close())
	assert.Nil(t, nilLogger.With("k", "v"))
	assert.Nil(t, nilLogger.WithGroup("grp"))
}
