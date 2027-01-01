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

type (
	// deprecationAborter exposes the abort operation used by test middleware.
	deprecationAborter interface {
		AbortWithStatus(int)
	}

	// deprecationDateCase specifies a date response and its expected output.
	deprecationDateCase struct {
		date       time.Time
		response   contracts.Response
		body       string
		name       string
		wantHeader string
		status     int
	}
)

const (
	// deprecationTestPath is the mounted deprecation date test endpoint.
	deprecationTestPath = "/api/v1/deprecation/date"
	// deprecationTestRoute is the route relative to the test registration.
	deprecationTestRoute = "/date"
	// deprecationTestDateHead names the response deprecation date header.
	deprecationTestDateHead = "Deprecation"
	// deprecationTestFractionalSecond supplies a half-second fraction in nanoseconds.
	deprecationTestFractionalSecond int64 = 500_000_000
	// deprecationTestLastNanosecond represents the final nanosecond of a second.
	deprecationTestLastNanosecond = 999_999_999
	// deprecationTestPastUnixSeconds supplies an earlier test date.
	deprecationTestPastUnixSeconds int64 = 1_700_000_000
	// deprecationTestFutureUnixSeconds supplies a later test date.
	deprecationTestFutureUnixSeconds int64 = 2_500_000_000
	// deprecationTestFortySecondUnixSeconds supplies a simple structured date.
	deprecationTestFortySecondUnixSeconds int64 = 42
	// deprecationTestFortySecondHeader is the formatted structured date for 42 seconds.
	deprecationTestFortySecondHeader = "@42"
	// deprecationTestSuccessBody is the JSON response body of the success fixture.
	deprecationTestSuccessBody = `{"result":"ok"}`
	// deprecationTestResultKey names the result field in the success fixture.
	deprecationTestResultKey = "result"
)

// deprecationTestRegistration groups APIs under the deprecation test prefix.
func deprecationTestRegistration(apis ...*contracts.ExportableAPI) []*contracts.RRestAPIRegistration {
	return []*contracts.RRestAPIRegistration{{
		Prefix:  "/deprecation",
		Version: 1,
		Apis:    apis,
	}}
}

// deprecationTestAPI constructs an API entry for a deprecation test.
func deprecationTestAPI(
	path contracts.Pathz,
	method contracts.HTTPMethod,
	handler contracts.Handler,
) *contracts.ExportableAPI {
	return &contracts.ExportableAPI{
		Path:    path,
		Method:  method,
		Handler: handler,
	}
}

// deprecationTestResponse constructs a response fixture with the given status and body.
func deprecationTestResponse(status int, body any) contracts.Response {
	return &testResponse{status: status, body: body}
}

// serveDeprecationDateResponse registers a dated route and serves a request to it.
func serveDeprecationDateResponse(
	t *testing.T,
	date time.Time,
	response contracts.Response,
) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	api := deprecationTestAPI(deprecationTestRoute, contracts.GET, func(contracts.Context) contracts.Response {
		return response
	})

	api.IsDeprecated = true
	api.DeprecationDate = &date
	require.NoError(t, RegisterRoutesWithVersion(engine, deprecationTestRegistration(api), ""))

	w := httptest.NewRecorder()
	engine.ServeHTTP(w, newBackgroundTestRequest(http.MethodGet, deprecationTestPath, nil))

	return w
}

// assertDeprecationDateResponse checks the status, date header and body for a case.
func assertDeprecationDateResponse(t *testing.T, tc deprecationDateCase) {
	t.Helper()

	w := serveDeprecationDateResponse(t, tc.date, tc.response)
	assert.Equal(t, tc.status, w.Code)
	assert.Equal(t, tc.wantHeader, w.Header().Get(deprecationTestDateHead))
	assert.Equal(t, tc.body, w.Body.String())
}

// deprecationAbortMiddleware records the date header before aborting the request.
func deprecationAbortMiddleware(
	t *testing.T,
	w http.ResponseWriter,
	observedHeader *string,
) contracts.Middleware {
	t.Helper()

	return func(ctx contracts.Context) {
		*observedHeader = w.Header().Get(deprecationTestDateHead)

		aborter, ok := ctx.(deprecationAborter)
		require.True(t, ok)
		aborter.AbortWithStatus(http.StatusForbidden)
	}
}
