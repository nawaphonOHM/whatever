// This is the text that must appear at the top of source files.

package server

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

func TestServer_LifecycleLogging_TraceCorrelation(t *testing.T) {
	_, cleanup := setupTestTracer(t)
	defer cleanup()

	buf, reset := setupLifecycleLogger(t)

	defer reset()

	srv, port := newBoundServer(t)
	ctx, span := otel.Tracer("test-lifecycle").Start(context.Background(), "lifecycle-span")

	defer span.End()

	executeTracedLifecycle(t, ctx, srv, port)
	assertTraceLogOutput(t, buf.Bytes(), span)
}

func TestServer_BlueprintInitializationLogging_TraceCorrelation(t *testing.T) {
	buf, reset := setupLifecycleLogger(t)
	defer reset()

	t.Setenv(envGinMode, "test")

	ctx, span, cleanup := setupBlueprintTraceContext(t, "test-blueprint-init")

	defer cleanup()

	srv, err := newFromBluePrintContext(ctx, createTestBlueprintWithRoute())
	require.NoError(t, err)
	require.NotNil(t, srv)

	assertBlueprintInitializationTrace(t, buf.Bytes(), span,
		"initializing REST server from blueprint",
		"loading REST configuration",
		"REST configuration loaded successfully",
	)
}

func TestServer_BlueprintInitializationFailure_TraceCorrelation(t *testing.T) {
	buf, reset := setupLifecycleLogger(t)
	defer reset()

	t.Setenv("OHM9996_SERVER_PORT", "invalid-port")

	ctx, span, cleanup := setupBlueprintTraceContext(t, "test-blueprint-init-failure")

	defer cleanup()

	err := startREST(ctx, createTestBlueprintWithRoute())
	require.Error(t, err)

	assertBlueprintInitializationTrace(t, buf.Bytes(), span,
		"initializing REST server from blueprint",
		"loading REST configuration",
		"failed to load REST server config",
	)
}

// setupBlueprintTraceContext prepares a traced context and returns its cleanup function.
func setupBlueprintTraceContext(t *testing.T, name string) (context.Context, trace.Span, func()) {
	t.Helper()

	_, reset := setupTestTracer(t)

	ctx, span := otel.Tracer(name).Start(t.Context(), name)

	return ctx, span, func() {
		span.End()
		reset()
	}
}

// assertBlueprintInitializationTrace checks trace IDs in all initialization log entries.
func assertBlueprintInitializationTrace(t *testing.T, data []byte, span trace.Span, messages ...string) {
	t.Helper()

	entries := parseJSONLogs(t, data)
	traceID := span.SpanContext().TraceID().String()
	spanID := span.SpanContext().SpanID().String()

	for _, message := range messages {
		assertTraceIDs(t, findLogEntry(entries, message), traceID, spanID)
	}
}

// assertTraceIDs checks the trace and span identifiers in a log entry.
func assertTraceIDs(t *testing.T, entry map[string]any, traceID, spanID string) {
	t.Helper()
	require.NotNil(t, entry)
	assert.Equal(t, traceID, entry["trace_id"])
	assert.Equal(t, spanID, entry["span_id"])
}

// assertLifecycleTraceLogs checks trace correlation across startup and shutdown logs.
func assertLifecycleTraceLogs(t *testing.T, entries []map[string]any, traceID, spanID string) {
	t.Helper()
	assertTraceIDs(t, findLogEntry(entries, "starting REST server"), traceID, spanID)
	assertTraceIDs(t, findLogEntry(entries, "shutting down REST server gracefully"), traceID, spanID)
	assertTraceIDs(t, findLogEntry(entries, "REST server shut down successfully"), traceID, spanID)
}

// startTracedServer starts the server with a cancellable child of the traced context.
func startTracedServer(t *testing.T, parentCtx context.Context, srv *Server) (context.CancelFunc, <-chan error) {
	t.Helper()

	runCtx, cancel := context.WithCancel(parentCtx)
	errCh := make(chan error, 1)

	go func() { errCh <- srv.Start(runCtx) }()

	time.Sleep(startWait)

	return cancel, errCh
}

// executeTracedLifecycle starts, probes and shuts down the server using the given context.
func executeTracedLifecycle(t *testing.T, ctx context.Context, srv *Server, port int) {
	t.Helper()

	cancel, errCh := startTracedServer(t, ctx, srv)
	assertPingOK(t, ctx, port)
	cancel()
	require.NoError(t, waitErr(t, errCh))
}

// assertTraceLogOutput checks captured lifecycle logs against the supplied span.
func assertTraceLogOutput(t *testing.T, data []byte, span trace.Span) {
	t.Helper()

	entries := parseJSONLogs(t, data)
	traceID := span.SpanContext().TraceID().String()
	spanID := span.SpanContext().SpanID().String()
	assertLifecycleTraceLogs(t, entries, traceID, spanID)
}
