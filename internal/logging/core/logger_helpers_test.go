/*
This is the text that must appear at the top of source files.
*/

package core

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace"
)

type (
	// A levelFilterCase describes a log action and whether its configured level permits output.
	levelFilterCase struct {
		logAction     func(*Logger)
		name          string
		expectedLevel string
		cfgLevel      config.Level
		expectLog     bool
	}
)

const (
	// The payment amount is the numeric attribute checked in the grouped logger test.
	testPaymentAmount = 100
	// The line count is the expected output from the package-level logging calls.
	testLineCount = 6
	// The message field key also serves as a placeholder in nil-logger tests.
	testMsg = "msg"
	// The newline separates individual entries in captured log output.
	testNewline = "\n"
	// The count is the expected output from the nil-context logging calls.
	testFiveCount = 5
	// The trace ID key identifies the trace correlation field in JSON output.
	testKeyTraceID = "trace_id"
	// The span ID key identifies the span correlation field in JSON output.
	testKeySpanID = "span_id"
	// The level key identifies the severity field in JSON output.
	testKeyLevel = "level"
)

// createTestSpanContext attaches fixed sampled trace and span IDs to the test context.
func createTestSpanContext(t *testing.T) context.Context {
	t.Helper()

	traceID, err := trace.TraceIDFromHex("4bf92f3577b34da6a3ce929d0e0e4736")
	require.NoError(t, err)

	spanID, err := trace.SpanIDFromHex("00f067aa0ba902b7")
	require.NoError(t, err)

	sc := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    traceID,
		SpanID:     spanID,
		TraceFlags: trace.FlagsSampled,
	})

	return trace.ContextWithSpanContext(t.Context(), sc)
}

// parseJSONLog decodes one JSON log entry and fails the test on invalid JSON.
func parseJSONLog(t *testing.T, data []byte) map[string]any {
	t.Helper()

	var result map[string]any

	require.NoError(t, json.Unmarshal(data, &result))

	return result
}

// levelFilterCases supplies enabled and suppressed log-level scenarios.
func levelFilterCases() []*levelFilterCase {
	return []*levelFilterCase{
		{
			logAction: func(l *Logger) { l.Trace("trace") },
			name:      "trace suppressed at info",
			cfgLevel:  config.LevelInfo,
			expectLog: false,
		},
		{
			logAction:     func(l *Logger) { l.Info("info") },
			name:          "info emitted at info",
			expectedLevel: "INFO",
			cfgLevel:      config.LevelInfo,
			expectLog:     true,
		},
		{
			logAction:     func(l *Logger) { l.Trace("trace") },
			name:          "trace emitted at trace",
			expectedLevel: "TRACE",
			cfgLevel:      config.LevelTrace,
			expectLog:     true,
		},
		{
			logAction:     func(l *Logger) { l.Warn("warn") },
			name:          "warn emitted at warn",
			expectedLevel: "WARN",
			cfgLevel:      config.LevelWarn,
			expectLog:     true,
		},
	}
}
