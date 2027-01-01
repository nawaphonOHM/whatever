// This is the text that must appear at the top of source files.

package problem

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// The headerContentType names the response media type header.
	headerContentType = "Content-Type"
)

// TestPProblemDetails_WriteDefaults checks serialized default fields.
// The instance defaults to the request path and the media type identifies problem JSON.
func TestPProblemDetails_WriteDefaults(t *testing.T) {
	gc, recorder := newTestContext()

	gc.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test/path", http.NoBody)

	prob := &PProblemDetails{
		Status: http.StatusNotFound,
		Detail: "Resource was not located",
	}
	prob.Write(gc)

	assert.Equal(t, http.StatusNotFound, recorder.Code)
	assert.Equal(t, []string{MediaTypeProblemJSON}, recorder.Header().Values(headerContentType))
	assertDecodedFields(t, recorder.Body.Bytes())
}

// TestPProblemDetails_WriteCustomFields checks that explicitly set fields survive writing.
func TestPProblemDetails_WriteCustomFields(t *testing.T) {
	gc, recorder := newTestContext()

	gc.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/orig", http.NoBody)

	prob := &PProblemDetails{
		Type:     "https://example.com/err",
		Title:    "Custom Title",
		Status:   http.StatusUnprocessableEntity,
		Detail:   "Custom detail",
		Instance: "/custom/instance",
		Code:     "CUSTOM_CODE",
	}
	prob.Write(gc)

	assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
	assert.Equal(t, "https://example.com/err", prob.Type)
	assert.Equal(t, "Custom Title", prob.Title)
	assert.Equal(t, "/custom/instance", prob.Instance)
}

// TestPProblemDetails_WriteNilChecks exercises nil receivers, contexts, and requests.
func TestPProblemDetails_WriteNilChecks(t *testing.T) {
	gc, _ := newTestContext()

	var nilProb *PProblemDetails

	nilProb.Write(gc)

	prob := &PProblemDetails{Status: http.StatusBadRequest}
	prob.Write(nil)

	gcNilReq, _ := newTestContext()

	gcNilReq.Request = nil
	prob.Write(gcNilReq)
	assert.Empty(t, prob.Instance)
}

// newTestContext creates a Gin context with a recorder for the response.
func newTestContext() (*gin.Context, *httptest.ResponseRecorder) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	return c, w
}

// assertDecodedFields verifies the default fields in a serialized problem.
func assertDecodedFields(t *testing.T, body []byte) {
	t.Helper()

	var decoded PProblemDetails

	require.NoError(t, json.Unmarshal(body, &decoded))
	assert.Equal(t, http.StatusNotFound, decoded.Status)
	assert.Equal(t, DefaultProblemType, decoded.Type)
	assert.Equal(t, "Not Found", decoded.Title)
	assert.Equal(t, "Resource was not located", decoded.Detail)
	assert.Equal(t, "/test/path", decoded.Instance)
}
