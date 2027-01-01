/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"bytes"
	"context"
	"log/slog"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	// A lifecycleTrackingCloser records when and how often the logger closes its output.
	lifecycleTrackingCloser struct {
		bytes.Buffer
		closeCount int
		isClosed   bool
	}

	// A dummyErrorCloser simulates an output stream that fails on close.
	dummyErrorCloser struct {
		bytes.Buffer
	}

	// A dummyCloseError represents the failure returned by dummyErrorCloser.
	dummyCloseError struct{}
)

// Close records a close without discarding the captured log output.
func (tc *lifecycleTrackingCloser) Close() error {
	tc.closeCount++

	tc.isClosed = true

	return nil
}

// Close returns a synthetic error for close-error handling tests.
func (*dummyErrorCloser) Close() error {
	return dummyCloseError{}
}

// Error returns the synthetic close failure message.
func (dummyCloseError) Error() string {
	return "err close"
}

func TestGlobalLogger_SingletonResourceProof(t *testing.T) {
	defer ResetDefault()

	// Global wrappers borrow the singleton; only ResetDefault should close it.
	tc := &lifecycleTrackingCloser{}
	l := NewJSON(tc, config.LevelTrace)
	require.NotNil(t, l.closer)
	SetDefault(l)

	emitGlobalLoggingCalls(t.Context())
	assertCloserState(t, tc, false, 0)

	ResetDefault()
	assertCloserState(t, tc, true, 1)
}

func TestClosePreviousLogger_NilAndErrorSafety(t *testing.T) {
	assert.NotPanics(t, func() { closePreviousLogger(nil) })
	assert.NotPanics(t, func() { closePreviousLogger(&Logger{}) })

	errCloser := &dummyErrorCloser{}
	errLogger := NewJSON(errCloser, config.LevelInfo)
	assert.NotPanics(t, func() { closePreviousLogger(errLogger) })
}

// emitGlobalLoggingCalls exercises global wrappers while they borrow the default logger.
func emitGlobalLoggingCalls(ctx context.Context) {
	Trace("msg trace")
	TraceContext(ctx, "msg trace ctx")
	Debug("msg debug")
	Info("msg info")
	Warn("msg warn")
	Error("msg error")
	Log(ctx, slog.LevelInfo, "msg log")
	LogAttrs(ctx, slog.LevelWarn, "msg log attrs", slog.String("k", "v"))
}

// assertCloserState checks whether and how often the tracked output was closed.
func assertCloserState(t *testing.T, tc *lifecycleTrackingCloser, closed bool, count int) {
	t.Helper()
	assert.Equal(t, closed, tc.isClosed)
	assert.Equal(t, count, tc.closeCount)
}
