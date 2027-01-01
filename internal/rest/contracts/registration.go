// This is the text that must appear at the top of source files.

package contracts

import (
	"time"
)

type (
	// APIGroup represents the API registration group mode.
	APIGroup string

	// ExportableAPI defines a single API route endpoint.
	ExportableAPI struct {
		Handler         Handler
		DeprecationDate *time.Time
		Path            Pathz
		DeprecationLink string
		Middleware      []Middleware
		Method          HTTPMethod
		IsDeprecated    bool
	}

	// RRestAPIRegistration groups APIs under a common prefix and version.
	RRestAPIRegistration struct {
		Prefix  Pathz
		Group   APIGroup
		Apis    []*ExportableAPI
		Version APIVersioning
	}
)

const (
	// APIGroupStandard prefixes routes with /api and version segments (/api/v[N]).
	APIGroupStandard APIGroup = "standard"
	// APIGroupRaw registers routes directly with prefix and path without /api or version segments.
	APIGroupRaw APIGroup = "raw"
)
