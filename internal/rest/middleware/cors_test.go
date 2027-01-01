// This is the text that must appear at the top of source files.

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// testOriginApp is the origin allowed by the custom configuration.
	testOriginApp = "https://app.example.com"
	// testOriginEvil is an origin absent from the allow list.
	testOriginEvil = "https://evil.com"
	// testOriginEx is an origin used for default and wildcard configurations.
	testOriginEx = "http://example.com"
	// testAPIData is the route used by the custom configuration.
	testAPIData = "/api/data"
	// testOriginHdr names the request's origin header.
	testOriginHdr = "Origin"
	// testPath is the default CORS test route.
	testPath = "/test"
	// methodGet is the method requested by preflight tests.
	methodGet = "GET"
	// hdrVary names the response's Vary header.
	hdrVary = "Vary"
)

// TestMain configures Gin for the package's tests.
func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	m.Run()
}

func TestCORS_DefaultDisabled(t *testing.T) {
	r := gin.New()
	r.Use(CORS(DefaultCORSConfig()))
	r.GET(testPath, func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	wPreflight := executePreflightRequest(t, r, testPath, testOriginEx)
	assert.NotEqual(t, http.StatusNoContent, wPreflight.Code)
	assertNoCORSResponse(t, wPreflight)

	wGet := executeTestRequest(t, r, testPath, testOriginEx)
	assert.Equal(t, http.StatusOK, wGet.Code)
	assertNoCORSResponse(t, wGet)
}

func TestCORS_NilAndEmptyConfig(t *testing.T) {
	r := gin.New()
	r.Use(CORS(nil))
	r.GET(testPath, func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	wGet := executeTestRequest(t, r, testPath, testOriginEx)
	assert.Equal(t, http.StatusOK, wGet.Code)
	assertNoCORSResponse(t, wGet)
}

func TestCORS_WildcardConfig(t *testing.T) {
	cfg := &CORSConfig{
		AllowOrigins: []string{wildcardOrigin},
		AllowMethods: []string{methodGet, "POST"},
	}
	r := gin.New()
	r.Use(CORS(cfg))
	r.GET(testPath, func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	wPre := executePreflightRequest(t, r, testPath, testOriginEx)
	assert.Equal(t, http.StatusNoContent, wPre.Code)
	assertWildcardResponse(t, wPre)

	wGet := executeTestRequest(t, r, testPath, testOriginEx)
	assert.Equal(t, http.StatusOK, wGet.Code)
	assertWildcardResponse(t, wGet)
}

// executePreflightRequest sends an OPTIONS request for the given origin.
func executePreflightRequest(t *testing.T, r *gin.Engine, path, origin string) *httptest.ResponseRecorder {
	t.Helper()

	w := httptest.NewRecorder()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodOptions, path, http.NoBody)
	require.NoError(t, err)
	req.Header.Set(testOriginHdr, origin)
	req.Header.Set("Access-Control-Request-Method", methodGet)
	r.ServeHTTP(w, req)

	return w
}

// executeTestRequest sends a GET request with an optional origin.
func executeTestRequest(t *testing.T, r *gin.Engine, path, origin string) *httptest.ResponseRecorder {
	t.Helper()

	w := httptest.NewRecorder()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, path, http.NoBody)
	require.NoError(t, err)

	if origin != "" {
		req.Header.Set(testOriginHdr, origin)
	}

	r.ServeHTTP(w, req)

	return w
}

// assertNoCORSResponse checks that disabled CORS adds no origin headers.
func assertNoCORSResponse(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	assert.Empty(t, w.Header().Get(headerAllowOrg))
	assert.Empty(t, w.Header().Get(hdrVary))
}

// assertWildcardResponse checks that wildcard CORS does not vary by origin.
func assertWildcardResponse(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	assert.Equal(t, wildcardOrigin, w.Header().Get(headerAllowOrg))
	assert.Empty(t, w.Header().Get(hdrVary))
}
