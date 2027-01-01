// This is the text that must appear at the top of source files.

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// TestCORS_CustomConfig_MatchingOrigin checks regular and preflight requests
// receive the configured headers when their origin is allowed.
func TestCORS_CustomConfig_MatchingOrigin(t *testing.T) {
	r := setupCustomCORSEngine()

	w := executeTestRequest(t, r, testAPIData, testOriginApp)
	assert.Equal(t, http.StatusOK, w.Code)
	assertMatchingOriginHeaders(t, w)

	wPreflight := executePreflightRequest(t, r, testAPIData, testOriginApp)
	assert.Equal(t, http.StatusNoContent, wPreflight.Code)
	assert.Equal(t, testOriginApp, wPreflight.Header().Get(headerAllowOrg))
	assert.Equal(t, headerValOrg, wPreflight.Header().Get(hdrVary))
}

// TestCORS_CustomConfig_DisallowedOrigin checks disallowed and missing origins
// do not receive permission to access responses.
func TestCORS_CustomConfig_DisallowedOrigin(t *testing.T) {
	r := setupCustomCORSEngine()

	w := executeTestRequest(t, r, testAPIData, testOriginEvil)
	assert.Equal(t, http.StatusOK, w.Code)
	assertDisallowedHeaders(t, w)

	wPre := executePreflightRequest(t, r, testAPIData, testOriginEvil)
	assert.NotEqual(t, http.StatusNoContent, wPre.Code)
	assertDisallowedHeaders(t, wPre)

	wNoOrigin := executeTestRequest(t, r, testAPIData, "")
	assert.Equal(t, http.StatusOK, wNoOrigin.Code)
	assertDisallowedHeaders(t, wNoOrigin)
}

// TestCORS_EmptySliceConfig checks an empty allow list disables CORS.
func TestCORS_EmptySliceConfig(t *testing.T) {
	cfg := &CORSConfig{
		AllowOrigins: make([]string, 0),
		AllowMethods: []string{methodGet, "POST"},
	}
	r := gin.New()
	r.Use(CORS(cfg))
	r.GET(testPath, func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	wGet := executeTestRequest(t, r, testPath, testOriginEx)
	assert.Equal(t, http.StatusOK, wGet.Code)
	assertNoCORSResponse(t, wGet)
}

// setupCustomCORSEngine enables a single allowed origin and optional headers.
func setupCustomCORSEngine() *gin.Engine {
	cfg := &CORSConfig{
		AllowOrigins:     []string{testOriginApp},
		AllowMethods:     []string{methodGet, "POST"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		ExposeHeaders:    []string{"X-Custom-Header"},
		AllowCredentials: true,
		MaxAge:           "3600",
	}

	r := gin.New()
	r.Use(CORS(cfg))
	r.GET(testAPIData, func(c *gin.Context) {
		c.String(http.StatusOK, "data")
	})

	return r
}

// assertMatchingOriginHeaders checks the headers returned for the allowed origin.
func assertMatchingOriginHeaders(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	assert.Equal(t, testOriginApp, w.Header().Get(headerAllowOrg))
	assert.Equal(t, headerValOrg, w.Header().Get(hdrVary))
	assert.Equal(t, "true", w.Header().Get(headerAllowCrd))
	assert.Equal(t, "X-Custom-Header", w.Header().Get(headerExposeHd))
}

// assertDisallowedHeaders checks that an unmatched origin is not allowed.
func assertDisallowedHeaders(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	assert.Empty(t, w.Header().Get(headerAllowOrg))
	assert.Equal(t, headerValOrg, w.Header().Get(hdrVary))
}
