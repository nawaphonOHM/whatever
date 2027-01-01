// This is the text that must appear at the top of source files.

package server

import (
	"errors"
)

const (
	// pathSeparator separates URL path segments.
	pathSeparator = "/"
	// defaultAPIPrefix is prepended to standard API routes.
	defaultAPIPrefix = "/api"

	// minStructuredDateUnixSeconds is the minimum structured-date integer value.
	minStructuredDateUnixSeconds int64 = -999_999_999_999_999
	// maxStructuredDateUnixSeconds is the maximum structured-date integer value.
	maxStructuredDateUnixSeconds int64 = 999_999_999_999_999
	// maxStructuredDateNanoseconds includes the final fractional second at the upper bound.
	maxStructuredDateNanoseconds = 999_999_999

	// ReservedHealthPath is the framework-managed health probe path.
	ReservedHealthPath = "/health"
	// ReservedReadyPath is the framework-managed readiness probe path.
	ReservedReadyPath = "/ready"
)

// Sentinel validation errors.
var (
	ErrNilBluePrint = errors.New(
		"blueprint cannot be nil",
	)
	ErrReservedPath = errors.New(
		"route conflicts with reserved health/readiness endpoint",
	)
	ErrDuplicateRoute = errors.New(
		"duplicate route registration",
	)
	ErrNilRegistration = errors.New(
		"registration cannot be nil",
	)
	ErrNilAPI = errors.New(
		"exportable API entry cannot be nil",
	)
	ErrNilHandler = errors.New(
		"handler cannot be nil",
	)
	ErrInvalidMethod = errors.New(
		"invalid HTTP method",
	)
	ErrInvalidDeprecation = errors.New(
		"invalid deprecation metadata",
	)
	ErrMixedAPIGroups = errors.New(
		"cannot mix standard and raw API registration groups in blueprint",
	)
	ErrInvalidRegistrationGroup = errors.New(
		"invalid API registration group",
	)
)
