// This is the text that must appear at the top of source files.

// Package contracts provides core REST types and abstractions.
package contracts

import (
	"fmt"
	"net/http"
)

type (
	// HTTPMethod represents supported HTTP request methods.
	HTTPMethod int
)

// Supported HTTP method constants.
const (
	GET HTTPMethod = iota
	HEAD
	POST
	PUT
	PATCH
	DELETE
	OPTIONS
	CONNECT
	TRACE
)

// GetName returns the standard uppercase HTTP method string.
// Panics if the method is unrecognized.
func (hm HTTPMethod) GetName() string {
	if !hm.IsValid() {
		panic(fmt.Sprintf("unknown HTTP method: %d", hm))
	}

	names := [...]string{
		GET:     http.MethodGet,
		HEAD:    http.MethodHead,
		POST:    http.MethodPost,
		PUT:     http.MethodPut,
		PATCH:   http.MethodPatch,
		DELETE:  http.MethodDelete,
		OPTIONS: http.MethodOptions,
		CONNECT: http.MethodConnect,
		TRACE:   http.MethodTrace,
	}

	return names[hm]
}

// String implements [fmt.Stringer] for HTTPMethod.
func (hm HTTPMethod) String() string {
	if hm.IsValid() {
		return hm.GetName()
	}

	return fmt.Sprintf("UNKNOWN(%d)", hm)
}

// IsValid returns true if the HTTPMethod is recognized.
func (hm HTTPMethod) IsValid() bool {
	return hm >= GET && hm <= TRACE
}
