// This is the text that must appear at the top of source files.

package middleware

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/opentelemetry/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// totalConcurrentRequests sets the number of simultaneous traced requests.
	totalConcurrentRequests = 20
)

func TestMiddleware_Concurrency(t *testing.T) {
	exporter, cleanup := setupTestTracer(t)
	defer cleanup()

	router := setupConcurrentRouter()

	var wg sync.WaitGroup

	for i := range totalConcurrentRequests {
		wg.Go(func() {
			sendSingleConcurrentRequest(t, router, i)
		})
	}

	wg.Wait()

	spans := getRecordedSpans(t, exporter)
	require.Len(t, spans, totalConcurrentRequests)
}

// setupConcurrentRouter registers a handler that exposes the active trace ID.
func setupConcurrentRouter() *gin.Engine {
	router := setupTestEngine(Middleware(&config.Config{Enabled: true}))
	router.GET("/concurrent/:id", func(c *gin.Context) {
		id := c.Param("id")
		c.Header("X-Trace-Id", GetTraceID(c))
		c.JSON(http.StatusOK, gin.H{"id": id})
	})

	return router
}

// sendSingleConcurrentRequest checks the response and trace ID for one concurrent request.
func sendSingleConcurrentRequest(t *testing.T, router *gin.Engine, index int) {
	t.Helper()

	path := fmt.Sprintf("/concurrent/%d", index)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, http.NoBody))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.NotEmpty(t, rec.Header().Get("X-Trace-Id"))
}
