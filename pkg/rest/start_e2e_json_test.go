// This is the text that must appear at the top of source files.

package rest

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestStartREST_ValidJSONFixture checks CORS behavior using a JSON fixture.
func TestStartREST_ValidJSONFixture(t *testing.T) {
	url, errCh := startCORSE2E(t, "", readCORSTestFixture(t, "valid_cors.json"))
	assertJSONE2EPreflights(t, url)
	assertJSONE2EGETs(t, url)
	cancelAndWait(t, errCh)
}

// assertJSONE2EPreflights checks allowed and disallowed preflights against JSON configuration.
func assertJSONE2EPreflights(t *testing.T, url string) {
	t.Helper()

	appPre := corsPreflightRequest(t, url, preflightReq{
		origin:  testAppOrigin,
		method:  postMethod,
		headers: "Authorization, Content-Type",
	})
	defer http.DefaultClient.CloseIdleConnections()
	defer func() { assert.NoError(t, appPre.Body.Close()) }()
	defer drainBody(t, appPre.Body)

	assert.Equal(t, http.StatusNoContent, appPre.StatusCode)
	assertCORSHeaders(t, appPre, expectedCORS{
		origin:  testAppOrigin,
		methods: jsonExpectedMethods,
		headers: jsonExpectedHeaders,
	})

	disPre := corsPreflightRequest(t, url, preflightReq{
		origin: "https://malicious.org",
		method: postMethod,
	})
	defer http.DefaultClient.CloseIdleConnections()
	defer func() { assert.NoError(t, disPre.Body.Close()) }()
	defer drainBody(t, disPre.Body)

	assert.NotEqual(t, http.StatusNoContent, disPre.StatusCode)
	assertDisallowedCORS(t, disPre)
}

// assertJSONE2EGETs checks CORS headers on allowed and disallowed GET requests.
func assertJSONE2EGETs(t *testing.T, url string) {
	t.Helper()

	appGET := corsGETRequest(t, url, testAppOrigin)
	defer http.DefaultClient.CloseIdleConnections()
	defer func() { assert.NoError(t, appGET.Body.Close()) }()
	defer drainBody(t, appGET.Body)

	assert.Equal(t, http.StatusOK, appGET.StatusCode)
	assertCORSHeaders(t, appGET, expectedCORS{
		origin:  testAppOrigin,
		methods: jsonExpectedMethods,
		headers: jsonExpectedHeaders,
	})

	disGET := corsGETRequest(t, url, "https://malicious.org")
	defer http.DefaultClient.CloseIdleConnections()
	defer func() { assert.NoError(t, disGET.Body.Close()) }()
	defer drainBody(t, disGET.Body)

	assert.Equal(t, http.StatusOK, disGET.StatusCode)
	assertDisallowedCORS(t, disGET)
}
