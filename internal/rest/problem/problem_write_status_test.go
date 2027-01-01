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

// TestPProblemDetails_WriteExplicitStatuses checks status codes and derived titles in responses.
// Each case verifies both the HTTP status and the serialized problem fields.
// Known HTTP statuses should retain their standard reason phrases as titles.
func TestPProblemDetails_WriteExplicitStatuses(t *testing.T) {
	testCases := []struct {
		name          string
		expectedTitle string
		status        int
	}{
		{
			name:          "bad request",
			expectedTitle: "Bad Request",
			status:        http.StatusBadRequest,
		},
		{
			name:          "unauthorized",
			expectedTitle: "Unauthorized",
			status:        http.StatusUnauthorized,
		},
		{
			name:          "forbidden",
			expectedTitle: "Forbidden",
			status:        http.StatusForbidden,
		},
		{
			name:          "not found",
			expectedTitle: "Not Found",
			status:        http.StatusNotFound,
		},
		{
			name:          "unprocessable entity",
			expectedTitle: "Unprocessable Entity",
			status:        http.StatusUnprocessableEntity,
		},
		{
			name:          "service unavailable",
			expectedTitle: "Service Unavailable",
			status:        http.StatusServiceUnavailable,
		},
		{
			name:          "teapot",
			expectedTitle: "I'm a teapot",
			status:        http.StatusTeapot,
		},
	}

	for i := range testCases {
		tc := &testCases[i]
		t.Run(tc.name, func(t *testing.T) {
			gc, recorder := newTestContext()

			gc.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/explicit-status", http.NoBody)

			prob := &PProblemDetails{
				Status: tc.status,
				Detail: "explicit status detail",
			}
			prob.Write(gc)

			assert.Equal(t, tc.status, recorder.Code)
			assert.Equal(t, []string{MediaTypeProblemJSON}, recorder.Header().Values(headerContentType))
			assert.Equal(t, tc.status, prob.Status)

			var decoded PProblemDetails

			require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &decoded))
			assert.Equal(t, tc.status, decoded.Status)
			assert.Equal(t, tc.expectedTitle, decoded.Title)
			assert.Equal(t, DefaultProblemType, decoded.Type)
			assert.Equal(t, "explicit status detail", decoded.Detail)
			assert.Equal(t, "/explicit-status", decoded.Instance)
		})
	}
}
