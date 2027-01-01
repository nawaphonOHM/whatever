/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"bytes"
	"log/slog"
	"sync/atomic"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/central"
	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// The buffer capacity lets the shared-worker tests enqueue events asynchronously.
	testCoreWorkerBuffer = 100
)

func TestNewWithHandler(t *testing.T) {
	t.Run("valid handler", func(t *testing.T) {
		buf := &bytes.Buffer{}
		h := slog.NewJSONHandler(buf, nil)
		l := NewWithHandler(h)
		require.NotNil(t, l)

		l.Info("message via custom handler")

		logMap := parseJSONLog(t, buf.Bytes())
		assert.Equal(t, "message via custom handler", logMap[testMsg])
	})

	t.Run("nil handler defaults safely", func(t *testing.T) {
		l := NewWithHandler(nil)
		require.NotNil(t, l)
		assert.NotNil(t, l.Slog())
	})
}

func TestLogger_WithAndWithGroup(t *testing.T) {
	buf := &bytes.Buffer{}
	l := NewJSON(buf, config.LevelDebug)

	child := l.With("service", "billing").WithGroup("req")
	assert.Samef(t, l.Worker(), child.Worker(), "derived logger must share parent's worker instance")

	child.Debug("payment processed", "amount", testPaymentAmount)

	logMap := parseJSONLog(t, buf.Bytes())
	assert.Equal(t, "billing", logMap["service"])
	assertGroupedPayment(t, logMap)
}

func TestLogger_DerivedLogger_SharedWorker_AsyncFlush(t *testing.T) {
	buf, parent := newSharedWorkerLogger(t)
	child1 := parent.With("component", "auth")
	child2 := child1.WithGroup("session").With("user_id", "u-123")
	assert.Same(t, parent.Worker(), child1.Worker())
	assert.Same(t, parent.Worker(), child2.Worker())
	child2.Info("user logged in", "ip", "127.0.0.1")
	parent.Flush()
	assertSharedWorkerOutput(t, buf.String())
}

func TestLogger_DerivedLogger_Fatal(t *testing.T) {
	buf, parent, exitCode := newFatalTestLogger(t)
	child := parent.With("service", "orders")
	child.Fatal("database unreachable", "db", "primary")
	assert.Equal(t, int64(1), exitCode.Load())
	assertFatalOutput(t, buf.String())
}

// assertGroupedPayment checks the grouped numeric payment attribute.
func assertGroupedPayment(t *testing.T, logMap map[string]any) {
	t.Helper()

	reqMap, ok := logMap["req"].(map[string]any)
	require.True(t, ok)
	require.IsType(t, float64(0), reqMap["amount"])
	assert.InDelta(t, float64(testPaymentAmount), reqMap["amount"], 0)
}

// newSharedWorkerLogger starts a buffered worker and registers its cleanup with the test.
func newSharedWorkerLogger(t *testing.T) (*bytes.Buffer, *Logger) {
	t.Helper()

	buf := &bytes.Buffer{}
	h := slog.NewJSONHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug})
	worker := central.New(slog.New(h), testCoreWorkerBuffer, nil)
	worker.Start()
	t.Cleanup(func() { require.NoError(t, worker.Close()) })

	return buf, &Logger{Logger: slog.New(h), handler: h, worker: worker}
}

// newFatalTestLogger captures the fatal exit code without terminating the test process.
func newFatalTestLogger(t *testing.T) (*bytes.Buffer, *Logger, *atomic.Int64) {
	t.Helper()

	buf := &bytes.Buffer{}
	handler := slog.NewJSONHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug})

	var exitCode atomic.Int64

	worker := central.New(slog.New(handler), testCoreWorkerBuffer, func(code int) { exitCode.Store(int64(code)) })
	worker.Start()
	t.Cleanup(func() { require.NoError(t, worker.Close()) })

	logger := &Logger{Logger: slog.New(handler), handler: handler, worker: worker,
		exitFunc: func(code int) { exitCode.Store(int64(code)) }}

	return buf, logger, &exitCode
}

// assertSharedWorkerOutput checks the derived logger's message and grouped attributes.
func assertSharedWorkerOutput(t *testing.T, out string) {
	t.Helper()
	assert.Contains(t, out, "user logged in")
	assert.Contains(t, out, `"component":"auth"`)
	assert.Contains(t, out, `"session":{"user_id":"u-123","ip":"127.0.0.1"}`)
}

// assertFatalOutput checks the fatal message, attributes, and abnormal exit flag.
func assertFatalOutput(t *testing.T, out string) {
	t.Helper()
	assert.Contains(t, out, "database unreachable")
	assert.Contains(t, out, `"service":"orders"`)
	assert.Contains(t, out, `"db":"primary"`)
	assert.Contains(t, out, `"exit_flag":"ExitAbnormal"`)
}
