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

const (
	deprecationTestPath                         = "/api/v1/deprecation/date"
	deprecationTestRoute                        = "/date"
	deprecationTestDateHead                     = "Deprecation"
	deprecationTestFractionalSecond       int64 = 500_000_000
	deprecationTestLastNanosecond               = 999_999_999
	deprecationTestPastUnixSeconds        int64 = 1_700_000_000
	deprecationTestFutureUnixSeconds      int64 = 2_500_000_000
	deprecationTestFortySecondUnixSeconds int64 = 42
	deprecationTestFortySecondHeader            = "@42"
	deprecationTestSuccessBody                  = `{"result":"ok"}`
	deprecationTestResultKey                    = "result"
)

type deprecationAborter interface {
	AbortWithStatus(int)
}

func deprecationTestRegistration(apis ...*contracts.ExportableAPI) []*contracts.RRestAPIRegistration {
	return []*contracts.RRestAPIRegistration{{
		Prefix:  "/deprecation",
		Version: 1,
		Apis:    apis,
	}}
}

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

type deprecationDateCase struct {
	date       time.Time
	response   contracts.Response
	body       string
	name       string
	wantHeader string
	status     int
}

func deprecationTestResponse(status int, body any) contracts.Response {
	return &testResponse{status: status, body: body}
}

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
	engine.ServeHTTP(w, httptest.NewRequest(http.MethodGet, deprecationTestPath, nil))
	return w
}

func assertDeprecationDateResponse(t *testing.T, tc deprecationDateCase) {
	t.Helper()
	w := serveDeprecationDateResponse(t, tc.date, tc.response)
	assert.Equal(t, tc.status, w.Code)
	assert.Equal(t, tc.wantHeader, w.Header().Get(deprecationTestDateHead))
	assert.Equal(t, tc.body, w.Body.String())
}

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
