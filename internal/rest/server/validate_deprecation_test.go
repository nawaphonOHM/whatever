// This is the text that must appear at the top of source files.

package server

import (
	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
)

const (
	// deprecationValidationYear is the year used for the deprecation date fixture.
	deprecationValidationYear = 2024
)

// deprecationRegistration wraps a test API in an items registration.
func deprecationRegistration(api *contracts.ExportableAPI) []*contracts.RRestAPIRegistration {
	return []*contracts.RRestAPIRegistration{{
		Prefix: "/items",
		Apis:   []*contracts.ExportableAPI{api},
	}}
}

// validDeprecationAPI returns an API with valid default deprecation metadata.
func validDeprecationAPI() *contracts.ExportableAPI {
	return &contracts.ExportableAPI{
		Path:   "/list",
		Method: contracts.GET,
		Handler: func(contracts.Context) contracts.Response {
			return nil
		},
	}
}
