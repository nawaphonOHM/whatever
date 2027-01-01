// This is the text that must appear at the top of source files.

package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegisterRoutes_DeprecationDateBeforeEndpointMiddlewareAbort(t *testing.T) {
	w := httptest.NewRecorder()
	observedHeader := ""
	handlerCalled := false
	engine := registerAbortedDeprecationRoute(t, w, &observedHeader, &handlerCalled)
	engine.ServeHTTP(w, newBackgroundTestRequest(http.MethodGet, deprecationTestPath, nil))
	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Equal(t, deprecationTestFortySecondHeader, observedHeader)
	assert.Equal(t, deprecationTestFortySecondHeader, w.Header().Get(deprecationTestDateHead))
	assert.False(t, handlerCalled)
}

// registerAbortedDeprecationRoute mounts a deprecated route with aborting endpoint middleware.
func registerAbortedDeprecationRoute(
	t *testing.T,
	w http.ResponseWriter,
	observedHeader *string,
	handlerCalled *bool,
) *gin.Engine {
	t.Helper()

	gin.SetMode(gin.TestMode)

	engine := gin.New()
	date := time.Unix(deprecationTestFortySecondUnixSeconds, 0)
	api := deprecationTestAPI(deprecationTestRoute, contracts.GET, func(contracts.Context) contracts.Response {
		*handlerCalled = true
		return testOK("unexpected")
	})

	api.IsDeprecated = true
	api.DeprecationDate = &date
	api.Middleware = []contracts.Middleware{deprecationAbortMiddleware(t, w, observedHeader)}
	require.NoError(t, RegisterRoutesWithVersion(engine, deprecationTestRegistration(api), ""))

	return engine
}
