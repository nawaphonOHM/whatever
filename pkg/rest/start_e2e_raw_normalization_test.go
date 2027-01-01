// This is the text that must appear at the top of source files.

package rest

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestStartREST_RawNormalizationAndMethods exercises normalized raw routes and their methods.
func TestStartREST_RawNormalizationAndMethods(t *testing.T) {
	port := getFreePort(t)
	setStartEnv(t, port)

	errCh := startRESTAsync(t, newRawNormalizationBlueprint())
	baseURL := testBaseURL(port)

	assertRawGetAndPost(t, baseURL)
	assertRawPut(t, baseURL)
	assertRawDelete(t, baseURL)
	cancelAndWait(t, errCh)
}

// newRawNormalizationBlueprint registers raw routes with redundant slashes and different methods.
func newRawNormalizationBlueprint() *BluePrint {
	regMultiSlash := &RRestAPIRegistration{
		Group: APIGroupRaw, Prefix: "///raw-prefix///",
		Apis: []*ExportableAPI{
			{Path: "///endpoint///", Method: GET, Handler: func(Context) Response { return OK("multi-slash") }},
			{Path: "/item", Method: POST, Handler: func(Context) Response { return Created("item-created") }},
			{Path: "/item", Method: PUT, Handler: func(Context) Response { return OK("item-updated") }},
			{Path: "/item", Method: DELETE, Handler: func(Context) Response { return NoContent() }},
		},
	}

	return NewBluePrint().WithAPIs(regMultiSlash)
}

// assertRawGetAndPost checks normalized GET and POST routes and their payloads.
func assertRawGetAndPost(t *testing.T, baseURL string) {
	t.Helper()

	status, body := httpGetBody(t, baseURL+"/raw-prefix/endpoint")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "multi-slash")

	postStatus, postBody := httpPostBody(t, baseURL+"/raw-prefix/item", "{}")
	assert.Equal(t, http.StatusCreated, postStatus)
	assert.Contains(t, postBody, "item-created")
}

// assertRawPut checks the raw PUT route's response status.
func assertRawPut(t *testing.T, baseURL string) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodPut, baseURL+"/raw-prefix/item", http.NoBody)
	require.NoError(t, err)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	defer http.DefaultClient.CloseIdleConnections()
	defer func() { assert.NoError(t, resp.Body.Close()) }()
	defer drainBody(t, resp.Body)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

// assertRawDelete checks the raw DELETE route's response status.
func assertRawDelete(t *testing.T, baseURL string) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodDelete, baseURL+"/raw-prefix/item", http.NoBody)
	require.NoError(t, err)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	defer http.DefaultClient.CloseIdleConnections()
	defer func() { assert.NoError(t, resp.Body.Close()) }()
	defer drainBody(t, resp.Body)

	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}
