// This is the text that must appear at the top of source files.

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// testRouteReqID is the route used to exercise request ID propagation.
	testRouteReqID = "/test"
	// fallbackTestID identifies the request used to test header fallback.
	fallbackTestID = "fallback-id"
)

// TestRequestID_GeneratesNewID tests generating a fresh UUID.
func TestRequestID_GeneratesNewID(t *testing.T) {
	assert.Equal(t, "X-Request-ID", HeaderXRequestID)
	assert.Equal(t, canonicalRequestIDHeader, http.CanonicalHeaderKey(HeaderXRequestID))

	w, capturedCtxID := executeRequestIDRoute(t, "")

	assert.Equal(t, http.StatusOK, w.Code)

	respHeaderID := w.Header().Get(canonicalRequestIDHeader)
	require.NotEmpty(t, respHeaderID)
	assert.Equal(t, respHeaderID, capturedCtxID)

	// Validate it is a valid UUID
	_, err := uuid.Parse(respHeaderID)
	assert.NoError(t, err)
}

// TestRequestID_PropagatesExistingID tests propagating custom ID header.
func TestRequestID_PropagatesExistingID(t *testing.T) {
	customID := "custom-request-id-12345"
	w, capturedCtxID := executeRequestIDRoute(t, customID)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, customID, w.Header().Get(canonicalRequestIDHeader))
	assert.Equal(t, customID, capturedCtxID)
}

// TestGetRequestID_Fallback tests reading ID from header if context key absent.
func TestGetRequestID_Fallback(t *testing.T) {
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, testRouteReqID, http.NoBody)
	require.NoError(t, err)
	req.Header.Set(canonicalRequestIDHeader, fallbackTestID)

	ctx.Request = req

	assert.Equal(t, fallbackTestID, GetRequestID(ctx))
}

// setupTestIDRouter creates router with request ID middleware.
func setupTestIDRouter(capturedCtxID *string) *gin.Engine {
	router := gin.New()
	router.Use(RequestID())
	router.GET(testRouteReqID, func(c *gin.Context) {
		*capturedCtxID = GetRequestID(c)
		c.String(http.StatusOK, "ok")
	})

	return router
}

// executeRequestIDRoute sets up a test engine and returns recorded response
// and captured ID.
func executeRequestIDRoute(t *testing.T, headerVal string) (*httptest.ResponseRecorder, string) {
	t.Helper()

	var capturedCtxID string

	router := setupTestIDRouter(&capturedCtxID)

	response := httptest.NewRecorder()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, testRouteReqID, http.NoBody)
	require.NoError(t, err)

	if headerVal != "" {
		req.Header.Set(canonicalRequestIDHeader, headerVal)
	}

	router.ServeHTTP(response, req)

	return response, capturedCtxID
}
