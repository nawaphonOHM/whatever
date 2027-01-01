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

const (
	// testContextReqID is the request ID attached to the Gin context.
	testContextReqID = "req-xyz-999"
	// testContextTraceID is the trace ID attached to the Gin context.
	testContextTraceID = "4bf92f3577b34da6a3ce929d0e0e4736"
	// testContextSpanID is the span ID attached to the Gin context.
	testContextSpanID = "00f067aa0ba902b7"
	// testContextPath is the resource path used by the context logging test.
	testContextPath = "/api/v1/resource/123"
	// testContextAgent is the user agent recorded in the request log.
	testContextAgent = "custom-runner"
	// testContextProto is the protocol recorded in the request log.
	testContextProto = "HTTP/2.0"
	// testErrContextMsg is the error text expected in the request log.
	testErrContextMsg = "context test error"
)

var (
	// errContextTest is attached to the request before the middleware logs it.
	errContextTest = errors.New(testErrContextMsg)
)

func TestLogger_GCP_EndToEnd_WithTraceAndErrors(t *testing.T) {
	var buf bytes.Buffer

	router := setupContextEngine(&buf)
	entry := executeContextRequest(t, router, &buf)

	verifyContextTopLevel(t, entry)

	httpReq, ok := entry["httpRequest"].(map[string]any)
	require.True(t, ok)
	verifyContextHTTPRequest(t, httpReq)
	verifyContextExclusions(t, entry)
}

// setupContextEngine attaches correlation IDs and an error before request logging.
func setupContextEngine(buf *bytes.Buffer) *gin.Engine {
	gin.SetMode(gin.TestMode)

	gcpLogger := slog.New(core.NewGCPHandler(buf, nil))
	router := gin.New()
	router.Use(func(ginCtx *gin.Context) {
		ginCtx.Set(logger.RequestIDKey, testContextReqID)
		ginCtx.Set("TraceID", testContextTraceID)
		ginCtx.Set("SpanID", testContextSpanID)

		err := ginCtx.Error(errContextTest)
		if err != nil {
			ginCtx.Status(http.StatusInternalServerError)
		}

		ginCtx.Next()
	})
	router.Use(logger.WithLogger(gcpLogger))
	router.DELETE(testContextPath, func(ginCtx *gin.Context) {
		ginCtx.Status(http.StatusNoContent)
	})

	return router
}

// verifyContextTopLevel checks the logged correlation IDs, severity, and error.
func verifyContextTopLevel(t *testing.T, entry map[string]any) {
	t.Helper()
	assert.Equal(t, "INFO", entry["severity"])
	assert.Equal(t, testContextReqID, entry["request_id"])
	assert.Equal(t, testContextTraceID, entry["trace_id"])
	assert.Equal(t, testContextSpanID, entry["span_id"])
	assert.Contains(t, entry["errors"], testErrContextMsg)
}

// verifyContextHTTPRequest checks the nested request fields for the context test.
func verifyContextHTTPRequest(t *testing.T, httpReq map[string]any) {
	t.Helper()
	assert.Equal(t, "DELETE", httpReq["requestMethod"])
	assert.Equal(t, testContextPath, httpReq["requestUrl"])
	assertExactJSONNumber(t, float64(http.StatusNoContent), httpReq["status"])
	assert.Equal(t, testContextProto, httpReq["protocol"])
	assert.Equal(t, testContextAgent, httpReq["userAgent"])
}

// executeContextRequest sends the DELETE request and decodes its log entry.
func executeContextRequest(t *testing.T, router *gin.Engine, buf *bytes.Buffer) map[string]any {
	t.Helper()

	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodDelete, testContextPath, http.NoBody)

	req.Proto = testContextProto
	req.Header.Set("User-Agent", testContextAgent)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNoContent, w.Code)

	var entry map[string]any

	require.NoError(t, json.Unmarshal(buf.Bytes(), &entry))

	return entry
}

// verifyContextExclusions checks that HTTP fields are nested rather than duplicated at the root.
func verifyContextExclusions(t *testing.T, entry map[string]any) {
	t.Helper()

	flatKeys := []string{"method", "path", "query", "status", "latency", "latency_ms", "bytes_out", "protocol"}

	for _, key := range flatKeys {
		assert.Nilf(t, entry[key], "flat key %s should not be present in root payload", key)
	}
}
