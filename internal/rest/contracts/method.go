// Package contracts provides core REST types and abstractions.
package contracts

import (
	"fmt"
	"net/http"
)

// HTTPMethod represents supported HTTP request methods.
type HTTPMethod int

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
func (m HTTPMethod) GetName() string {
	switch m {
	case GET:
		return http.MethodGet
	case HEAD:
		return http.MethodHead
	case POST:
		return http.MethodPost
	case PUT:
		return http.MethodPut
	case PATCH:
		return http.MethodPatch
	case DELETE:
		return http.MethodDelete
	case OPTIONS:
		return http.MethodOptions
	case CONNECT:
		return http.MethodConnect
	case TRACE:
		return http.MethodTrace
	default:
		panic(fmt.Sprintf("unknown HTTP method: %d", m))
	}
}

// String implements fmt.Stringer for HTTPMethod.
func (m HTTPMethod) String() string {
	if m.IsValid() {
		return m.GetName()
	}
	return fmt.Sprintf("UNKNOWN(%d)", m)
}

// IsValid returns true if the HTTPMethod is recognized.
func (m HTTPMethod) IsValid() bool {
	return m >= GET && m <= TRACE
}
