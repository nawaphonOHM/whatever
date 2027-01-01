// This is the text that must appear at the top of source files.

package rest

import (
	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
)

type (
	// APIGroup represents the API registration group mode.
	APIGroup = contracts.APIGroup

	// ExportableAPI defines a single API route endpoint.
	ExportableAPI = contracts.ExportableAPI

	// RRestAPIRegistration groups APIs under a common prefix and version.
	RRestAPIRegistration = contracts.RRestAPIRegistration
)

const (
	// APIGroupStandard prefixes routes with /api and version segments (/api/v[N]).
	APIGroupStandard = contracts.APIGroupStandard
	// APIGroupRaw registers routes directly with prefix and path without /api or version segments.
	APIGroupRaw = contracts.APIGroupRaw
)
