// This is the text that must appear at the top of source files.

package rest_test

import (
	"net/http"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Each supported method exposes the corresponding standard HTTP name.
func TestHTTPMethod(t *testing.T) {
	cases := map[rest.HTTPMethod]string{
		rest.GET: http.MethodGet, rest.HEAD: http.MethodHead,
		rest.POST: http.MethodPost, rest.PUT: http.MethodPut,
		rest.PATCH: http.MethodPatch, rest.DELETE: http.MethodDelete,
		rest.OPTIONS: http.MethodOptions, rest.CONNECT: http.MethodConnect,
		rest.TRACE: http.MethodTrace,
	}
	for method, name := range cases {
		assert.Equal(t, name, method.GetName())
		assert.Equal(t, name, method.String())
		assert.True(t, method.IsValid())
	}
}

// An unsupported method is invalid and GetName rejects it.
func TestHTTPMethod_Invalid(t *testing.T) {
	method := rest.HTTPMethod(999)
	assert.False(t, method.IsValid())
	assert.Contains(t, method.String(), "UNKNOWN")
	assert.Panics(t, func() { method.GetName() })
}

// Registration preserves the route and grouping fields supplied by callers.
func TestRestAPIRegistrationStructure(t *testing.T) {
	api := &rest.ExportableAPI{Path: "/status", Method: rest.GET}
	reg := &rest.RRestAPIRegistration{
		Prefix: "/api", Apis: []*rest.ExportableAPI{api},
		Version: rest.APIVersioning(1),
		Group:   rest.APIGroupStandard,
	}
	assert.Equal(t, rest.Pathz("/api"), reg.Prefix)
	assert.Equal(t, rest.APIVersioning(1), reg.Version)
	assert.Equal(t, rest.APIGroupStandard, reg.Group)
	require.Len(t, reg.Apis, 1)
	assert.Equal(t, rest.Pathz("/status"), reg.Apis[0].Path)
	assert.Equal(t, rest.GET, reg.Apis[0].Method)
}

// Group constants retain their public serialized values.
func TestAPIGroupConstants(t *testing.T) {
	assert.Equal(t, "standard", string(rest.APIGroupStandard))
	assert.Equal(t, "raw", string(rest.APIGroupRaw))
}

// Registered handlers and middleware remain callable through their contracts.
func TestHandlerAndMiddlewareContracts(t *testing.T) {
	called := false
	api := rest.ExportableAPI{
		Handler:    func(rest.Context) rest.Response { return rest.OK("value") },
		Middleware: []rest.Middleware{func(rest.Context) { called = true }},
	}
	api.Middleware[0](nil)

	response := api.Handler(nil)

	assert.True(t, called)
	assert.Equal(t, http.StatusOK, response.StatusCode())
}
