// This is the text that must appear at the top of source files.

package rest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

type (
	// preflightReq describes the CORS headers sent by a preflight request.
	preflightReq struct {
		origin  string
		method  string
		headers string
	}

	// expectedCORS describes the CORS headers expected in a response.
	expectedCORS struct {
		origin  string
		methods string
		headers string
	}
)

const (
	// testAppOrigin is the application origin used by CORS requests.
	testAppOrigin = "https://app.example.com"
	// testAdminOrigin is the administrative origin used by CORS requests.
	testAdminOrigin = "https://admin.example.com"
	// testHeaderOrigin is the expected Vary header for origin-dependent responses.
	testHeaderOrigin = "Origin"
	// postMethod is the POST method used in CORS preflight requests.
	postMethod = "POST"
	// getMethod is the GET method used in CORS preflight requests.
	getMethod = "GET"
	// jsonExpectedMethods is the allowed method list from the JSON fixture.
	jsonExpectedMethods = "POST, GET"
	// yamlExpectedMethods is the allowed method list from the YAML fixture.
	yamlExpectedMethods = "GET, POST"
	// jsonExpectedHeaders is the allowed header list from the JSON fixture.
	jsonExpectedHeaders = "Authorization, Content-Type, X-Request-ID"
	// yamlExpectedHeaders is the allowed header list from the YAML fixture.
	yamlExpectedHeaders = "Authorization, Content-Type, Accept"
	// envCORSPathKey selects the CORS configuration file path.
	envCORSPathKey = "OHM9996_SERVER_CORS_PATH"
	// envCORSYAMLKey supplies inline YAML CORS configuration.
	envCORSYAMLKey = "OHM9996_SERVER_CORS_YML_YAML"
	// envCORSJSONKey supplies inline JSON CORS configuration.
	envCORSJSONKey = "OHM9996_SERVER_CORS_JSON"
)

// pingURL returns the versioned ping endpoint for the test server.
func pingURL(port int) string {
	return testBaseURL(port) + "/api/v1/ping"
}

// newCORSBlueprintWithFixture registers the ping route used by CORS tests.
func newCORSBlueprintWithFixture() *BluePrint {
	regPing := &RRestAPIRegistration{
		Version: 1,
		Prefix:  "/api",
		Apis: []*ExportableAPI{{
			Path:   "/ping",
			Method: GET,
			Handler: func(Context) Response {
				return OK("pong")
			},
		}},
	}

	return NewBluePrint().WithAPIs(regPing)
}

// testdataFixturePath resolves a fixture name relative to the package testdata directory.
func testdataFixturePath(filename string) string {
	return filepath.Join("testdata", filename)
}

// readCORSTestFixture reads a CORS configuration fixture or fails the test.
func readCORSTestFixture(t *testing.T, filename string) string {
	t.Helper()

	content, err := os.ReadFile(testdataFixturePath(filename))
	require.NoError(t, err)

	return string(content)
}
