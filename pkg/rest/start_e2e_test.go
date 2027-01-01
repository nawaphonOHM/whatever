// This is the text that must appear at the top of source files.

package rest

import (
	"testing"
)

// TestStartREST_Success boots, serves a registered route, then exits.
func TestStartREST_Success(t *testing.T) {
	port := getFreePort(t)
	setStartEnv(t, port)

	errCh := startRESTAsync(t, newTestE2EBlueprint())

	baseURL := testBaseURL(port)
	assertStatusOK(t, baseURL+"/api/v1/ping")
	assertStatusOK(t, baseURL+"/api/v1/items/42")
	assertStatusOK(t, baseURL+"/api/status")

	cancelAndWait(t, errCh)
}

func TestStartREST_InvalidCORSConfigurationContinuesStartup(t *testing.T) {
	tests := []struct {
		name       string
		yamlConfig string
		jsonConfig string
	}{
		{name: "missing configuration"},
		{name: "whitespace configuration", yamlConfig: " \t\n ", jsonConfig: " \t\n "},
		{name: "invalid JSON syntax", jsonConfig: `{"allow-origins": [`},
		{name: "invalid YAML syntax", yamlConfig: "allow-origins: [\n  -"},
		{name: "schema violation", jsonConfig: `{"unknown-property": true}`},
		{
			name:       "invalid JSON does not fall back to valid YAML",
			yamlConfig: "allow-origins:\n  - https://app.example.com\n",
			jsonConfig: `{"unknown-property": true}`,
		},
	}
	for i := range tests {
		tc := &tests[i]
		t.Run(tc.name, func(t *testing.T) {
			url, errCh := startCORSE2E(t, tc.yamlConfig, tc.jsonConfig)
			assertDefaultDisabledPreflight(t, url)
			assertDefaultDisabledGET(t, url)
			cancelAndWait(t, errCh)
		})
	}
}

// newTestE2EBlueprint creates a blueprint with sample versioned and unversioned routes.
func newTestE2EBlueprint() *BluePrint {
	regPing := &RRestAPIRegistration{
		Version: 1, Prefix: "/api",
		Apis: []*ExportableAPI{{
			Path: "/ping", Method: GET,
			Handler: func(Context) Response { return OK("pong") },
		}},
	}
	regItems := &RRestAPIRegistration{
		Version: 1, Prefix: "/items",
		Apis: []*ExportableAPI{{
			Path: "/:id", Method: GET,
			Handler: func(c Context) Response { return OK(c.Param("id")) },
		}},
	}
	regStatus := &RRestAPIRegistration{
		Version: 0, Prefix: "/status",
		Apis: []*ExportableAPI{{
			Path: "", Method: GET,
			Handler: func(Context) Response { return OK("healthy") },
		}},
	}

	return NewBluePrint().WithAPIs(regPing, regItems, regStatus)
}
