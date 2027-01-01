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

// TestLogger_GCP_EncodedPathSegment checks the URL recorded for an escaped path.
// The path and query contain escaped characters that must not be decoded in the log.
func TestLogger_GCP_EncodedPathSegment(t *testing.T) {
	var buf bytes.Buffer

	router := setupEncodedPathEngine(&buf)

	targetURI := "/files/hello%20world%2Fsubfolder?tag=go%2B%2B&order=asc"
	entry := executeEncodedReq(t, router, targetURI, &buf)
	httpReq, ok := entry["httpRequest"].(map[string]any)
	require.True(t, ok)

	verifyEncodedHTTPReq(t, httpReq, targetURI)
	verifyEncodedExclusions(t, entry)
}

// setupEncodedPathEngine configures a GCP logger and a wildcard file route.
func setupEncodedPathEngine(buf *bytes.Buffer) *gin.Engine {
	gin.SetMode(gin.TestMode)

	gcpLogger := slog.New(core.NewGCPHandler(buf, nil))
	router := gin.New()
	router.Use(logger.WithLogger(gcpLogger))
	router.GET("/files/*filepath", func(ginCtx *gin.Context) {
		ginCtx.JSON(http.StatusOK, gin.H{"file": ginCtx.Param("filepath")})
	})

	return router
}

// verifyEncodedHTTPReq checks that escaped path and query bytes survive in the request URL.
func verifyEncodedHTTPReq(t *testing.T, httpReq map[string]any, targetURI string) {
	t.Helper()
	assert.Equal(t, "GET", httpReq["requestMethod"])
	assert.Equal(t, targetURI, httpReq["requestUrl"])
	assertExactJSONNumber(t, float64(http.StatusOK), httpReq["status"])
}

// verifyEncodedExclusions checks severity and the absence of flat HTTP fields.
func verifyEncodedExclusions(t *testing.T, entry map[string]any) {
	t.Helper()
	assert.Equal(t, "INFO", entry["severity"])

	flatKeys := []string{"method", "path", "query", "status", "latency", "latency_ms", "bytes_out"}
	for _, key := range flatKeys {
		assert.Nilf(t, entry[key], "flat key %s should not be present in root payload", key)
	}
}

// executeEncodedReq sends the supplied URI and decodes the resulting log entry.
func executeEncodedReq(t *testing.T, router *gin.Engine, uri string, buf *bytes.Buffer) map[string]any {
	t.Helper()

	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, uri, http.NoBody)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	var entry map[string]any

	require.NoError(t, json.Unmarshal(buf.Bytes(), &entry))

	return entry
}
