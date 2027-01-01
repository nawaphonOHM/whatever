// This is the text that must appear at the top of source files.

package rest

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestStartREST_EnvironmentYAML checks CORS configuration supplied as YAML.
func TestStartREST_EnvironmentYAML(t *testing.T) {
	url, errCh := startCORSE2E(t, readCORSTestFixture(t, "valid_cors.yaml"), "")
	assertEnvYAMLPreflight(t, url)
	cancelAndWait(t, errCh)
}

// TestStartREST_JSONPrecedence checks that JSON takes precedence over YAML.
func TestStartREST_JSONPrecedence(t *testing.T) {
	url, errCh := startCORSE2E(t, readCORSTestFixture(t, "valid_cors.yaml"), readCORSTestFixture(t, "valid_cors.json"))
	assertEnvJSONPreflight(t, url)
	cancelAndWait(t, errCh)
}

// TestStartREST_LegacyPathsAreIgnored checks that the legacy path does not enable CORS.
func TestStartREST_LegacyPathsAreIgnored(t *testing.T) {
	envPath := testdataFixturePath("valid_cors.yaml")
	url, errCh := startCORSE2EWithLegacyPath(t, envPath)
	assertDefaultDisabledPreflight(t, url)
	assertDefaultDisabledGET(t, url)
	cancelAndWait(t, errCh)
}

// startCORSE2EWithLegacyPath starts a server with only the legacy path configured.
func startCORSE2EWithLegacyPath(t *testing.T, envPath string) (string, *restServerRun) {
	t.Helper()

	port := getFreePort(t)
	setStartEnv(t, port)
	t.Setenv(envCORSYAMLKey, "")
	t.Setenv(envCORSJSONKey, "")
	t.Setenv(envCORSPathKey, envPath)

	errCh := startRESTAsync(t, newCORSBlueprintWithFixture())

	return pingURL(port), errCh
}

// assertEnvYAMLPreflight checks the preflight headers from the YAML fixture.
func assertEnvYAMLPreflight(t *testing.T, url string) {
	t.Helper()

	preflight := corsPreflightRequest(t, url, preflightReq{
		origin: testAppOrigin,
		method: getMethod,
	})
	defer http.DefaultClient.CloseIdleConnections()
	defer func() { assert.NoError(t, preflight.Body.Close()) }()
	defer drainBody(t, preflight.Body)

	assert.Equal(t, http.StatusNoContent, preflight.StatusCode)
	assertCORSHeaders(t, preflight, expectedCORS{
		origin:  testAppOrigin,
		methods: yamlExpectedMethods,
		headers: yamlExpectedHeaders,
	})
}

// assertEnvJSONPreflight checks the preflight headers from the JSON fixture.
func assertEnvJSONPreflight(t *testing.T, url string) {
	t.Helper()

	preflight := corsPreflightRequest(t, url, preflightReq{
		origin: testAppOrigin,
		method: postMethod,
	})
	defer http.DefaultClient.CloseIdleConnections()
	defer func() { assert.NoError(t, preflight.Body.Close()) }()
	defer drainBody(t, preflight.Body)

	assert.Equal(t, http.StatusNoContent, preflight.StatusCode)
	assertCORSHeaders(t, preflight, expectedCORS{
		origin:  testAppOrigin,
		methods: jsonExpectedMethods,
		headers: jsonExpectedHeaders,
	})
}
