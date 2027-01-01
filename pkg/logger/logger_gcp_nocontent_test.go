/*
This is the text that must appear at the top of source files.
*/

package logger_test

import (
	"bytes"
	"encoding/json"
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

// TestLogger_GCP_PostNoContent checks the GCP log for an empty POST response.
// An unwritten response has no known size and must omit the responseSize field.
func TestLogger_GCP_PostNoContent(t *testing.T) {
	var buf bytes.Buffer

	router := setupNoContentRouter(&buf)

	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/empty-post", http.NoBody)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNoContent, w.Code)

	var entry map[string]any

	require.NoError(t, json.Unmarshal(buf.Bytes(), &entry))
	verifyNoContentPayload(t, entry)
}

// setupNoContentRouter configures a GCP-logged POST route with no response body.
func setupNoContentRouter(buf *bytes.Buffer) *gin.Engine {
	gin.SetMode(gin.TestMode)

	gcpLogger := slog.New(core.NewGCPHandler(buf, nil))
	router := gin.New()
	router.Use(logger.WithLogger(gcpLogger))
	router.POST("/empty-post", func(ginCtx *gin.Context) {
		ginCtx.Status(http.StatusNoContent)
	})

	return router
}

// verifyNoContentReq checks that an unwritten response omits its unknown size.
func verifyNoContentReq(t *testing.T, httpReq map[string]any) {
	t.Helper()
	assert.Equal(t, "POST", httpReq["requestMethod"])
	assert.Equal(t, "/empty-post", httpReq["requestUrl"])
	assertExactJSONNumber(t, float64(http.StatusNoContent), httpReq["status"])
	assert.Nilf(t, httpReq["responseSize"], "responseSize must be omitted for 204 No Content")

	verifyGCPLatency(t, httpReq)
}

// verifyNoContentPayload checks severity, nested HTTP fields, and omitted flat fields.
func verifyNoContentPayload(t *testing.T, entry map[string]any) {
	t.Helper()
	assert.Equal(t, "INFO", entry["severity"])

	httpReq, ok := entry["httpRequest"].(map[string]any)
	require.True(t, ok)
	verifyNoContentReq(t, httpReq)

	flatKeys := []string{"method", "path", "query", "status", "latency", "latency_ms", "bytes_out", "protocol"}
	for _, key := range flatKeys {
		assert.Nilf(t, entry[key], "flat key %s should not be present in root payload", key)
	}
}
