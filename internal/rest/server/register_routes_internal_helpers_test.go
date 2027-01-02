package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
	"github.com/stretchr/testify/require"
)

// sampleRegs supplies registered routes to in-package server tests.
func sampleRegs() []*contracts.RRestAPIRegistration {
	return []*contracts.RRestAPIRegistration{{
		Version: 1,
		Prefix:  "/items",
		Apis: []*contracts.ExportableAPI{{
			Path:   "",
			Method: contracts.GET,
			Handler: func(contracts.Context) contracts.Response {
				return testOK([]string{"item1", "item2"})
			},
		}},
	}}
}

// getJSON serves a GET request and returns its status and body.
func getJSON(t *testing.T, engine *gin.Engine, path string) (int, []byte) {
	t.Helper()
	response := httptest.NewRecorder()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	require.NoError(t, err)
	engine.ServeHTTP(response, request)
	return response.Code, response.Body.Bytes()
}