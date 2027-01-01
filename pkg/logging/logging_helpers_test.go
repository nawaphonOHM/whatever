/*
This is the text that must appear at the top of source files.
*/

package logging_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
	"github.com/nawaphonOHM/whatever/v3/pkg/logging"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// The trace ID for context logging tests.
	testTraceIDHex = "4bf92f3577b34da6a3ce929d0e0e4736"
	// The span ID for context logging tests.
	testSpanIDHex = "00f067aa0ba902b7"
	// The trace ID for the fatal context test.
	testFatalTraceIDHex = "1234567890abcdef1234567890abcdef"
	// The span ID for the fatal context test.
	testFatalSpanIDHex = "abcdef1234567890"

	// The port logged in the text-output test.
	testPort = 8080
	// The latency logged in the text-output test.
	testLatencyMs = 250
	// The numeric attribute in the fallback test.
	testAnswerInt = 42

	// The expected number of severity entries.
	testCountFive = 5
	// The expected number of nil-context entries.
	testCountSeven = 7
	// The first context attribute value.
	testNumOne = 1
	// The second context attribute value.
	testNumTwo = 2
	// The third context attribute value.
	testNumThree = 3
	// The fourth context attribute value.
	testNumFour = 4
	// The fifth context attribute value.
	testNumFive = 5

	// The index of the warning entry.
	testIndexThree = 3
	// The index of the error entry.
	testIndexFour = 4

	// The structured log level key.
	testKeyLevel = "level"
	// The structured log message key.
	testKeyMsg = "msg"
	// The structured trace ID key.
	testKeyTraceID = "trace_id"
	// The structured span ID key.
	testKeySpanID = "span_id"
	// The structured attribute key in the generic logging test.
	testKeyAttr = "attr_k"
	// The numeric attribute key in the fallback logging test.
	testKeyNumber = "n"

	// The expected trace severity.
	testLevelTrace = "TRACE"
	// The expected debug severity.
	testLevelDebug = "DEBUG"
	// The expected info severity.
	testLevelInfo = "INFO"
	// The expected warning severity.
	testLevelWarn = "WARN"
	// The expected error severity.
	testLevelError = "ERROR"
	// The expected fatal severity.
	testLevelFatal = "FATAL"
)

func TestLogging_TextOutput(t *testing.T) {
	buf := new(bytes.Buffer)
	cleanup := core.CaptureTextLogs(buf, logging.LevelInfo)

	defer cleanup()

	logging.Info("server starting", "port", testPort)
	logging.Warn("high latency detected", "ms", testLatencyMs)

	verifyTextOutput(t, buf.String())
}

// parseJSONLog decodes a single structured log entry.
func parseJSONLog(t *testing.T, data []byte) map[string]any {
	t.Helper()

	var entry map[string]any

	require.NoError(t, json.Unmarshal(data, &entry))

	return entry
}

// parseJSONLogs decodes all structured entries from a log stream.
func parseJSONLogs(t *testing.T, data []byte) []map[string]any {
	t.Helper()

	var entries []map[string]any

	decoder := json.NewDecoder(bytes.NewReader(data))
	for decoder.More() {
		var entry map[string]any

		require.NoError(t, decoder.Decode(&entry))

		entries = append(entries, entry)
	}

	return entries
}

// verifyTextOutput checks the severity, messages and attributes in text logs.
func verifyTextOutput(t *testing.T, output string) {
	t.Helper()
	assert.Contains(t, output, "level=INFO")
	assert.Contains(t, output, "msg=\"server starting\"")
	assert.Contains(t, output, "port=8080")
	assert.Contains(t, output, "level=WARN")
	assert.Contains(t, output, "msg=\"high latency detected\"")
	assert.Contains(t, output, "ms=250")
}
