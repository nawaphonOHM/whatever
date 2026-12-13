package server

import "github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"

const deprecationValidationYear = 2024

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
