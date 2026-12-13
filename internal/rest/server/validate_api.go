package server

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
)

// routeKey builds a unique method+path registration key.
func routeKey(method, path string) string {
	return method + " " + path
}

// errNilAPIAt formats a nil API validation error.
func errNilAPIAt(apiIdx int, prefix contracts.Pathz) error {
	return fmt.Errorf("%w: API at index %d in prefix %q is nil", ErrNilAPI, apiIdx, prefix)
}

// errNilHandlerAt formats a nil handler validation error.
func errNilHandlerAt(apiIdx int, prefix contracts.Pathz) error {
	return fmt.Errorf("%w: API at index %d in prefix %q has nil handler", ErrNilHandler, apiIdx, prefix)
}

// errInvalidMethodAt formats an invalid method validation error.
func errInvalidMethodAt(apiIdx int, method contracts.HTTPMethod) error {
	return fmt.Errorf("%w: API at index %d has invalid method code %d", ErrInvalidMethod, apiIdx, method)
}

// errInvalidDeprecationAt formats an invalid deprecation metadata error.
func errInvalidDeprecationAt(apiIdx int, prefix contracts.Pathz, reason string) error {
	return fmt.Errorf(
		"%w: API at index %d in prefix %q: %s",
		ErrInvalidDeprecation,
		apiIdx,
		prefix,
		reason,
	)
}

// isSafeDeprecationLink accepts URI-reference characters that are safe inside a Link target.
func isSafeDeprecationLink(link string) bool {
	for i := 0; i < len(link); i++ {
		c := link[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case strings.ContainsRune("-._~!$&'()*+,;=:@/?#%[]", rune(c)):
		default:
			return false
		}
	}
	_, err := url.Parse(link)
	return err == nil
}

// isStructuredDateInRange reports whether a date fits RFC 9651's integer range.
func isStructuredDateInRange(date time.Time) bool {
	minimum := time.Unix(minStructuredDateUnixSeconds, 0)
	maximum := time.Unix(maxStructuredDateUnixSeconds, 999_999_999)
	return !date.Before(minimum) && !date.After(maximum)
}

// validateDeprecationMetadata checks the configured date and optional documentation link.
func validateDeprecationMetadata(
	api *contracts.ExportableAPI,
	apiIdx int,
	prefix contracts.Pathz,
) error {
	if api.IsDeprecated && api.DeprecationDate == nil {
		return errInvalidDeprecationAt(apiIdx, prefix, "IsDeprecated requires DeprecationDate")
	}
	if !api.IsDeprecated && api.DeprecationDate != nil {
		return errInvalidDeprecationAt(apiIdx, prefix, "DeprecationDate requires IsDeprecated")
	}
	if api.DeprecationDate != nil && !isStructuredDateInRange(*api.DeprecationDate) {
		return errInvalidDeprecationAt(apiIdx, prefix, "DeprecationDate is outside the structured date integer range")
	}
	if api.DeprecationLink != "" && !isSafeDeprecationLink(api.DeprecationLink) {
		return errInvalidDeprecationAt(apiIdx, prefix, "DeprecationLink must be a safe URI reference")
	}
	return nil
}

// checkAPINonNil ensures API and handler pointers exist.
func checkAPINonNil(api *contracts.ExportableAPI, apiIdx int, prefix contracts.Pathz) error {
	if api == nil {
		return errNilAPIAt(apiIdx, prefix)
	}
	if api.Handler == nil {
		return errNilHandlerAt(apiIdx, prefix)
	}
	return nil
}

// validateAPIEntry checks a single exportable API entry.
func validateAPIEntry(api *contracts.ExportableAPI, apiIdx int, prefix contracts.Pathz) error {
	if err := checkAPINonNil(api, apiIdx, prefix); err != nil {
		return err
	}
	if !api.Method.IsValid() {
		return errInvalidMethodAt(apiIdx, api.Method)
	}
	return validateDeprecationMetadata(api, apiIdx, prefix)
}

// checkDuplicate marks a route key or reports collision.
func checkDuplicate(seen map[string]bool, key string) error {
	if !seen[key] {
		seen[key] = true
		return nil
	}
	return fmt.Errorf("%w: %s is registered more than once", ErrDuplicateRoute, key)
}

// buildValidatedRoute creates a route and checks collisions.
func buildValidatedRoute(
	reg *contracts.RRestAPIRegistration,
	api *contracts.ExportableAPI,
	seen map[string]bool,
) (*validatedRoute, error) {
	fullPath := CalculateFullPath(reg.Group, reg.Version, reg.Prefix, api.Path)
	methodStr := api.Method.GetName()
	if err := checkReservedPath(methodStr, fullPath); err != nil {
		return nil, err
	}
	key := routeKey(methodStr, fullPath)
	if err := checkDuplicate(seen, key); err != nil {
		return nil, err
	}
	var deprecationDate *time.Time
	if api.DeprecationDate != nil {
		date := *api.DeprecationDate
		deprecationDate = &date
	}
	return &validatedRoute{
		Method:          methodStr,
		Path:            fullPath,
		Handler:         api.Handler,
		Middlewares:     api.Middleware,
		DeprecationDate: deprecationDate,
		DeprecationLink: api.DeprecationLink,
	}, nil
}
