/* This is the text that must appear at the top of source files. */

package central

import (
	"bytes"
	"log/slog"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/callstack"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// Queue capacity used by test workers.
	testBufferSize = 100
	// Line number of the synthetic stack frame.
	testFrameLine = 88
	// Key identifying a logging component.
	testKeyComponent = "component"
	// Key identifying a logger.
	testKeyName = "name"
	// Key identifying a scoped logger.
	testKeyScoped = "scoped"
	// Key for the additional test field.
	testKeyExtra = "extra"
)

func TestWorker_AsyncDelivery(t *testing.T) {
	buf := &bytes.Buffer{}
	w := newTestWorker(t, newJSONLogger(buf), nil)
	ok := w.Enqueue(&LogEvent{Message: "async event test", Level: slog.LevelInfo,
		Attrs: []slog.Attr{slog.String(testKeyComponent, "test")}, Timestamp: time.Now()})
	assert.True(t, ok)
	w.Flush()
	assertAsyncOutput(t, buf.String())
}

func TestWorker_ExitGraceful(t *testing.T) {
	buf := &bytes.Buffer{}

	var exitCode atomic.Int64

	w := newTestWorker(t, newJSONLogger(buf), func(code int) { exitCode.Store(int64(code)) })
	w.Exit(t.Context(), "graceful shutdown", ExitGraceful, nil, nil)
	assert.Equal(t, int64(0), exitCode.Load())
	assert.Contains(t, buf.String(), "graceful shutdown")
	assert.Contains(t, buf.String(), `"exit_flag":"ExitGraceful"`)
}

func TestWorker_ExitAbnormal_WithCallStack(t *testing.T) {
	buf := &bytes.Buffer{}

	var exitCode atomic.Int64

	worker := newTestWorker(t, newJSONLogger(buf), func(code int) { exitCode.Store(int64(code)) })
	stack := callstack.New()
	stack.Push(&callstack.Frame{
		Function: "failingOperation",
		Package:  "testpkg",
		File:     "test.go",
		Line:     testFrameLine,
	})

	testErr := net.ErrClosed
	worker.Exit(t.Context(), "fatal connection error", ExitAbnormal, testErr, stack)

	assert.Equal(t, int64(1), exitCode.Load())
	assertAbnormalOutput(t, buf.String())
	assertCallstackRecord(t, buf.String())
}

// newTestWorker starts an asynchronous worker and closes it during test cleanup.
func newTestWorker(t *testing.T, logger *slog.Logger, exitFunc func(int)) *Worker {
	t.Helper()

	w := New(logger, testBufferSize, exitFunc)
	w.Start()
	t.Cleanup(func() { require.NoError(t, w.Close()) })

	return w
}

// newJSONLogger captures JSON records at debug level and above in buf.
func newJSONLogger(buf *bytes.Buffer) *slog.Logger {
	handler := slog.NewJSONHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug})
	return slog.New(handler)
}

// assertAsyncOutput checks the message and attributes of the delivered event.
func assertAsyncOutput(t *testing.T, out string) {
	t.Helper()
	assert.Contains(t, out, "async event test")
	assert.Contains(t, out, `"component":"test"`)
	assert.Contains(t, out, `"level":"INFO"`)
}

// assertAbnormalOutput checks the abnormal exit and stack records.
func assertAbnormalOutput(t *testing.T, out string) {
	t.Helper()
	assert.Contains(t, out, "fatal connection error")
	assert.Contains(t, out, `"exit_flag":"ExitAbnormal"`)
	assert.Contains(t, out, net.ErrClosed.Error())
	assert.Contains(t, out, "Call stack snapshot")
	assert.Contains(t, out, "testpkg.failingOperation")
}
