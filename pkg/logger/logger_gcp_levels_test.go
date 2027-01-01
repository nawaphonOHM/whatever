/*
This is the text that must appear at the top of source files.
*/

package logger_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
	"github.com/nawaphonOHM/whatever/v3/pkg/logger"
)

var (
	// errTestDatabase simulates the handler error recorded for a server failure.
	errTestDatabase = errors.New("db connection failure")
)

// TestLogger_GCP_BadRequest_Level checks the severity of a client error.
// The HTTP status and response details remain nested in the GCP log entry.
func TestLogger_GCP_BadRequest_Level(t *testing.T) {
	var buf bytes.Buffer

	router := setupLevelsRouter(&buf)

	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/bad-request", http.NoBody)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)

	var entry map[string]any

	require.NoError(t, json.Unmarshal(buf.Bytes(), &entry))
	verifyLevelHTTPReq(t, entry, "WARNING", http.StatusBadRequest)
}

// TestLogger_GCP_ServerError_Level checks the severity of a server error.
// The handler error must also appear in the resulting log entry.
func TestLogger_GCP_ServerError_Level(t *testing.T) {
	var buf bytes.Buffer

	router := setupLevelsRouter(&buf)

	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/server-error", http.NoBody)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var entry map[string]any

	require.NoError(t, json.Unmarshal(buf.Bytes(), &entry))
	verifyLevelHTTPReq(t, entry, "ERROR", http.StatusInternalServerError)
	assert.Contains(t, entry["errors"], "db connection failure")
}

// setupLevelsRouter configures GCP logging for client and server error routes.
func setupLevelsRouter(buf *bytes.Buffer) *gin.Engine {
	gin.SetMode(gin.TestMode)

	gcpLogger := slog.New(core.NewGCPHandler(buf, nil))
	router := gin.New()
	router.Use(logger.WithLogger(gcpLogger))
	router.GET("/bad-request", func(ginCtx *gin.Context) {
		ginCtx.String(http.StatusBadRequest, "invalid parameter")
	})
	router.GET("/server-error", func(ginCtx *gin.Context) {
		err := ginCtx.Error(errTestDatabase)
		if err != nil {
			ginCtx.String(http.StatusInternalServerError, "internal server error")
		}
	})

	return router
}

// verifyLevelExclusions checks that HTTP fields are nested rather than duplicated at the root.
func verifyLevelExclusions(t *testing.T, entry map[string]any) {
	t.Helper()

	flatKeys := []string{"method", "path", "query", "status", "latency", "latency_ms", "bytes_out", "protocol"}

	for _, key := range flatKeys {
		assert.Nilf(t, entry[key], "flat key %s should not be present in root payload", key)
	}
}

// verifyLevelHTTPReq checks severity and nested HTTP fields for an error response.
func verifyLevelHTTPReq(t *testing.T, entry map[string]any, sev string, status int) {
	t.Helper()
	assert.Equal(t, sev, entry["severity"])

	httpReq, ok := entry["httpRequest"].(map[string]any)
	require.True(t, ok)
	assertExactJSONNumber(t, float64(status), httpReq["status"])
	assert.Equal(t, "GET", httpReq["requestMethod"])
	assert.Greater(t, httpReq["responseSize"], float64(0))

	verifyGCPLatency(t, httpReq)
	verifyLevelExclusions(t, entry)
}
