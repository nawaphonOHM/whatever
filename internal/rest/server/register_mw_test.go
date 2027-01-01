// This is the text that must appear at the top of source files.

package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// mwPath is the relative path of the middleware order test route.
	mwPath = "/mw"
	// mwFullPath is the registered versioned path of the middleware order route.
	mwFullPath = "/api/v1/mw"
	// mwMarkerA records execution of the first middleware.
	mwMarkerA = "A"
	// mwMarkerB records execution of the second middleware.
	mwMarkerB = "B"
	// mwMarkerH records execution of the handler.
	mwMarkerH = "H"
	// mwOrderLen is the expected number of recorded execution steps.
	mwOrderLen = 3
)

// TestRegisterRoutes_MiddlewareOrder checks middleware onion order.
func TestRegisterRoutes_MiddlewareOrder(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)

	engine := gin.New()

	var order []string

	require.NoError(t, RegisterRoutesWithVersion(
		engine, mwOrderRegs(&order), "",
	))

	// Act
	w := httptest.NewRecorder()
	engine.ServeHTTP(
		w,
		newBackgroundTestRequest(http.MethodGet, mwFullPath, nil),
	)

	// Assert
	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.Equal(t, []string{mwMarkerA, mwMarkerB, mwMarkerH}, order)
	assert.Len(t, order, mwOrderLen)
}

// mwOrderRegs builds a registration that records middleware order.
func mwOrderRegs(order *[]string) []*contracts.RRestAPIRegistration {
	return []*contracts.RRestAPIRegistration{{
		Version: 1,
		Apis: []*contracts.ExportableAPI{{
			Path:   mwPath,
			Method: contracts.GET,
			Middleware: []contracts.Middleware{
				func(contracts.Context) { *order = append(*order, mwMarkerA) },
				func(contracts.Context) { *order = append(*order, mwMarkerB) },
			},
			Handler: func(contracts.Context) contracts.Response {
				*order = append(*order, mwMarkerH)
				return testNoContent()
			},
		}},
	}}
}
