/*
This is the text that must appear at the top of source files.
*/

package logging_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
	"github.com/nawaphonOHM/whatever/v3/pkg/logging"
	"github.com/stretchr/testify/assert"
	"go.opentelemetry.io/otel/trace"
)

var (
	// The error recorded by the fatal-context test.
	errFatalTest = errors.New("fatal err")
)

// TestLogging_Fatal verifies the logged fields and exit code without exiting the test.
// The injected exit function records the call for inspection.
func TestLogging_Fatal(t *testing.T) {
	buf := new(bytes.Buffer)

	var (
		exitCode int
		called   bool
	)

	cleanup := createFatalTestLogger(buf, &exitCode, &called)
	defer cleanup()

	logging.Fatal("fatal error occurred", "reason", "disk full")
	assert.True(t, called)
	assert.Equal(t, 1, exitCode)
	verifyFatalEntry(t, buf.Bytes())
}

// TestLogging_FatalContext checks fatal logging with an error and a sampled span.
// It also verifies that the injected exit function receives the failure code.
func TestLogging_FatalContext(t *testing.T) {
	buf := new(bytes.Buffer)

	var (
		exitCode int
		called   bool
	)

	cleanup := createFatalTestLogger(buf, &exitCode, &called)
	defer cleanup()

	spanCtx := createSpanContext(t, testFatalTraceIDHex, testFatalSpanIDHex)
	ctx := trace.ContextWithSpanContext(t.Context(), spanCtx)
	logging.FatalContext(ctx, "fatal with context", "err", errFatalTest)
	assert.True(t, called)
	assert.Equal(t, 1, exitCode)
	verifyFatalContextEntry(t, buf.Bytes())
}

// createFatalTestLogger installs a logger that records exits instead of terminating.
func createFatalTestLogger(buf *bytes.Buffer, exitCode *int, called *bool) func() {
	testLogger := core.NewJSON(buf, logging.LevelDebug)
	testLogger.SetExitFunc(func(code int) {
		*exitCode = code
		*called = true
	})

	return core.SetTestLogger(testLogger)
}

// verifyFatalEntry checks the logged fatal message and reason.
func verifyFatalEntry(t *testing.T, data []byte) {
	t.Helper()

	entry := parseJSONLog(t, data)
	assert.Equal(t, testLevelFatal, entry[testKeyLevel])
	assert.Equal(t, "fatal error occurred", entry[testKeyMsg])
	assert.Equal(t, "disk full", entry["reason"])
}

// verifyFatalContextEntry checks the fatal error and associated trace identifiers.
func verifyFatalContextEntry(t *testing.T, data []byte) {
	t.Helper()

	entry := parseJSONLog(t, data)
	assert.Equal(t, testLevelFatal, entry[testKeyLevel])
	assert.Equal(t, "fatal with context", entry[testKeyMsg])
	assert.Equal(t, "fatal err", entry["err"])
	assert.Equal(t, testFatalTraceIDHex, entry[testKeyTraceID])
	assert.Equal(t, testFatalSpanIDHex, entry[testKeySpanID])
}
