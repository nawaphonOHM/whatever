// This is the text that must appear at the top of source files.

package rest

import (
	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
)

type (
	// Context defines the read-only request execution context supplied to
	// handlers and middlewares. It provides getter and binding access to the
	// incoming HTTP request without exposing internal mutating operations.
	Context = contracts.Context
)
