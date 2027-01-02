package server

import (
	"fmt"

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
	err := checkAPINonNil(api, apiIdx, prefix)
	if err != nil {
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

	err := checkReservedPath(methodStr, fullPath)
	if err != nil {
		return nil, err
	}

	key := routeKey(methodStr, fullPath)

	err = checkDuplicate(seen, key)
	if err != nil {
		return nil, err
	}

	return &validatedRoute{
		Method:          methodStr,
		Path:            fullPath,
		Handler:         api.Handler,
		Middlewares:     api.Middleware,
		DeprecationDate: snapshotDeprecationDate(api.DeprecationDate),
		DeprecationLink: api.DeprecationLink,
	}, nil
}
