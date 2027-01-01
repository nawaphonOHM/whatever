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

func TestRegisterRoutes_DeprecationDateIsRouteSpecific(t *testing.T) {
	engine := registerDeprecationScopeTestRoutes(t)
	tests := []struct {
		method string
		path   string
		want   string
	}{
		{method: http.MethodGet, path: "/api/v1/deprecation/same", want: deprecationTestFortySecondHeader},
		{method: http.MethodPost, path: "/api/v1/deprecation/same"},
		{method: http.MethodGet, path: "/api/v1/deprecation/plain"},
		{method: http.MethodGet, path: ReservedHealthPath},
		{method: http.MethodGet, path: ReservedReadyPath},
	}
	for _, tc := range tests {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			engine.ServeHTTP(w, newBackgroundTestRequest(tc.method, tc.path, nil))
			assert.Equal(t, tc.want, w.Header().Get(deprecationTestDateHead))
		})
	}
}

func TestRegisterRoutes_GlobalAbortPrecedesDeprecationDate(t *testing.T) {
	engine := registerGlobalAbortDeprecationTestRoute(t)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, newBackgroundTestRequest(http.MethodGet, deprecationTestPath, nil))
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Empty(t, w.Header().Get(deprecationTestDateHead))
}

// registerDeprecationScopeTestRoutes mounts deprecated and ordinary test routes.
func registerDeprecationScopeTestRoutes(t *testing.T) *gin.Engine {
	t.Helper()

	gin.SetMode(gin.TestMode)

	engine := gin.New()
	date := time.Unix(deprecationTestFortySecondUnixSeconds, 0)
	handler := func(contracts.Context) contracts.Response { return testNoContent() }
	registration := deprecationScopeTestRegistration(&date, handler)
	require.NoError(t, RegisterRoutesWithVersion(engine, registration, ""))

	return engine
}

// deprecationScopeTestRegistration builds routes for checking method and path scope.
func deprecationScopeTestRegistration(date *time.Time, handler contracts.Handler) []*contracts.RRestAPIRegistration {
	deprecatedAPI := deprecationTestAPI("/same", contracts.GET, handler)

	deprecatedAPI.IsDeprecated = true
	deprecatedAPI.DeprecationDate = date

	return deprecationTestRegistration(
		deprecatedAPI,
		deprecationTestAPI("/same", contracts.POST, handler),
		deprecationTestAPI("/plain", contracts.GET, handler),
	)
}

// registerGlobalAbortDeprecationTestRoute mounts a deprecated route behind aborting middleware.
func registerGlobalAbortDeprecationTestRoute(t *testing.T) *gin.Engine {
	t.Helper()

	gin.SetMode(gin.TestMode)

	engine := gin.New()
	engine.Use(func(c *gin.Context) {
		c.AbortWithStatus(http.StatusUnauthorized)
	})

	date := time.Unix(deprecationTestFortySecondUnixSeconds, 0)
	api := deprecationTestAPI(deprecationTestRoute, contracts.GET, func(contracts.Context) contracts.Response {
		return testOK("unexpected")
	})

	api.IsDeprecated = true
	api.DeprecationDate = &date
	require.NoError(t, RegisterRoutesWithVersion(engine, deprecationTestRegistration(api), ""))

	return engine
}
