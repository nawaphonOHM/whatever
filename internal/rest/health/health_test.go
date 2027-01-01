// This is the text that must appear at the top of source files.

package health_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/rest/health"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	// testResponseEnvelope represents the expected envelope structure in tests.
	testResponseEnvelope[T any] struct {
		Data      T         `json:"data"`
		Timestamp time.Time `json:"timestamp"`
		Success   bool      `json:"success"`
	}
)

const (
	// testVersion defines the test version string used across health tests.
	testVersion = "2.0.0"
)

// TestMain configures Gin for the package's tests.
func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	m.Run()
}

// TestHealthHandler_Health tests the liveness probe endpoint.
func TestHealthHandler_Health(t *testing.T) {
	h := health.New(testVersion)
	w := performProbeRequest(t, h, "/health")
	verifyProbeResponse(t, w, "up")
}

// TestHealthHandler_Ready tests the readiness probe endpoint.
func TestHealthHandler_Ready(t *testing.T) {
	h := health.New(testVersion)
	w := performProbeRequest(t, h, "/ready")
	verifyProbeResponse(t, w, "ready")
}

// performProbeRequest executes a GET request against the given path.
func performProbeRequest(t *testing.T, h *health.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()

	router := gin.New()
	if path == "/health" {
		router.GET("/health", h.Health)
	} else {
		router.GET("/ready", h.Ready)
	}

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, http.NoBody)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	return w
}

// verifyProbeResponse validates the HTTP status and JSON response body.
func verifyProbeResponse(t *testing.T, response *httptest.ResponseRecorder, expectedStatus string) {
	t.Helper()

	assert.Equal(t, http.StatusOK, response.Code)

	var resp testResponseEnvelope[health.Status]

	err := json.Unmarshal(response.Body.Bytes(), &resp)
	require.NoError(t, err)

	assert.True(t, resp.Success)
	assert.Equal(t, expectedStatus, resp.Data.Status)
	assert.Equal(t, testVersion, resp.Data.Version)
	assert.False(t, resp.Data.Timestamp.IsZero())
}
