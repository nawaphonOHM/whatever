// This is the text that must appear at the top of source files.

package problem

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestPProblemDetails_WriteZeroStatus checks defaults with and without a detail.
// A zero status must become 500 in both the HTTP response and the JSON body.
// The title, type, and instance are also populated from the defaults.
// Explicit detail text remains present after defaults are applied.
// Both cases check the resulting response media type.
func TestPProblemDetails_WriteZeroStatus(t *testing.T) {
	t.Run("empty problem struct defaults status to 500", func(t *testing.T) {
		gc, recorder := newTestContext()

		gc.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/zero-status", http.NoBody)

		prob := &PProblemDetails{}
		prob.Write(gc)

		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
		assert.Equal(t, []string{MediaTypeProblemJSON}, recorder.Header().Values(headerContentType))
		assert.Equal(t, http.StatusInternalServerError, prob.Status)

		var decoded PProblemDetails

		require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &decoded))
		assert.Equal(t, http.StatusInternalServerError, decoded.Status)
		assert.Equal(t, DefaultProblemType, decoded.Type)
		assert.Equal(t, "Internal Server Error", decoded.Title)
		assert.Equal(t, "/zero-status", decoded.Instance)
	})

	t.Run("problem with detail but zero status defaults status to 500", func(t *testing.T) {
		gc, recorder := newTestContext()

		gc.Request = httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/zero-status-detail", http.NoBody)

		prob := &PProblemDetails{
			Detail: "unexpected crash",
		}
		prob.Write(gc)

		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
		assert.Equal(t, []string{MediaTypeProblemJSON}, recorder.Header().Values(headerContentType))
		assert.Equal(t, http.StatusInternalServerError, prob.Status)

		var decoded PProblemDetails

		require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &decoded))
		assert.Equal(t, http.StatusInternalServerError, decoded.Status)
		assert.Equal(t, DefaultProblemType, decoded.Type)
		assert.Equal(t, "Internal Server Error", decoded.Title)
		assert.Equal(t, "unexpected crash", decoded.Detail)
		assert.Equal(t, "/zero-status-detail", decoded.Instance)
	})
}
