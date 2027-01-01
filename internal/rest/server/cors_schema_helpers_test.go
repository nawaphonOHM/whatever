// This is the text that must appear at the top of source files.

package server

import (
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	// schemaTestCase describes invalid configuration and its expected error fragment.
	schemaTestCase struct {
		name    string
		content string
		wantErr string
	}
)

// runSchemaTestCases verifies schema errors for JSON configuration files.
func runSchemaTestCases(t *testing.T, cases []schemaTestCase) {
	t.Helper()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeTempConfigFile(t, "cors.json", tc.content)
			cfg, err := LoadAndValidateCORS(path)
			require.Error(t, err)
			assert.Nil(t, cfg)
			assert.Contains(t, err.Error(), schemaValidationErr)
			assert.Contains(t, err.Error(), tc.wantErr)
		})
	}
}

// runYAMLSchemaTestCases verifies schema errors for YAML configuration files.
func runYAMLSchemaTestCases(t *testing.T, cases []schemaTestCase) {
	t.Helper()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeTempConfigFile(t, "cors.yaml", tc.content)
			cfg, err := LoadAndValidateCORS(path)
			require.Error(t, err)
			assert.Nil(t, cfg)
			assert.Contains(t, err.Error(), schemaValidationErr)
			assert.Contains(t, err.Error(), tc.wantErr)
		})
	}
}

// assertCORSHeaders checks the expected preflight headers and Vary value.
func assertCORSHeaders(t *testing.T, rec *httptest.ResponseRecorder, exp expectedHeaders) {
	t.Helper()
	assert.Equal(t, exp.origin, rec.Header().Get("Access-Control-Allow-Origin"))
	assert.Equal(t, originHeaderVal, rec.Header().Get("Vary"))
	assert.Equal(t, exp.methods, rec.Header().Get("Access-Control-Allow-Methods"))
	assert.Equal(t, exp.headers, rec.Header().Get("Access-Control-Allow-Headers"))
}

// assertNoCORSHeaders checks that no CORS or Vary headers were emitted.
func assertNoCORSHeaders(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	assert.Empty(t, rec.Header().Get("Access-Control-Allow-Origin"))
	assert.Empty(t, rec.Header().Get("Access-Control-Allow-Methods"))
	assert.Empty(t, rec.Header().Get("Access-Control-Allow-Headers"))
	assert.Empty(t, rec.Header().Get("Vary"))
}

// assertDisallowedCORS checks that a disallowed origin only receives Vary.
func assertDisallowedCORS(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	assert.Empty(t, rec.Header().Get("Access-Control-Allow-Origin"))
	assert.Empty(t, rec.Header().Get("Access-Control-Allow-Methods"))
	assert.Empty(t, rec.Header().Get("Access-Control-Allow-Headers"))
	assert.Equal(t, originHeaderVal, rec.Header().Get("Vary"))
}
