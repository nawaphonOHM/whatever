// This is the text that must appear at the top of source files.

package rest

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestStartREST_StandardGroupE2E exercises versioned routes, probes, and missing paths.
func TestStartREST_StandardGroupE2E(t *testing.T) {
	port := getFreePort(t)
	setStartEnv(t, port)

	errCh := startRESTAsync(t, newStandardE2EBlueprint())
	baseURL := testBaseURL(port)

	assertStandardRoutes(t, baseURL)
	assertStandardProbesAndMissingPaths(t, baseURL)

	cancelAndWait(t, errCh)
}

// newStandardE2EBlueprint creates versioned and unversioned standard routes.
func newStandardE2EBlueprint() *BluePrint {
	regV2 := &RRestAPIRegistration{
		Group: APIGroupStandard, Version: 2, Prefix: "/orders",
		Apis: []*ExportableAPI{{
			Path: "/summary", Method: GET,
			Handler: func(Context) Response { return OK("orders-v2-summary") },
		}},
	}
	regV1 := &RRestAPIRegistration{
		Group: APIGroupStandard, Version: 1, Prefix: "/items",
		Apis: []*ExportableAPI{{
			Path: "/:id", Method: GET,
			Handler: func(c Context) Response { return OK("item-" + c.Param("id")) },
		}},
	}
	regV0 := &RRestAPIRegistration{
		Group: APIGroupStandard, Version: 0, Prefix: "/ping",
		Apis: []*ExportableAPI{{
			Path: "", Method: GET,
			Handler: func(Context) Response { return OK("standard-pong") },
		}},
	}

	return NewBluePrint().WithAPIs(regV2, regV1, regV0)
}

// assertStandardRoutes checks the standard routes and their response payloads.
func assertStandardRoutes(t *testing.T, baseURL string) {
	t.Helper()

	status, body := httpGetBody(t, baseURL+"/api/v2/orders/summary")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "orders-v2-summary")

	status, body = httpGetBody(t, baseURL+"/api/v1/items/99")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "item-99")

	status, body = httpGetBody(t, baseURL+"/api/ping")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "standard-pong")
}

// assertStandardProbesAndMissingPaths checks probes and rejects unprefixed routes.
func assertStandardProbesAndMissingPaths(t *testing.T, baseURL string) {
	t.Helper()
	assertStatusOK(t, baseURL+"/health")
	assertStatusOK(t, baseURL+"/ready")
	assertStatusNotFound(t, baseURL+"/orders/summary")
	assertStatusNotFound(t, baseURL+"/ping")
}
