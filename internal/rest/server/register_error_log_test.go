package server

import (
	"bytes"
	"errors"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	// executionFailureCase pairs an execution stage with its expected log message.
	executionFailureCase struct {
		name string
		msg  string
	}
)

const (
	// testExecutionErrText is the error message logged by execution failure tests.
	testExecutionErrText = "downstream failure"
)

var (
	// ErrTestExecution is the failure logged by execution error tests.
	ErrTestExecution = errors.New(testExecutionErrText)
)

func TestExecutionFailureLog_JSONHandler(t *testing.T) {
	for _, tc := range executionFailureCases() {
		t.Run(tc.name, func(t *testing.T) {
			entry := captureJSONExecutionFailure(t, tc.msg)
			assert.Equal(t, "ERROR", entry["level"])
			assert.Equal(t, testExecutionErrText, entry["error"])
			assert.NotContains(t, entry, "err")
		})
	}
}

func TestExecutionFailureLog_GCPHandler(t *testing.T) {
	for _, tc := range executionFailureCases() {
		t.Run(tc.name, func(t *testing.T) {
			entry := captureGCPExecutionFailure(t, tc.msg)
			assert.Equal(t, "ERROR", entry["severity"])
			assert.Equal(t, tc.msg, entry["message"])
			assert.Equal(t, testExecutionErrText, entry["error"])
			assert.NotContains(t, entry, "err")
		})
	}
}

// executionFailureCases returns middleware and handler failure log cases.
func executionFailureCases() []executionFailureCase {
	return []executionFailureCase{
		{name: "middleware", msg: msgMiddlewareFailed},
		{name: "handler", msg: msgHandlerFailed},
	}
}

// captureJSONExecutionFailure logs a test error and returns its JSON entry.
func captureJSONExecutionFailure(t *testing.T, msg string) map[string]any {
	t.Helper()

	var buf bytes.Buffer

	reset := core.CaptureLogs(&buf)

	logExecutionFailure(t.Context(), msg, ErrTestExecution)
	reset()

	entry := findLogEntry(parseJSONLogs(t, buf.Bytes()), msg)
	require.NotNil(t, entry, "expected %q log entry", msg)

	return entry
}

// captureGCPExecutionFailure logs a test error and returns its GCP entry.
func captureGCPExecutionFailure(t *testing.T, msg string) map[string]any {
	t.Helper()

	var buf bytes.Buffer

	reset := core.SetTestLogger(core.NewWithHandler(core.NewGCPHandler(&buf, nil)))

	logExecutionFailure(t.Context(), msg, ErrTestExecution)
	reset()

	entry := findGCPLogEntry(parseJSONLogs(t, buf.Bytes()), msg)
	require.NotNil(t, entry, "expected %q GCP log entry", msg)

	return entry
}

// findGCPLogEntry returns the first GCP log entry with the supplied message.
func findGCPLogEntry(entries []map[string]any, msg string) map[string]any {
	for _, entry := range entries {
		if entry["message"] == msg {
			return entry
		}
	}

	return nil
}
