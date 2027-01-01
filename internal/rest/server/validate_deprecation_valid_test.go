// This is the text that must appear at the top of source files.

package server

import (
	"testing"
	"time"

	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateDeprecationMetadata_Valid(t *testing.T) {
	pastDate := time.Date(deprecationValidationYear, time.January, 1, 0, 0, 0, 0, time.UTC)
	validCases := []struct {
		api  *contracts.ExportableAPI
		name string
	}{
		{name: "zero value metadata", api: validDeprecationAPI()},
		{
			name: "deprecated date",
			api: configuredDeprecationAPI(func(api *contracts.ExportableAPI) {
				api.IsDeprecated = true
				api.DeprecationDate = &pastDate
			}),
		},
		{
			name: "maximum structured date with fractional second",
			api: configuredDeprecationAPI(func(api *contracts.ExportableAPI) {
				api.IsDeprecated = true

				date := time.Unix(maxStructuredDateUnixSeconds, maxStructuredDateNanoseconds)

				api.DeprecationDate = &date
			}),
		},
		{
			name: "link without date",
			api: configuredDeprecationAPI(func(api *contracts.ExportableAPI) {
				api.DeprecationLink = "https://example.com/deprecation"
			}),
		},
	}

	for _, tc := range validCases {
		t.Run(tc.name, func(t *testing.T) {
			routes := validateDeprecationTestRegistration(t, tc.api)
			assert.Equal(t, tc.api.DeprecationDate, routes[0].DeprecationDate)
			assert.Equal(t, tc.api.DeprecationLink, routes[0].DeprecationLink)
		})
	}
}

// configuredDeprecationAPI applies a metadata configuration to a valid test API.
func configuredDeprecationAPI(configure func(*contracts.ExportableAPI)) *contracts.ExportableAPI {
	api := validDeprecationAPI()
	configure(api)

	return api
}

// validateDeprecationTestRegistration validates a test API and requires one route.
func validateDeprecationTestRegistration(t *testing.T, api *contracts.ExportableAPI) []*validatedRoute {
	t.Helper()

	routes, err := validateRegistrations(deprecationRegistration(api))
	require.NoError(t, err)
	require.Len(t, routes, 1)

	return routes
}
