// This is the text that must appear at the top of source files.

package server

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// jsonExpectedHeaders is the allowed header list in the JSON CORS fixture.
	jsonExpectedHeaders = "Authorization, Content-Type, X-Request-ID"
)

// TestNewFromBluePrint_ValidJSONFixture verifies server initialization from JSON fixture.
func TestNewFromBluePrint_ValidJSONFixture(t *testing.T) {
	t.Setenv(envGinMode, gin.TestMode)
	setCORSConfigurationEnv(t, "", readCORSFixture(t, "valid_cors.json"), "")

	srv, err := NewFromBluePrint(createTestBlueprintWithRoute())
	require.NoError(t, err)

	assertJSONPreflights(t, srv)
	assertJSONGETs(t, srv)
}

// assertJSONPreflights checks allowed and disallowed preflights for the JSON fixture.
func assertJSONPreflights(t *testing.T, srv *Server) {
	t.Helper()

	appPre := executePreflight(srv, testPingPath, preflightOpts{
		origin:  testAppOrigin,
		method:  postMethod,
		headers: "Authorization, Content-Type",
	})
	assert.Equal(t, http.StatusNoContent, appPre.Code)
	assertCORSHeaders(t, appPre, expectedHeaders{
		origin:  testAppOrigin,
		methods: jsonExpectedMethods,
		headers: jsonExpectedHeaders,
	})

	disPre := executePreflight(srv, testPingPath, preflightOpts{
		origin: "https://malicious.org",
		method: postMethod,
	})
	assert.NotEqual(t, http.StatusNoContent, disPre.Code)
	assertDisallowedCORS(t, disPre)
}

// assertJSONGETs checks CORS headers on allowed, disallowed and origin-free GETs.
func assertJSONGETs(t *testing.T, srv *Server) {
	t.Helper()

	appGET := executeGET(srv, testPingPath, testAppOrigin)
	assert.Equal(t, http.StatusOK, appGET.Code)
	assertCORSHeaders(t, appGET, expectedHeaders{
		origin:  testAppOrigin,
		methods: jsonExpectedMethods,
		headers: jsonExpectedHeaders,
	})

	disGET := executeGET(srv, testPingPath, "https://malicious.org")
	assert.Equal(t, http.StatusOK, disGET.Code)
	assertDisallowedCORS(t, disGET)

	noOrgGET := executeGET(srv, testPingPath, "")
	assert.Equal(t, http.StatusOK, noOrgGET.Code)
	assertDisallowedCORS(t, noOrgGET)
}
