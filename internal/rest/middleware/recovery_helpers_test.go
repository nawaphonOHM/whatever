// This is the text that must appear at the top of source files.

package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/rest/problem"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// panicMsg is the panic value used by the test route.
	panicMsg = "something went critically wrong"
	// panicPath is the route that panics.
	panicPath = "/panic"
	// panicReqID identifies the request in the recovery logs.
	panicReqID = "panic-req-id"
	// expectedLogMsg is the recovery log message.
	expectedLogMsg = "panic recovered during request processing"
	// expectedProbErr is the code in the recovery problem response.
	expectedProbErr = "INTERNAL_SERVER_ERROR"
)

// setupPanicRouter installs recovery with the supplied logger and a panic route.
func setupPanicRouter(logger *slog.Logger) *gin.Engine {
	router := gin.New()
	router.Use(RequestID())
	router.Use(RecoveryWithLogger(logger))
	router.GET(panicPath, func(*gin.Context) {
		panic(panicMsg)
	})

	return router
}

// setupDefaultRecoveryRouter installs recovery with the active default logger.
func setupDefaultRecoveryRouter() *gin.Engine {
	router := gin.New()
	router.Use(RequestID())
	router.Use(Recovery())
	router.GET(panicPath, func(*gin.Context) {
		panic(panicMsg)
	})

	return router
}

// executePanicRequest invokes the panic route with a known request ID.
func executePanicRequest(t *testing.T, router *gin.Engine) *httptest.ResponseRecorder {
	t.Helper()

	w := httptest.NewRecorder()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, panicPath, http.NoBody)
	require.NoError(t, err)
	req.Header.Set(canonicalRequestIDHeader, panicReqID)
	router.ServeHTTP(w, req)

	return w
}

// assertProblemFields checks the recovery problem response's identifying fields.
func assertProblemFields(t *testing.T, prob *problem.PProblemDetails) {
	t.Helper()
	assert.Equal(t, http.StatusInternalServerError, prob.Status)
	assert.Equal(t, "about:blank", prob.Type)
	assert.Equal(t, "Internal Server Error", prob.Title)
	assert.Equal(t, expectedProbErr, prob.Code)
	assert.Equal(t, panicPath, prob.Instance)
}

// verifyPanicResponse decodes and checks the recovery problem response.
func verifyPanicResponse(t *testing.T, response *httptest.ResponseRecorder) {
	t.Helper()
	assert.Equal(t, http.StatusInternalServerError, response.Code)
	assert.Equal(t, "application/problem+json", response.Header().Get("Content-Type"))

	var prob problem.PProblemDetails

	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &prob))
	assertProblemFields(t, &prob)
}

// parseJSONLogEntry decodes a captured structured log entry.
func parseJSONLogEntry(t *testing.T, data []byte) map[string]any {
	t.Helper()

	var entry map[string]any

	err := json.Unmarshal(bytes.TrimSpace(data), &entry)
	require.NoError(t, err)

	return entry
}
