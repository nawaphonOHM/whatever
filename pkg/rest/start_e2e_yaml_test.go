// This is the text that must appear at the top of source files.

package rest

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestStartREST_ValidYAMLFixture checks allowed and rejected origins from a YAML fixture.
func TestStartREST_ValidYAMLFixture(t *testing.T) {
	url, errCh := startCORSE2E(t, readCORSTestFixture(t, "valid_cors.yaml"), "")
	assertYAMLE2EAllowed(t, url)
	assertYAMLE2EDisallowed(t, url)
	cancelAndWait(t, errCh)
}

// TestStartREST_ValidYAMLWithRequestsFixture checks configured preflight request methods.
func TestStartREST_ValidYAMLWithRequestsFixture(t *testing.T) {
	yamlConfig := readCORSTestFixture(t, "valid_cors_with_requests.yaml")
	url, errCh := startCORSE2E(t, yamlConfig, "")
	assertYAMLRequestsPreflight(t, url)
	cancelAndWait(t, errCh)
}

// assertYAMLE2EAllowed checks a preflight from an allowed origin.
func assertYAMLE2EAllowed(t *testing.T, url string) {
	t.Helper()

	preflight := corsPreflightRequest(t, url, preflightReq{
		origin:  testAdminOrigin,
		method:  getMethod,
		headers: "Authorization",
	})
	defer http.DefaultClient.CloseIdleConnections()
	defer func() { assert.NoError(t, preflight.Body.Close()) }()
	defer drainBody(t, preflight.Body)

	assert.Equal(t, http.StatusNoContent, preflight.StatusCode)
	assertCORSHeaders(t, preflight, expectedCORS{
		origin:  testAdminOrigin,
		methods: yamlExpectedMethods,
		headers: yamlExpectedHeaders,
	})
}

// assertYAMLE2EDisallowed checks a preflight from a disallowed origin.
func assertYAMLE2EDisallowed(t *testing.T, url string) {
	t.Helper()

	disPre := corsPreflightRequest(t, url, preflightReq{
		origin: "https://unauthorized.org",
		method: getMethod,
	})
	defer http.DefaultClient.CloseIdleConnections()
	defer func() { assert.NoError(t, disPre.Body.Close()) }()
	defer drainBody(t, disPre.Body)

	assert.NotEqual(t, http.StatusNoContent, disPre.StatusCode)
	assertDisallowedCORS(t, disPre)
}

// assertYAMLRequestsPreflight checks the configured allowed methods and headers.
func assertYAMLRequestsPreflight(t *testing.T, url string) {
	t.Helper()

	preflight := corsPreflightRequest(t, url, preflightReq{
		origin:  testAppOrigin,
		method:  http.MethodPut,
		headers: "Authorization",
	})
	defer http.DefaultClient.CloseIdleConnections()
	defer func() { assert.NoError(t, preflight.Body.Close()) }()
	defer drainBody(t, preflight.Body)

	assert.Equal(t, http.StatusNoContent, preflight.StatusCode)
	assertCORSHeaders(t, preflight, expectedCORS{
		origin:  testAppOrigin,
		methods: "PUT, DELETE",
		headers: "Authorization, Content-Type",
	})
}
