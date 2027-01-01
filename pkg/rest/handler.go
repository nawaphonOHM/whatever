// This is the text that must appear at the top of source files.

package rest

import (
	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
)

type (
	// Handler defines route handlers returning a standardized Response.
	Handler = contracts.Handler

	// Middleware defines the function signature for route middlewares.
	Middleware = contracts.Middleware
)
