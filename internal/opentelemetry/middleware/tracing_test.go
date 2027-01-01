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
)

func TestMiddleware_Disabled(t *testing.T) {
	testCases := []struct {
		cfg  *config.Config
		name string
	}{
		{
			cfg:  nil,
			name: "nil config",
		},
		{
			cfg:  &config.Config{Enabled: false},
			name: "explicitly disabled config",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			runDisabledMiddlewareTest(t, tc.cfg)
		})
	}
}

func TestMiddleware_TraceMiddlewareAlias(t *testing.T) {
	exporter, cleanup := setupTestTracer(t)
	defer cleanup()

	cfg := &config.Config{Enabled: true}
	router := setupTestEngine(TraceMiddleware(cfg))
	router.GET("/alias", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/alias", http.NoBody))

	assert.Equal(t, http.StatusOK, rec.Code)

	spans := getRecordedSpans(t, exporter)
	require.Len(t, spans, 1)
}

func TestMiddleware_SkipPaths(t *testing.T) {
	exporter, cleanup := setupTestTracer(t)
	defer cleanup()

	cfg := &config.Config{
		SkipPaths: []string{"/health", "/ready"},
		Enabled:   true,
	}

	router := buildSkipTestRouter(cfg)
	verifySkippedEndpoint(t, router, exporter, "/health")
	verifySkippedEndpoint(t, router, exporter, "/ready")

	span := verifyActiveEndpoint(t, router, exporter)
	assert.Equal(t, "GET /api/v1/data", span.Name())
}

// runDisabledMiddlewareTest checks that disabled tracing leaves the response uninstrumented.
func runDisabledMiddlewareTest(t *testing.T, cfg *config.Config) {
	t.Helper()

	exporter, cleanup := setupTestTracer(t)
	defer cleanup()

	router := setupTestEngine(Middleware(cfg))
	router.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test", http.NoBody))

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Empty(t, getRecordedSpans(t, exporter))
}

// buildSkipTestRouter registers skipped and traced endpoints.
func buildSkipTestRouter(cfg *config.Config) *gin.Engine {
	router := setupTestEngine(Middleware(cfg))
	handler := func(c *gin.Context) { c.Status(http.StatusOK) }
	router.GET("/health", handler)
	router.GET("/ready", handler)
	router.GET("/api/v1/data", handler)

	return router
}

// verifySkippedEndpoint checks that a skipped endpoint responds without creating a span.
func verifySkippedEndpoint(t *testing.T, router *gin.Engine, exporter *tracetest.InMemoryExporter, path string) {
	t.Helper()

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, http.NoBody))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Empty(t, getRecordedSpans(t, exporter))
}

// verifyActiveEndpoint checks that the active endpoint responds and exports one span.
func verifyActiveEndpoint(
	t *testing.T,
	router *gin.Engine,
	exporter *tracetest.InMemoryExporter,
) sdktrace.ReadOnlySpan {
	t.Helper()

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/data", http.NoBody))
	assert.Equal(t, http.StatusOK, rec.Code)

	spans := getRecordedSpans(t, exporter)
	require.Len(t, spans, 1)

	return spans[0]
}
