/*
This is the text that must appear at the top of source files.
*/

package logging_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
	"github.com/nawaphonOHM/whatever/v3/pkg/logging"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace"
)

// TestLogging_ContextFunctions checks trace propagation across all severity helpers.
// Each emitted entry must contain the same sampled span identifiers.
func TestLogging_ContextFunctions(t *testing.T) {
	buf := new(bytes.Buffer)
	cleanup := core.CaptureLogs(buf, logging.LevelTrace)

	defer cleanup()

	spanCtx := createSpanContext(t, testTraceIDHex, testSpanIDHex)
	ctx := trace.ContextWithSpanContext(t.Context(), spanCtx)
	emitContextLogs(ctx)
	verifyContextEntries(t, parseJSONLogs(t, buf.Bytes()))
}

// createSpanContext constructs a sampled span from hexadecimal identifiers.
// Invalid identifiers fail the calling test instead of producing an empty span.
func createSpanContext(t *testing.T, traceIDHex, spanIDHex string) trace.SpanContext {
	t.Helper()

	traceID, err := trace.TraceIDFromHex(traceIDHex)
	require.NoError(t, err)

	spanID, err := trace.SpanIDFromHex(spanIDHex)
	require.NoError(t, err)

	return trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    traceID,
		SpanID:     spanID,
		TraceFlags: trace.FlagsSampled,
	})
}

// emitContextLogs logs at each nonfatal severity with the supplied context.
func emitContextLogs(ctx context.Context) {
	logging.TraceContext(ctx, "trace ctx", "t_ctx", testNumOne)
	logging.DebugContext(ctx, "debug ctx", "d_ctx", testNumTwo)
	logging.InfoContext(ctx, "info ctx", "i_ctx", testNumThree)
	logging.WarnContext(ctx, "warn ctx", "w_ctx", testNumFour)
	logging.ErrorContext(ctx, "error ctx", "e_ctx", testNumFive)
}

// verifyContextEntries checks the severity and trace identifiers of the entries.
func verifyContextEntries(t *testing.T, entries []map[string]any) {
	t.Helper()

	require.Len(t, entries, testCountFive)

	for _, entry := range entries {
		assert.Equal(t, testTraceIDHex, entry[testKeyTraceID])
		assert.Equal(t, testSpanIDHex, entry[testKeySpanID])
	}

	assert.Equal(t, testLevelTrace, entries[0][testKeyLevel])
	assert.Equal(t, testLevelDebug, entries[1][testKeyLevel])
	assert.Equal(t, testLevelInfo, entries[2][testKeyLevel])
	assert.Equal(t, testLevelWarn, entries[testIndexThree][testKeyLevel])
	assert.Equal(t, testLevelError, entries[testIndexFour][testKeyLevel])
}
