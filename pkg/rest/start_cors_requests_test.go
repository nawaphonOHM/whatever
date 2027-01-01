// This is the text that must appear at the top of source files.

package rest

import (
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setHeaderIfPresent adds a request header only when its value is nonempty.
func setHeaderIfPresent(req *http.Request, key, val string) {
	if val != "" {
		req.Header.Set(key, val)
	}
}

// setPreflightHeaders applies the configured origin, method, and requested headers.
func setPreflightHeaders(req *http.Request, opts preflightReq) {
	setHeaderIfPresent(req, "Origin", opts.origin)
	setHeaderIfPresent(req, "Access-Control-Request-Method", opts.method)
	setHeaderIfPresent(req, "Access-Control-Request-Headers", opts.headers)
}

// corsPreflightRequest sends an OPTIONS request and returns its response for inspection.
func corsPreflightRequest(t *testing.T, url string, req preflightReq) *http.Response {
	t.Helper()

	httpReq, err := http.NewRequestWithContext(t.Context(), http.MethodOptions, url, http.NoBody)
	require.NoError(t, err)
	setPreflightHeaders(httpReq, req)

	resp, err := http.DefaultClient.Do(httpReq)
	require.NoError(t, err)

	return resp
}

// corsGETRequest sends a GET request with the supplied origin.
func corsGETRequest(t *testing.T, url, origin string) *http.Response {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, http.NoBody)
	require.NoError(t, err)
	setHeaderIfPresent(req, "Origin", origin)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	return resp
}

// closeBody consumes and closes a response body before releasing idle connections.
func closeBody(t *testing.T, body io.ReadCloser) {
	t.Helper()

	_, err := io.Copy(io.Discard, body)
	assert.NoError(t, err)
	assert.NoError(t, body.Close())
	http.DefaultClient.CloseIdleConnections()
}
