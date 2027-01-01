/*
This is the text that must appear at the top of source files.
*/

package logger_test

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/logger"
)

// TestLogger_SkipPaths tests skipping configured paths from logging.
func TestLogger_SkipPaths(t *testing.T) {
	var buf bytes.Buffer

	router := setupSkipPathEngine(&buf)

	// Execute skipped request and verify no log output
	w := executeTestRequest(t, router, "/health")
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Empty(t, buf.String())

	// Execute non-skipped request and verify log output
	w2 := executeTestRequest(t, router, "/other")
	assert.Equal(t, http.StatusOK, w2.Code)
	assert.NotEmpty(t, buf.String())
}

// TestLogger_NilConfig verifies that passing nil config defaults gracefully.
func TestLogger_NilConfig(t *testing.T) {
	router := gin.New()
	router.Use(logger.WithConfig(nil))
	router.GET("/test", func(ginCtx *gin.Context) {
		ginCtx.String(http.StatusOK, "ok")
	})

	w := executeTestRequest(t, router, "/test")
	assert.Equal(t, http.StatusOK, w.Code)
}

// setupSkipPathEngine sets up an engine with skip paths configured.
func setupSkipPathEngine(buf *bytes.Buffer) *gin.Engine {
	log := slog.New(slog.NewJSONHandler(buf, nil))
	router := gin.New()
	router.Use(logger.WithConfig(&logger.Config{
		Logger:    log,
		SkipPaths: []string{"/health"},
	}))
	router.GET("/health", func(ginCtx *gin.Context) {
		ginCtx.String(http.StatusOK, "healthy")
	})
	router.GET("/other", func(ginCtx *gin.Context) {
		ginCtx.String(http.StatusOK, "other")
	})

	return router
}

// executeTestRequest runs a GET request against router and returns recorder.
func executeTestRequest(t *testing.T, router *gin.Engine, path string) *httptest.ResponseRecorder {
	t.Helper()

	w := httptest.NewRecorder()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, path, http.NoBody)
	require.NoError(t, err)
	router.ServeHTTP(w, req)

	return w
}
