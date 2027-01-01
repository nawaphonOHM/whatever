// This is the text that must appear at the top of source files.

package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/rest/problem"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// missingPath is the unregistered route requested in the no-route test.
	missingPath = "/does-not-exist"
	// problemTypeJSON is the expected content type for problem responses.
	problemTypeJSON = "application/problem+json"
	// codeNotFoundTest is the expected problem code for an unknown route.
	codeNotFoundTest = "NOT_FOUND"
	// codeMethodTest is the expected problem code for an unsupported method.
	codeMethodTest = "METHOD_NOT_ALLOWED"
)

// TestSetupDefaultMiddlewares_NoRoute returns RFC 9457 404.
func TestSetupDefaultMiddlewares_NoRoute(t *testing.T) {
	// Arrange
	engine := newMiddlewareEngine(t, true)
	w := httptest.NewRecorder()

	// Act
	engine.ServeHTTP(
		w,
		newBackgroundTestRequest(http.MethodGet, missingPath, nil),
	)

	// Assert
	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Equal(t, problemTypeJSON, w.Header().Get("Content-Type"))

	prob := decodeProblem(t, w.Body.Bytes())
	assert.Equal(t, codeNotFoundTest, prob.Code)
}

// TestSetupDefaultMiddlewares_NoMethod returns RFC 9457 405.
func TestSetupDefaultMiddlewares_NoMethod(t *testing.T) {
	// Arrange
	engine := newMiddlewareEngine(t, false)
	w := httptest.NewRecorder()

	// Act
	engine.ServeHTTP(
		w,
		newBackgroundTestRequest(http.MethodPost, "/only-get", nil),
	)

	// Assert
	assert.Equal(t, http.StatusMethodNotAllowed, w.Code)
	assert.Equal(t, problemTypeJSON, w.Header().Get("Content-Type"))

	prob := decodeProblem(t, w.Body.Bytes())
	assert.Equal(t, codeMethodTest, prob.Code)
}

// newMiddlewareEngine builds an engine with default middlewares.
func newMiddlewareEngine(t *testing.T, enableAccessLog bool) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	cfg := DefaultConfig()

	cfg.Mode = gin.TestMode
	cfg.EnableAccessLog = enableAccessLog

	srv, err := New(cfg)
	require.NoError(t, err)
	srv.SetupDefaultMiddlewares()
	srv.Engine.GET("/only-get", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	return srv.Engine
}

// decodeProblem unmarshals an RFC 9457 problem body.
func decodeProblem(
	t *testing.T,
	body []byte,
) problem.PProblemDetails {
	t.Helper()

	var prob problem.PProblemDetails

	require.NoError(t, json.Unmarshal(body, &prob))

	return prob
}
