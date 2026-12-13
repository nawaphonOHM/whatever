package server

import (
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func deprecationRegistration(api *contracts.ExportableAPI) []*contracts.RRestAPIRegistration {
	return []*contracts.RRestAPIRegistration{{
		Prefix: "/items",
		Apis:   []*contracts.ExportableAPI{api},
	}}
}

func validDeprecationAPI() *contracts.ExportableAPI {
	return &contracts.ExportableAPI{
		Path:   "/list",
		Method: contracts.GET,
		Handler: func(contracts.Context) contracts.Response {
			return nil
		},
	}
}

func TestValidateDeprecationMetadata(t *testing.T) {
	pastDate := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
	validCases := []struct {
		name string
		api  *contracts.ExportableAPI
	}{
		{name: "zero value metadata", api: validDeprecationAPI()},
		{
			name: "deprecated date",
			api: func() *contracts.ExportableAPI {
				api := validDeprecationAPI()
				api.IsDeprecated = true
				api.DeprecationDate = &pastDate
				return api
			}(),
		},
		{
			name: "maximum structured date with fractional second",
			api: func() *contracts.ExportableAPI {
				api := validDeprecationAPI()
				api.IsDeprecated = true
				date := time.Unix(maxStructuredDateUnixSeconds, 999_999_999)
				api.DeprecationDate = &date
				return api
			}(),
		},
		{
			name: "link without date",
			api: func() *contracts.ExportableAPI {
				api := validDeprecationAPI()
				api.DeprecationLink = "https://example.com/deprecation"
				return api
			}(),
		},
	}
	for _, tc := range validCases {
		t.Run(tc.name, func(t *testing.T) {
			routes, err := validateRegistrations(deprecationRegistration(tc.api))
			require.NoError(t, err)
			require.Len(t, routes, 1)
			assert.Equal(t, tc.api.DeprecationDate, routes[0].DeprecationDate)
			assert.Equal(t, tc.api.DeprecationLink, routes[0].DeprecationLink)
		})
	}

	invalidCases := []struct {
		name string
		api  *contracts.ExportableAPI
	}{
		{
			name: "missing date",
			api: func() *contracts.ExportableAPI {
				api := validDeprecationAPI()
				api.IsDeprecated = true
				return api
			}(),
		},
		{
			name: "date without flag",
			api: func() *contracts.ExportableAPI {
				api := validDeprecationAPI()
				api.DeprecationDate = &pastDate
				return api
			}(),
		},
		{
			name: "date below structured integer range",
			api: func() *contracts.ExportableAPI {
				api := validDeprecationAPI()
				api.IsDeprecated = true
				date := time.Unix(minStructuredDateUnixSeconds-1, 0)
				api.DeprecationDate = &date
				return api
			}(),
		},
		{
			name: "date above structured integer range",
			api: func() *contracts.ExportableAPI {
				api := validDeprecationAPI()
				api.IsDeprecated = true
				date := time.Unix(maxStructuredDateUnixSeconds+1, 0)
				api.DeprecationDate = &date
				return api
			}(),
		},
		{
			name: "link target delimiter",
			api: func() *contracts.ExportableAPI {
				api := validDeprecationAPI()
				api.DeprecationLink = "https://example.com/path>\nLink: <https://attacker.example>"
				return api
			}(),
		},
		{
			name: "malformed percent escape",
			api: func() *contracts.ExportableAPI {
				api := validDeprecationAPI()
				api.DeprecationLink = "https://example.com/%zz"
				return api
			}(),
		},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := validateRegistrations(deprecationRegistration(tc.api))
			require.ErrorIs(t, err, ErrInvalidDeprecation)
		})
	}
}

func TestValidateDeprecationMetadataSnapshotsValues(t *testing.T) {
	originalDate := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
	date := originalDate
	api := validDeprecationAPI()
	api.IsDeprecated = true
	api.DeprecationDate = &date
	api.DeprecationLink = "https://example.com/deprecation"

	routes, err := validateRegistrations(deprecationRegistration(api))
	require.NoError(t, err)
	require.Len(t, routes, 1)

	*api.DeprecationDate = date.Add(time.Hour)
	api.DeprecationLink = "https://example.com/changed"

	require.NotNil(t, routes[0].DeprecationDate)
	assert.Equal(t, originalDate, *routes[0].DeprecationDate)
	assert.Equal(t, "https://example.com/deprecation", routes[0].DeprecationLink)
}

func TestRegisterRoutesInvalidDeprecationDoesNotMountRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	api := validDeprecationAPI()
	api.IsDeprecated = true

	err := RegisterRoutesWithVersion(engine, deprecationRegistration(api), "1.0.0")
	require.ErrorIs(t, err, ErrInvalidDeprecation)
	assert.Empty(t, engine.Routes())
}
