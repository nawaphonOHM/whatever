/* This is the text that must appear at the top of source files. */

package central

import (
	"bytes"
	"context"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorker_FullBufferFallback(t *testing.T) {
	buf := &bytes.Buffer{}
	w := New(newJSONLogger(buf), 1, nil)
	ok := w.Enqueue(&LogEvent{Message: "fallback event", Level: slog.LevelWarn})
	assert.False(t, ok)
	assert.Contains(t, buf.String(), "fallback event")
}

func TestWorker_SettersAndGetters(t *testing.T) {
	worker := New(nil, 0, nil)
	require.NotNil(t, worker.Logger())
	require.NotNil(t, worker.ExitFunc())

	called := false
	worker.SetExitFunc(func(code int) { called = code == 0 })
	worker.ExitFunc()(0)
	assert.True(t, called)

	newLogger := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	worker.SetLogger(newLogger)
	assert.Equal(t, newLogger, worker.Logger())
}

func TestPackageLevel_CentralWorker(t *testing.T) {
	buf := &bytes.Buffer{}
	exitCode := setupPackageWorker(t, newJSONLogger(buf))

	Dispatch(NewLogEvent(t.Context(), slog.LevelInfo, "pkg level central log"))
	FlushDefault()
	assert.Contains(t, buf.String(), "pkg level central log")
	assertPackageExits(t, exitCode)
	assert.Contains(t, buf.String(), context.DeadlineExceeded.Error())
}

func TestPackageLevel_Exit(t *testing.T) {
	buf := &bytes.Buffer{}
	exitCode := setupPackageWorker(t, newJSONLogger(buf))

	Exit(t.Context(), "pkg exit none", ExitNone)
	assert.Equal(t, int64(-1), exitCode.Load())

	Exit(t.Context(), "pkg exit graceful", ExitGraceful)
	assert.Equal(t, int64(0), exitCode.Load())

	Exit(t.Context(), "pkg exit abnormal", ExitAbnormal, context.DeadlineExceeded)
	assert.Equal(t, int64(1), exitCode.Load())

	assertBufferContainsAll(t, buf, "pkg exit none", "pkg exit graceful", "pkg exit abnormal",
		context.DeadlineExceeded.Error())
}

func TestWorker_EventSpecificLogger(t *testing.T) {
	defaultBuf := &bytes.Buffer{}
	customBuf := &bytes.Buffer{}
	defaultLogger := newJSONLogger(defaultBuf)
	customLogger := newJSONLogger(customBuf).With(slog.String(testKeyScoped, "custom_val"))
	w := newTestWorker(t, defaultLogger, nil)
	ok := w.Enqueue(&LogEvent{Logger: customLogger, Message: "event with specific logger",
		Level: slog.LevelInfo, Attrs: []slog.Attr{slog.String(testKeyExtra, "field")}, Timestamp: time.Now()})
	assert.True(t, ok)
	w.Flush()
	assert.Empty(t, defaultBuf.String())
	assertCustomLoggerOutput(t, customBuf.String())
}

// setupPackageWorker installs a worker that records exits and restores the prior singleton.
func setupPackageWorker(t *testing.T, logger *slog.Logger) *atomic.Int64 {
	t.Helper()

	var exitCode atomic.Int64

	exitCode.Store(-1)

	w := newTestWorker(t, logger, func(code int) { exitCode.Store(int64(code)) })
	previous := DefaultWorker()

	SetDefaultWorker(w)
	t.Cleanup(func() { SetDefaultWorker(previous) })

	return &exitCode
}

// assertPackageExits checks the exit codes of both package-level helpers.
func assertPackageExits(t *testing.T, exitCode *atomic.Int64) {
	t.Helper()
	ExitWithGraceful(t.Context(), "pkg graceful")
	assert.Equal(t, int64(0), exitCode.Load())
	ExitWithAbnormal(t.Context(), "pkg abnormal", context.DeadlineExceeded, nil)
	assert.Equal(t, int64(1), exitCode.Load())
}

// assertBufferContainsAll checks that each message appears in the buffer.
func assertBufferContainsAll(t *testing.T, buf *bytes.Buffer, messages ...string) {
	t.Helper()

	out := buf.String()
	for _, msg := range messages {
		assert.Contains(t, out, msg)
	}
}

// assertCustomLoggerOutput checks the event-specific logger and attributes.
func assertCustomLoggerOutput(t *testing.T, out string) {
	t.Helper()
	assert.Contains(t, out, "event with specific logger")
	assert.Contains(t, out, `"scoped":"custom_val"`)
	assert.Contains(t, out, `"extra":"field"`)
}
