// This is the text that must appear at the top of source files.

package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
	"github.com/stretchr/testify/require"
)

type (
	// preflightOpts supplies the origin, method and headers of a preflight request.
	preflightOpts struct {
		origin  string
		method  string
		headers string
	}

	// expectedHeaders holds expected CORS response header values.
	expectedHeaders struct {
		origin  string
		methods string
		headers string
	}
)

const (
	// testFilePerm restricts temporary configuration files to their owner.
	testFilePerm = 0o600
	// testCORSPathEnv names the legacy CORS path environment setting.
	testCORSPathEnv = "OHM9996_SERVER_CORS_PATH"
	// testCORSFixtureDir contains checked-in CORS configuration fixtures.
	testCORSFixtureDir = "testdata"
	// testPingPath is the mounted path of the shared ping endpoint.
	testPingPath = "/api/v1/ping"
	// testAppOrigin represents the application origin in CORS tests.
	testAppOrigin = "https://app.example.com"
	// testAdminOrigin represents the administrative origin in CORS tests.
	testAdminOrigin = "https://admin.example.com"
	// originHeaderVal is the expected Vary header value for CORS responses.
	originHeaderVal = "Origin"
	// patternMismatch identifies a schema pattern validation failure.
	patternMismatch = "Does not match pattern"
	// schemaValidationErr identifies an overall schema validation failure.
	schemaValidationErr = "failed schema validation"
	// postMethod is the POST method used in CORS fixtures.
	postMethod = "POST"
	// getMethod is the GET method used in CORS fixtures.
	getMethod = "GET"
	// jsonExpectedMethods preserves the expected JSON fixture method order.
	jsonExpectedMethods = "POST, GET"
	// yamlExpectedMethods preserves the expected YAML fixture method order.
	yamlExpectedMethods = "GET, POST"
)

// setCORSConfigurationEnv sets all CORS configuration inputs for a test.
func setCORSConfigurationEnv(t *testing.T, yamlConfig, jsonConfig, path string) {
	t.Helper()
	t.Setenv(testCORSYAMLEnv, yamlConfig)
	t.Setenv(testCORSJSONEnv, jsonConfig)
	t.Setenv(testCORSPathEnv, path)
}

// readCORSFixture reads a checked-in fixture from the CORS testdata directory.
func readCORSFixture(t *testing.T, filename string) string {
	t.Helper()

	content, err := os.ReadFile(filepath.Join(testCORSFixtureDir, filename))
	require.NoError(t, err)

	return string(content)
}

// writeTempConfigFile writes a configuration fixture in a test-owned directory.
func writeTempConfigFile(t *testing.T, filename, content string) string {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, filename)
	err := os.WriteFile(path, []byte(content), testFilePerm)
	require.NoError(t, err)

	return path
}

// createTestBlueprintWithRoute builds a blueprint with a single ping route.
func createTestBlueprintWithRoute() *contracts.BluePrint {
	api := &contracts.ExportableAPI{
		Path:   "/ping",
		Method: contracts.GET,
		Handler: func(contracts.Context) contracts.Response {
			return testOK("pong")
		},
	}
	reg := &contracts.RRestAPIRegistration{
		Version: 1,
		Prefix:  "/api",
		Apis:    []*contracts.ExportableAPI{api},
	}

	return contracts.NewBluePrint().WithAPIs(reg)
}

// setReqHeader sets a request header only when its value is nonempty.
func setReqHeader(req *http.Request, key, val string) {
	if val != "" {
		req.Header.Set(key, val)
	}
}

// executePreflight serves an OPTIONS request with the supplied CORS headers.
func executePreflight(srv *Server, path string, opts preflightOpts) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := newBackgroundTestRequest(http.MethodOptions, path, nil)
	setReqHeader(req, "Origin", opts.origin)
	setReqHeader(req, "Access-Control-Request-Method", opts.method)
	setReqHeader(req, "Access-Control-Request-Headers", opts.headers)
	srv.Engine.ServeHTTP(w, req)

	return w
}

// executeGET serves a GET request with an optional Origin header.
func executeGET(srv *Server, path, origin string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := newBackgroundTestRequest(http.MethodGet, path, nil)
	setReqHeader(req, "Origin", origin)
	srv.Engine.ServeHTTP(w, req)

	return w
}
