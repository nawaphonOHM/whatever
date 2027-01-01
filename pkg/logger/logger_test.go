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

	"github.com/nawaphonOHM/whatever/v3/pkg/logger"
)

const (
	// testReqIDVal is injected into the request context and expected in the log.
	testReqIDVal = "test-req-123"
	// status200Val is the successful status expected in the decoded JSON log.
	status200Val = 200
)

// TestLogger_StructuredLogging tests fields produced in structured logs.
// It checks the request ID, URL components, and decoded status for a successful request.
func TestLogger_StructuredLogging(t *testing.T) {
	var buf bytes.Buffer

	router := setupLoggedEngine(&buf)

	w := executeItemsRequest(t, router)
	assert.Equal(t, http.StatusOK, w.Code)

	var logEntry map[string]any

	require.NoError(t, json.Unmarshal(buf.Bytes(), &logEntry))
	verifyLoggedFields(t, logEntry)
}

// TestLogger_ErrorLogLevels tests level mapping based on status code.
func TestLogger_ErrorLogLevels(t *testing.T) {
	t.Run("ClientError", func(t *testing.T) {
		runErrorLogLevelCase(t, "WARN", http.StatusBadRequest)
	})
	t.Run("ServerError", func(t *testing.T) {
		runErrorLogLevelCase(t, "ERROR", http.StatusInternalServerError)
	})
}

// setupLoggedEngine creates an engine with mock request ID and logger.
func setupLoggedEngine(buf *bytes.Buffer) *gin.Engine {
	log := slog.New(slog.NewJSONHandler(buf, nil))
	router := gin.New()
	router.Use(func(ginCtx *gin.Context) {
		ginCtx.Set(logger.RequestIDKey, testReqIDVal)
		ginCtx.Writer.Header().Set("X-Request-Id", testReqIDVal)
		ginCtx.Next()
	})
	router.Use(logger.WithLogger(log))
	router.GET("/items/test", func(ginCtx *gin.Context) {
		ginCtx.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	return router
}

// verifyLoggedFields validates field content in parsed JSON log entry.
func verifyLoggedFields(t *testing.T, logEntry map[string]any) {
	t.Helper()

	assert.Equal(t, "HTTP Request", logEntry["msg"])
	assert.Equal(t, "INFO", logEntry["level"])
	assert.Equal(t, "GET", logEntry["method"])
	assert.Equal(t, "/items/test", logEntry["path"])
	assert.Equal(t, "query=1", logEntry["query"])
	assertExactJSONNumber(t, float64(status200Val), logEntry["status"])
	assert.Equal(t, testReqIDVal, logEntry["request_id"])
}

// executeItemsRequest executes GET request against test route.
func executeItemsRequest(t *testing.T, router *gin.Engine) *httptest.ResponseRecorder {
	t.Helper()

	w := httptest.NewRecorder()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "/items/test?query=1", http.NoBody)
	require.NoError(t, err)
	req.Header.Set("X-Request-Id", testReqIDVal)
	router.ServeHTTP(w, req)

	return w
}

// setupStatusEngine creates router configured with status endpoint.
func setupStatusEngine(buf *bytes.Buffer, status int) *gin.Engine {
	log := slog.New(slog.NewJSONHandler(buf, nil))
	router := gin.New()
	router.Use(logger.WithLogger(log))
	router.GET("/status", func(ginCtx *gin.Context) {
		ginCtx.Status(status)
	})

	return router
}

// runErrorLogLevelCase runs a subtest checking log level for a given status.
func runErrorLogLevelCase(t *testing.T, expectedLevel string, status int) {
	t.Helper()

	var buf bytes.Buffer

	router := setupStatusEngine(&buf, status)

	w := httptest.NewRecorder()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "/status", http.NoBody)
	require.NoError(t, err)
	router.ServeHTTP(w, req)

	var logEntry map[string]any

	require.NoError(t, json.Unmarshal(buf.Bytes(), &logEntry))
	assert.Equal(t, expectedLevel, logEntry["level"])
}
