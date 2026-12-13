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
	deprecationTestExistingLink = `<https://example.com/previous>; rel="previous"`
	deprecationTestLink         = "https://example.com/deprecation"
	deprecationTestExpectedLink = `<https://example.com/deprecation>; rel="deprecation"`
)

func TestRegisterRoutes_DeprecationLinkHeader(t *testing.T) {
	date := time.Unix(deprecationTestFortySecondUnixSeconds, 0)
	tests := []struct {
		date     *time.Time
		wantDate string
	}{
		{wantDate: ""},
		{date: &date, wantDate: deprecationTestFortySecondHeader},
	}
	for _, tc := range tests {
		t.Run(tc.wantDate, func(t *testing.T) {
			w := serveDeprecationLinkResponse(t, tc.date)
			assert.Equal(t, tc.wantDate, w.Header().Get(deprecationTestDateHead))
			assert.Equal(
				t,
				[]string{deprecationTestExistingLink, deprecationTestExpectedLink},
				w.Header().Values(headerLink),
			)
		})
	}
}

func serveDeprecationLinkResponse(t *testing.T, date *time.Time) *httptest.ResponseRecorder {
	t.Helper()
	engine := buildDeprecationLinkEngine(t, date)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, httptest.NewRequest(http.MethodGet, deprecationTestPath, nil))
	return w
}

func buildDeprecationLinkEngine(t *testing.T, date *time.Time) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(func(c *gin.Context) {
		c.Writer.Header().Add(headerLink, deprecationTestExistingLink)
	})
	api := deprecationLinkTestAPI(date)
	require.NoError(t, RegisterRoutesWithVersion(engine, deprecationTestRegistration(api), ""))
	return engine
}

func deprecationLinkTestAPI(date *time.Time) *contracts.ExportableAPI {
	api := deprecationTestAPI(deprecationTestRoute, contracts.GET, func(contracts.Context) contracts.Response {
		return testNoContent()
	})
	if date != nil {
		api.IsDeprecated = true
		api.DeprecationDate = date
	}
	api.DeprecationLink = deprecationTestLink
	return api
}

func TestRegisterRoutes_UnsafeDeprecationLinkDoesNotMountRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	api := deprecationTestAPI(deprecationTestRoute, contracts.GET, func(contracts.Context) contracts.Response {
		return testNoContent()
	})
	api.DeprecationLink = "https://example.com/path>\nLink: <https://attacker.example>"
	err := RegisterRoutesWithVersion(engine, deprecationTestRegistration(api), "")
	require.ErrorIs(t, err, ErrInvalidDeprecation)
	assert.Empty(t, engine.Routes())
}
