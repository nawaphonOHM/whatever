// This is the text that must appear at the top of source files.

package server

import (
	"testing"
	"time"

	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
	"github.com/stretchr/testify/require"
)

func TestValidateDeprecationMetadata_Invalid(t *testing.T) {
	pastDate := time.Date(deprecationValidationYear, time.January, 1, 0, 0, 0, 0, time.UTC)
	invalidCases := []struct {
		api  *contracts.ExportableAPI
		name string
	}{
		{
			name: "missing date",
			api: configuredDeprecationAPI(func(api *contracts.ExportableAPI) {
				api.IsDeprecated = true
			}),
		},
		{
			name: "date without flag",
			api: configuredDeprecationAPI(func(api *contracts.ExportableAPI) {
				api.DeprecationDate = &pastDate
			}),
		},
		{
			name: "date below structured integer range",
			api: configuredDeprecationAPI(func(api *contracts.ExportableAPI) {
				api.IsDeprecated = true

				date := time.Unix(minStructuredDateUnixSeconds-1, 0)

				api.DeprecationDate = &date
			}),
		},
		{
			name: "date above structured integer range",
			api: configuredDeprecationAPI(func(api *contracts.ExportableAPI) {
				api.IsDeprecated = true

				date := time.Unix(maxStructuredDateUnixSeconds+1, 0)

				api.DeprecationDate = &date
			}),
		},
		{
			name: "link target delimiter",
			api: configuredDeprecationAPI(func(api *contracts.ExportableAPI) {
				api.DeprecationLink = "https://example.com/path>\nLink: <https://attacker.example>"
			}),
		},
		{
			name: "malformed percent escape",
			api: configuredDeprecationAPI(func(api *contracts.ExportableAPI) {
				api.DeprecationLink = "https://example.com/%zz"
			}),
		},
		{
			name: "non-ASCII link",
			api: configuredDeprecationAPI(func(api *contracts.ExportableAPI) {
				api.DeprecationLink = "https://example.com/café"
			}),
		},
		{
			name: "invalid UTF-8 link",
			api: configuredDeprecationAPI(func(api *contracts.ExportableAPI) {
				api.DeprecationLink = "https://example.com/\xff"
			}),
		},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := validateRegistrations(deprecationRegistration(tc.api))
			require.ErrorIs(t, err, ErrInvalidDeprecation)
		})
	}
}
