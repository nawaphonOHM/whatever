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

	"github.com/nawaphonOHM/whatever/v3/internal/logging/config"
	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
	"github.com/nawaphonOHM/whatever/v3/pkg/logger"
)

const (
	// testAPIRoute is the shared GET endpoint for handler configuration tests.
	testAPIRoute = "/api/test"
)

// TestLogger_GCP_BuildHandler_EnvDetection checks the GCP-configured handler.
// Its request metadata must be nested instead of using the standard flat fields.
func TestLogger_GCP_BuildHandler_EnvDetection(t *testing.T) {
	var buf bytes.Buffer

	cfg := &config.Config{
		CloudProvider:           "gcp",
		DisableTraceCorrelation: true,
		Format:                  "json",
		Output:                  "stdout",
	}
	router := createConfigEngine(cfg, &buf)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, testAPIRoute, http.NoBody)
	entry := executeConfigReq(t, router, req, &buf)
	verifyGCPEnvDetection(t, entry)
}

// TestLogger_NonGCP_PreservesStandardFormat checks the non-cloud handler.
// It also verifies the raw byte count for a response without a body.
func TestLogger_NonGCP_PreservesStandardFormat(t *testing.T) {
	var buf bytes.Buffer

	cfg := &config.Config{
		CloudProvider:           "",
		DisableTraceCorrelation: true,
		Format:                  "json",
		Output:                  "stdout",
	}
	router := createConfigEngine(cfg, &buf)
	reqGet := httptest.NewRequestWithContext(t.Context(), http.MethodGet, testAPIRoute, http.NoBody)
	entry := executeConfigReq(t, router, reqGet, &buf)
	verifyStandardNonGCPEntry(t, entry)

	reqPost := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/empty", http.NoBody)
	entryNoContent := executeConfigReq(t, router, reqPost, &buf)
	assertExactJSONNumber(t, float64(-1), entryNoContent["bytes_out"], "non-GCP 204 must preserve raw -1 bytes_out")
	assert.Nil(t, entryNoContent["protocol"])
}

// createConfigEngine installs the configured handler on JSON and empty-response routes.
func createConfigEngine(cfg *config.Config, buf *bytes.Buffer) *gin.Engine {
	gin.SetMode(gin.TestMode)

	handler := core.BuildHandler(cfg, buf, nil)
	customLogger := slog.New(handler)
	router := gin.New()
	router.Use(logger.WithLogger(customLogger))
	router.GET(testAPIRoute, func(ginCtx *gin.Context) {
		ginCtx.JSON(http.StatusOK, gin.H{"data": "value"})
	})
	router.POST("/api/empty", func(ginCtx *gin.Context) {
		ginCtx.Status(http.StatusNoContent)
	})

	return router
}

// executeConfigReq resets the shared log buffer before parsing the next request's entry.
func executeConfigReq(t *testing.T, router *gin.Engine, req *http.Request, buf *bytes.Buffer) map[string]any {
	t.Helper()
	buf.Reset()

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	var entry map[string]any

	require.NoError(t, json.Unmarshal(buf.Bytes(), &entry))

	return entry
}

// verifyGCPEnvDetection checks that GCP configuration produces nested HTTP fields.
func verifyGCPEnvDetection(t *testing.T, entry map[string]any) {
	t.Helper()
	assert.Equal(t, "INFO", entry["severity"])

	httpReq, ok := entry["httpRequest"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "GET", httpReq["requestMethod"])
	assert.Equal(t, testAPIRoute, httpReq["requestUrl"])
	assert.Nil(t, entry["method"])
}

// verifyNonGCPAbsentFields checks that cloud-only fields do not leak into standard logs.
func verifyNonGCPAbsentFields(t *testing.T, entry map[string]any) {
	t.Helper()
	assert.Nilf(t, entry["protocol"], "protocol should not be present in non-GCP format")
	assert.Nilf(t, entry["request_url"], "request_url should not be present in non-GCP format")
	assert.Nilf(t, entry["httpRequest"], "httpRequest should not be present in non-GCP format")
}

// verifyStandardNonGCPEntry checks the flat fields and absence of cloud-only fields.
func verifyStandardNonGCPEntry(t *testing.T, entry map[string]any) {
	t.Helper()
	assert.Equal(t, "INFO", entry["level"])
	assert.Equal(t, "GET", entry["method"])
	assert.Equal(t, testAPIRoute, entry["path"])
	assert.Empty(t, entry["query"])
	assertExactJSONNumber(t, float64(http.StatusOK), entry["status"])
	assert.NotNil(t, entry["latency_ms"])
	assert.NotNil(t, entry["latency"])
	assert.Greater(t, entry["bytes_out"], float64(0))
	verifyNonGCPAbsentFields(t, entry)
}
