// This is the text that must appear at the top of source files.

package rest

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestStartREST_DefaultCORS checks that CORS is disabled without configuration.
func TestStartREST_DefaultCORS(t *testing.T) {
	url, errCh := startCORSE2E(t, "", "")
	assertDefaultDisabledPreflight(t, url)
	assertDefaultDisabledGET(t, url)
	cancelAndWait(t, errCh)
}

// assertDefaultDisabledPreflight checks that an unconfigured preflight is rejected.
func assertDefaultDisabledPreflight(t *testing.T, url string) {
	t.Helper()

	preflight := corsPreflightRequest(t, url, preflightReq{
		origin: "https://example.com",
		method: http.MethodGet,
	})
	defer http.DefaultClient.CloseIdleConnections()
	defer func() { assert.NoError(t, preflight.Body.Close()) }()
	defer drainBody(t, preflight.Body)

	assert.NotEqual(t, http.StatusNoContent, preflight.StatusCode)
	assertNoCORSHeaders(t, preflight)
}

// assertDefaultDisabledGET checks that an ordinary GET succeeds without CORS headers.
func assertDefaultDisabledGET(t *testing.T, url string) {
	t.Helper()

	getResp := corsGETRequest(t, url, "https://example.com")
	defer http.DefaultClient.CloseIdleConnections()
	defer func() { assert.NoError(t, getResp.Body.Close()) }()
	defer drainBody(t, getResp.Body)

	assert.Equal(t, http.StatusOK, getResp.StatusCode)
	assertNoCORSHeaders(t, getResp)
}

// startCORSE2E starts a server with the supplied environment-based CORS configuration.
func startCORSE2E(t *testing.T, yamlConfig, jsonConfig string) (string, *restServerRun) {
	t.Helper()

	port := getFreePort(t)
	setStartEnv(t, port)
	t.Setenv(envCORSYAMLKey, yamlConfig)
	t.Setenv(envCORSJSONKey, jsonConfig)
	t.Setenv(envCORSPathKey, "")

	errCh := startRESTAsync(t, newCORSBlueprintWithFixture())

	return pingURL(port), errCh
}

// assertCORSHeaders checks the expected allow and vary headers.
func assertCORSHeaders(t *testing.T, resp *http.Response, exp expectedCORS) {
	t.Helper()
	assert.Equal(t, exp.origin, resp.Header.Get("Access-Control-Allow-Origin"))
	assert.Equal(t, testHeaderOrigin, resp.Header.Get("Vary"))
	assert.Equal(t, exp.methods, resp.Header.Get("Access-Control-Allow-Methods"))
	assert.Equal(t, exp.headers, resp.Header.Get("Access-Control-Allow-Headers"))
}

// assertNoCORSHeaders checks that no CORS response headers are present.
func assertNoCORSHeaders(t *testing.T, resp *http.Response) {
	t.Helper()
	assert.Empty(t, resp.Header.Get("Access-Control-Allow-Origin"))
	assert.Empty(t, resp.Header.Get("Access-Control-Allow-Methods"))
	assert.Empty(t, resp.Header.Get("Access-Control-Allow-Headers"))
	assert.Empty(t, resp.Header.Get("Vary"))
}

// assertDisallowedCORS checks that a rejected origin has no allow headers.
func assertDisallowedCORS(t *testing.T, resp *http.Response) {
	t.Helper()
	assert.Empty(t, resp.Header.Get("Access-Control-Allow-Origin"))
	assert.Empty(t, resp.Header.Get("Access-Control-Allow-Methods"))
	assert.Empty(t, resp.Header.Get("Access-Control-Allow-Headers"))
	assert.Equal(t, testHeaderOrigin, resp.Header.Get("Vary"))
}
