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
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func TestMiddleware_Attributes_Standard(t *testing.T) {
	exporter, cleanup := setupTestTracer(t)
	defer cleanup()

	router := buildStandardOrderRouter()
	rec := executeStandardOrderRequest(t, router)

	assert.Equal(t, http.StatusCreated, rec.Code)

	spans := getRecordedSpans(t, exporter)
	require.Len(t, spans, 1)
	verifyStandardSpan(t, spans[0])
}

func TestMiddleware_Attributes_UnmatchedRoute(t *testing.T) {
	exporter, cleanup := setupTestTracer(t)
	defer cleanup()

	router := setupTestEngine(Middleware(&config.Config{Enabled: true}))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/unmatched/path", http.NoBody))

	assert.Equal(t, http.StatusNotFound, rec.Code)

	spans := getRecordedSpans(t, exporter)
	require.Len(t, spans, 1)
	verifyUnmatchedSpan(t, spans[0])
}

// findAttribute searches span attributes for a specific key.
func findAttribute(span sdktrace.ReadOnlySpan, key attribute.Key) (attribute.Value, bool) {
	for _, kv := range span.Attributes() {
		if kv.Key == key {
			return kv.Value, true
		}
	}

	return attribute.Value{}, false
}

// verifyRequestRouteAttributes checks the method, route and target recorded on the span.
func verifyRequestRouteAttributes(t *testing.T, span sdktrace.ReadOnlySpan) {
	t.Helper()

	methodVal, ok := findAttribute(span, AttrHTTPMethod)
	require.True(t, ok)
	assert.Equal(t, http.MethodPost, methodVal.AsString())

	routeVal, ok := findAttribute(span, AttrHTTPRoute)
	require.True(t, ok)
	assert.Equal(t, "/api/v1/orders/:id", routeVal.AsString())

	targetVal, ok := findAttribute(span, AttrHTTPTarget)
	require.True(t, ok)
	assert.Equal(t, "/api/v1/orders/12345?priority=high", targetVal.AsString())
}

// verifyStatusAndClientAttributes checks the response status and client address.
func verifyStatusAndClientAttributes(t *testing.T, span sdktrace.ReadOnlySpan) {
	t.Helper()

	statusVal, ok := findAttribute(span, AttrHTTPStatusCode)
	require.True(t, ok)
	assert.Equal(t, int64(http.StatusCreated), statusVal.AsInt64())

	ipVal, ok := findAttribute(span, AttrClientAddress)
	require.True(t, ok)
	assert.Equal(t, "192.0.2.1", ipVal.AsString())
}

// buildStandardOrderRouter registers the parameterized order endpoint.
func buildStandardOrderRouter() *gin.Engine {
	router := setupTestEngine(Middleware(&config.Config{Enabled: true}))
	router.POST("/api/v1/orders/:id", func(c *gin.Context) {
		c.JSON(http.StatusCreated, gin.H{"status": "created"})
	})

	return router
}

// executeStandardOrderRequest sends an order request with a known client address.
func executeStandardOrderRequest(t *testing.T, router *gin.Engine) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/orders/12345?priority=high", http.NoBody)

	req.RemoteAddr = "192.0.2.1:12345"

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	return rec
}

// verifyStandardSpan checks the name, status and attributes of an order span.
func verifyStandardSpan(t *testing.T, span sdktrace.ReadOnlySpan) {
	t.Helper()

	assert.Equal(t, "POST /api/v1/orders/:id", span.Name())
	assert.Equal(t, codes.Ok, span.Status().Code)
	verifyRequestRouteAttributes(t, span)
	verifyStatusAndClientAttributes(t, span)
}

// verifyUnmatchedSpan checks the span recorded for an unmatched route.
func verifyUnmatchedSpan(t *testing.T, span sdktrace.ReadOnlySpan) {
	t.Helper()

	assert.Equal(t, "GET", span.Name())
	assert.Equal(t, codes.Ok, span.Status().Code)

	val, ok := findAttribute(span, AttrHTTPStatusCode)
	require.True(t, ok)
	assert.Equal(t, int64(http.StatusNotFound), val.AsInt64())
}
