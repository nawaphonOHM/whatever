// This is the text that must appear at the top of source files.

package middleware

import (
	"context"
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

func TestMiddleware_TraceContextPropagation_NewRoot(t *testing.T) {
	exporter, cleanup := setupTestTracer(t)
	defer cleanup()

	var handlerCtx context.Context

	router := setupTestEngine(Middleware(&config.Config{Enabled: true}))
	router.GET("/root", func(c *gin.Context) {
		handlerCtx = c.Request.Context()
		c.Status(http.StatusOK)
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/root", http.NoBody))
	verifyNewRootResults(t, handlerCtx, rec, exporter)
}

func TestMiddleware_TraceContextPropagation_InvalidHeader(t *testing.T) {
	exporter, cleanup := setupTestTracer(t)
	defer cleanup()

	router := setupTestEngine(Middleware(&config.Config{Enabled: true}))
	router.GET("/fallback", func(c *gin.Context) { c.Status(http.StatusOK) })

	rec := executeInvalidHeaderRequest(t, router)
	assert.Equal(t, http.StatusOK, rec.Code)

	spans := getRecordedSpans(t, exporter)
	require.Len(t, spans, 1)
	assert.False(t, spans[0].Parent().IsValid())
	assert.True(t, spans[0].SpanContext().IsValid())
}

// verifyRootSpan checks that a new root span is reflected in the response.
func verifyRootSpan(t *testing.T, span sdktrace.ReadOnlySpan, rec *httptest.ResponseRecorder) {
	t.Helper()

	assert.False(t, span.Parent().IsValid())
	assert.Contains(t, rec.Header().Get(canonicalTraceParent), span.SpanContext().TraceID().String())
}

// verifyNewRootResults checks the handler context and exported root span.
func verifyNewRootResults(
	t *testing.T,
	handlerCtx context.Context,
	rec *httptest.ResponseRecorder,
	exporter *tracetest.InMemoryExporter,
) {
	t.Helper()

	assert.Equal(t, http.StatusOK, rec.Code)
	require.True(t, trace.SpanFromContext(handlerCtx).SpanContext().IsValid())

	spans := getRecordedSpans(t, exporter)
	require.Len(t, spans, 1)
	verifyRootSpan(t, spans[0], rec)
}

// executeInvalidHeaderRequest sends a request with a malformed parent header.
func executeInvalidHeaderRequest(t *testing.T, router *gin.Engine) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/fallback", http.NoBody)
	req.Header.Set(canonicalTraceParent, "invalid-malformed-traceparent")

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	return rec
}
