// This is the text that must appear at the top of source files.

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/opentelemetry/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

type (
	// propagationResult captures the identifiers visible to a request handler.
	propagationResult struct {
		traceID        string
		spanID         string
		handlerHasSpan bool
	}
)

const (
	// testTraceParent identifies the incoming remote parent.
	testTraceParent = "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"
	// expectedTraceID identifies the trace shared by the parent and server span.
	expectedTraceID = "4bf92f3577b34da6a3ce929d0e0e4736"
	// expectedParentID identifies the remote parent span.
	expectedParentID = "00f067aa0ba902b7"
	// canonicalTraceParent and canonicalTraceState are HTTP header names.
	canonicalTraceParent = "Traceparent"
	canonicalTraceState  = "Tracestate"
)

func TestMiddleware_TraceContextPropagation_WithParent(t *testing.T) {
	exporter, cleanup := setupTestTracer(t)
	defer cleanup()

	var res propagationResult

	router := setupTestEngine(Middleware(&config.Config{Enabled: true}))
	router.GET("/users/:id", recordPropagationHandler(&res))

	rec := sendParentPropagationRequest(t, router)
	verifyParentTestResult(t, &res, rec, exporter)
}

// recordPropagationHandler captures the active trace identifiers inside the handler.
func recordPropagationHandler(res *propagationResult) gin.HandlerFunc {
	return func(c *gin.Context) {
		res.traceID = GetTraceID(c)
		res.spanID = GetSpanID(c)
		res.handlerHasSpan = trace.SpanFromContext(c.Request.Context()).SpanContext().IsValid()
		c.Status(http.StatusOK)
	}
}

// sendParentPropagationRequest sends a request with W3C parent and state headers.
func sendParentPropagationRequest(t *testing.T, router *gin.Engine) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/users/42", http.NoBody)
	req.Header.Set(canonicalTraceParent, testTraceParent)
	req.Header.Set(canonicalTraceState, "congo=t61rcWkgMzE")

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	return rec
}

// verifyRecordedParentSpan checks the trace ID, parent ID and server span kind.
func verifyRecordedParentSpan(t *testing.T, span sdktrace.ReadOnlySpan) {
	t.Helper()

	assert.Equal(t, expectedTraceID, span.SpanContext().TraceID().String())
	assert.Equal(t, expectedParentID, span.Parent().SpanID().String())
	assert.Equal(t, trace.SpanKindServer, span.SpanKind())
}

// verifyParentTestResult checks handler, response and exported span propagation.
func verifyParentTestResult(
	t *testing.T,
	res *propagationResult,
	rec *httptest.ResponseRecorder,
	exporter *tracetest.InMemoryExporter,
) {
	t.Helper()

	require.NotNil(t, res)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.True(t, res.handlerHasSpan)
	assert.Equal(t, expectedTraceID, res.traceID)
	assert.NotEmpty(t, res.spanID)
	assert.Equal(t, "traceparent", HeaderTraceParent)
	assert.Equal(t, "tracestate", HeaderTraceState)
	assert.Contains(t, rec.Header().Get(canonicalTraceParent), expectedTraceID)
	assert.Equal(t, "congo=t61rcWkgMzE", rec.Header().Get(canonicalTraceState))

	spans := getRecordedSpans(t, exporter)
	require.Len(t, spans, 1)
	verifyRecordedParentSpan(t, spans[0])
}
