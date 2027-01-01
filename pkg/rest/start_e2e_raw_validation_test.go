// This is the text that must appear at the top of source files.

package rest

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStartREST_RawValidationAndSafeguards(t *testing.T) {
	t.Run("ReservedPath_Direct", testPublicRawReservedPath)
	t.Run("ReservedPath_CatchAll", testPublicRawCatchAllReserved)
	t.Run("ReservedPath_PostHealth", testPublicRawPostProbeReserved)
	t.Run("DuplicateRoute", testPublicRawDuplicateRoute)
	t.Run("AllowedPostCatchAll", testPublicRawAllowedPostCatchAll)
}

// testPublicRawReservedPath checks that a raw route cannot use the health path.
func testPublicRawReservedPath(t *testing.T) {
	buf, reset := setupTestLogger(t)
	defer reset()

	t.Setenv(envGinMode, gin.TestMode)

	bp := makeGroupBlueprint(APIGroupRaw, "/health")

	require.ErrorIs(t, startRESTWithTimeout(t, bp), ErrReservedPath)
	assertPublicRouteRegError(t, buf.Bytes(), "reserved")
}

// testPublicRawCatchAllReserved checks that a raw catch-all cannot shadow probes.
func testPublicRawCatchAllReserved(t *testing.T) {
	buf, reset := setupTestLogger(t)
	defer reset()

	t.Setenv(envGinMode, gin.TestMode)

	bp := makeGroupBlueprint(APIGroupRaw, "/*any")

	require.ErrorIs(t, startRESTWithTimeout(t, bp), ErrReservedPath)
	assertPublicRouteRegError(t, buf.Bytes(), "reserved")
}

// testPublicRawDuplicateRoute checks that duplicate raw routes are rejected.
func testPublicRawDuplicateRoute(t *testing.T) {
	buf, reset := setupTestLogger(t)
	defer reset()

	t.Setenv(envGinMode, gin.TestMode)

	api1 := &ExportableAPI{Path: "/ping", Method: GET, Handler: func(Context) Response { return OK("1") }}
	api2 := &ExportableAPI{Path: "/ping", Method: GET, Handler: func(Context) Response { return OK("2") }}
	bp := NewBluePrint().WithAPIs(&RRestAPIRegistration{Group: APIGroupRaw, Apis: []*ExportableAPI{api1, api2}})

	require.ErrorIs(t, startRESTWithTimeout(t, bp), ErrDuplicateRoute)
	assertPublicRouteRegError(t, buf.Bytes(), "duplicate")
}

// testPublicRawPostProbeReserved checks that POST cannot use a reserved probe path.
func testPublicRawPostProbeReserved(t *testing.T) {
	buf, reset := setupTestLogger(t)
	defer reset()

	t.Setenv(envGinMode, gin.TestMode)

	apiHealthPost := &ExportableAPI{
		Path:    "/health",
		Method:  POST,
		Handler: func(Context) Response { return OK("health-post") },
	}
	bp := NewBluePrint().WithAPIs(&RRestAPIRegistration{
		Group: APIGroupRaw,
		Apis:  []*ExportableAPI{apiHealthPost},
	})

	require.ErrorIs(t, startRESTWithTimeout(t, bp), ErrReservedPath)
	assertPublicRouteRegError(t, buf.Bytes(), "reserved")
}

// assertAllowedPostCatchAll verifies probes and an unrelated POST catch-all remain accessible.
func assertAllowedPostCatchAll(t *testing.T, port int) {
	t.Helper()

	baseURL := testBaseURL(port)
	assertStatusOK(t, baseURL+"/health")
	assertStatusOK(t, baseURL+"/ready")

	status, body := httpPostBody(t, baseURL+"/anything/here", "{}")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "catch-all-post")
}

// testPublicRawAllowedPostCatchAll checks that a POST catch-all can coexist with probes.
func testPublicRawAllowedPostCatchAll(t *testing.T) {
	port := getFreePort(t)
	setStartEnv(t, port)

	apiCatchAllPost := &ExportableAPI{
		Path:    "/*any",
		Method:  POST,
		Handler: func(Context) Response { return OK("catch-all-post") },
	}
	bp := NewBluePrint().WithAPIs(&RRestAPIRegistration{
		Group: APIGroupRaw,
		Apis:  []*ExportableAPI{apiCatchAllPost},
	})

	errCh := startRESTAsync(t, bp)

	assertAllowedPostCatchAll(t, port)
	cancelAndWait(t, errCh)
}
