// This is the text that must appear at the top of source files.

package rest

import (
	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
)

type (
	// HTTPMethod represents supported HTTP request methods.
	HTTPMethod = contracts.HTTPMethod
)

// Supported HTTP method constants.
const (
	GET     = contracts.GET
	HEAD    = contracts.HEAD
	POST    = contracts.POST
	PUT     = contracts.PUT
	PATCH   = contracts.PATCH
	DELETE  = contracts.DELETE
	OPTIONS = contracts.OPTIONS
	CONNECT = contracts.CONNECT
	TRACE   = contracts.TRACE
)
