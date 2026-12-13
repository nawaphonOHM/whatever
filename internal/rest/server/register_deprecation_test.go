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
	deprecationTestPath     = "/api/v1/deprecation/date"
	deprecationTestDateHead = "Deprecation"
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
	date *time.Time,
	handler contracts.Handler,
	middlewares ...contracts.Middleware,
) *contracts.ExportableAPI {
	return &contracts.ExportableAPI{
		Path:            path,
		Method:          method,
		IsDeprecated:    date != nil,
		DeprecationDate: date,
		Handler:         handler,
		Middleware:      middlewares,
	}
}

func TestRegisterRoutes_DeprecationDateHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		date       time.Time
		status     int
		body       string
		wantHeader string
		response   contracts.Response
	}{
		{
			name:       "past date",
			date:       time.Unix(1_700_000_000, 0),
			status:     http.StatusOK,
			body:       `{"result":"ok"}`,
			wantHeader: "@1700000000",
			response:   &testResponse{status: http.StatusOK, body: map[string]string{"result": "ok"}},
		},
		{
			name:       "future date",
			date:       time.Unix(2_500_000_000, 0),
			status:     http.StatusInternalServerError,
			body:       `{"error":"failed"}`,
			wantHeader: "@2500000000",
			response:   &testResponse{status: http.StatusInternalServerError, body: map[string]string{"error": "failed"}},
		},
		{
			name:       "epoch",
			date:       time.Unix(0, 0),
			status:     http.StatusNoContent,
			body:       "",
			wantHeader: "@0",
			response:   testNoContent(),
		},
		{
			name:       "negative fractional date truncates to Unix second",
			date:       time.Unix(-1, 500_000_000),
			status:     http.StatusOK,
			body:       `{"result":"ok"}`,
			wantHeader: "@-1",
			response:   &testResponse{status: http.StatusOK, body: map[string]string{"result": "ok"}},
		},
		{
			name:       "positive fractional date truncates to Unix second",
			date:       time.Unix(1, 500_000_000),
			status:     http.StatusOK,
			body:       `{"result":"ok"}`,
			wantHeader: "@1",
			response:   &testResponse{status: http.StatusOK, body: map[string]string{"result": "ok"}},
		},
		{
			name:       "minimum structured date",
			date:       time.Unix(minStructuredDateUnixSeconds, 0),
			status:     http.StatusOK,
			body:       `{"result":"ok"}`,
			wantHeader: "@-999999999999999",
			response:   &testResponse{status: http.StatusOK, body: map[string]string{"result": "ok"}},
		},
		{
			name:       "maximum structured date",
			date:       time.Unix(maxStructuredDateUnixSeconds, 999_999_999),
			status:     http.StatusOK,
			body:       `{"result":"ok"}`,
			wantHeader: "@999999999999999",
			response:   &testResponse{status: http.StatusOK, body: map[string]string{"result": "ok"}},
		},
		{
			name:       "downstream response can override header",
			date:       time.Unix(42, 0),
			status:     http.StatusOK,
			body:       `{"result":"ok"}`,
			wantHeader: "@99",
			response:   (&testResponse{status: http.StatusOK, body: map[string]string{"result": "ok"}}).WithHeader(deprecationTestDateHead, "@99"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			engine := gin.New()
			date := tc.date
			registration := deprecationTestRegistration(deprecationTestAPI(
				"/date",
				contracts.GET,
				&date,
				func(contracts.Context) contracts.Response { return tc.response },
			))
			require.NoError(t, RegisterRoutesWithVersion(engine, registration, ""))

			w := httptest.NewRecorder()
			engine.ServeHTTP(w, httptest.NewRequest(http.MethodGet, deprecationTestPath, nil))

			assert.Equal(t, tc.status, w.Code)
			assert.Equal(t, tc.wantHeader, w.Header().Get(deprecationTestDateHead))
			assert.Equal(t, tc.body, w.Body.String())
		})
	}
}

func TestRegisterRoutes_DeprecationDateBeforeEndpointMiddlewareAbort(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	date := time.Unix(42, 0)
	w := httptest.NewRecorder()
	observedHeader := ""
	handlerCalled := false
	middleware := func(ctx contracts.Context) {
		observedHeader = w.Header().Get(deprecationTestDateHead)
		aborter, ok := ctx.(deprecationAborter)
		require.True(t, ok)
		aborter.AbortWithStatus(http.StatusForbidden)
	}
	registration := deprecationTestRegistration(deprecationTestAPI(
		"/date",
		contracts.GET,
		&date,
		func(contracts.Context) contracts.Response {
			handlerCalled = true
			return testOK("unexpected")
		},
		middleware,
	))
	require.NoError(t, RegisterRoutesWithVersion(engine, registration, ""))

	engine.ServeHTTP(w, httptest.NewRequest(http.MethodGet, deprecationTestPath, nil))

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Equal(t, "@42", observedHeader)
	assert.Equal(t, "@42", w.Header().Get(deprecationTestDateHead))
	assert.False(t, handlerCalled)
}

func TestRegisterRoutes_DeprecationDateIsRouteSpecific(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	date := time.Unix(42, 0)
	handler := func(contracts.Context) contracts.Response { return testNoContent() }
	registration := deprecationTestRegistration(
		deprecationTestAPI("/same", contracts.GET, &date, handler),
		deprecationTestAPI("/same", contracts.POST, nil, handler),
		deprecationTestAPI("/plain", contracts.GET, nil, handler),
	)
	require.NoError(t, RegisterRoutesWithVersion(engine, registration, ""))

	tests := []struct {
		method string
		path   string
		want   string
	}{
		{method: http.MethodGet, path: "/api/v1/deprecation/same", want: "@42"},
		{method: http.MethodPost, path: "/api/v1/deprecation/same"},
		{method: http.MethodGet, path: "/api/v1/deprecation/plain"},
		{method: http.MethodGet, path: ReservedHealthPath},
		{method: http.MethodGet, path: ReservedReadyPath},
	}
	for _, tc := range tests {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			engine.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
			assert.Equal(t, tc.want, w.Header().Get(deprecationTestDateHead))
		})
	}
}

func TestRegisterRoutes_GlobalAbortPrecedesDeprecationDate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(func(c *gin.Context) {
		c.AbortWithStatus(http.StatusUnauthorized)
	})
	date := time.Unix(42, 0)
	registration := deprecationTestRegistration(deprecationTestAPI(
		"/date",
		contracts.GET,
		&date,
		func(contracts.Context) contracts.Response { return testOK("unexpected") },
	))
	require.NoError(t, RegisterRoutesWithVersion(engine, registration, ""))

	w := httptest.NewRecorder()
	engine.ServeHTTP(w, httptest.NewRequest(http.MethodGet, deprecationTestPath, nil))

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Empty(t, w.Header().Get(deprecationTestDateHead))
}

func TestRegisterRoutes_DeprecationLinkHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const (
		existingLink    = `<https://example.com/previous>; rel="previous"`
		deprecationLink = "https://example.com/deprecation"
	)
	tests := []struct {
		name      string
		date      *time.Time
		wantDate  string
		wantLinks []string
	}{
		{
			name:      "link without date preserves existing link values",
			wantLinks: []string{existingLink, `<https://example.com/deprecation>; rel="deprecation"`},
		},
		{
			name:      "date and link",
			date:      func() *time.Time { date := time.Unix(42, 0); return &date }(),
			wantDate:  "@42",
			wantLinks: []string{existingLink, `<https://example.com/deprecation>; rel="deprecation"`},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			engine := gin.New()
			engine.Use(func(c *gin.Context) {
				c.Writer.Header().Add(headerLink, existingLink)
			})
			api := deprecationTestAPI(
				"/date",
				contracts.GET,
				tc.date,
				func(contracts.Context) contracts.Response { return testNoContent() },
			)
			api.DeprecationLink = deprecationLink
			require.NoError(t, RegisterRoutesWithVersion(engine, deprecationTestRegistration(api), ""))

			w := httptest.NewRecorder()
			engine.ServeHTTP(w, httptest.NewRequest(http.MethodGet, deprecationTestPath, nil))

			assert.Equal(t, tc.wantDate, w.Header().Get(deprecationTestDateHead))
			assert.Equal(t, tc.wantLinks, w.Header().Values(headerLink))
		})
	}
}

func TestRegisterRoutes_UnsafeDeprecationLinkDoesNotMountRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	api := deprecationTestAPI(
		"/date",
		contracts.GET,
		nil,
		func(contracts.Context) contracts.Response { return testNoContent() },
	)
	api.DeprecationLink = "https://example.com/path>\nLink: <https://attacker.example>"

	err := RegisterRoutesWithVersion(engine, deprecationTestRegistration(api), "")

	require.ErrorIs(t, err, ErrInvalidDeprecation)
	assert.Empty(t, engine.Routes())
}
