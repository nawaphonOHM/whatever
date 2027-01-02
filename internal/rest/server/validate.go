package server

import (
	"fmt"
	"time"

	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
)

type (
	// validatedRoute is a fully resolved route ready for engine mount.
	validatedRoute struct {
		Handler         contracts.Handler
		DeprecationDate *time.Time
		Path            string
		Method          string
		DeprecationLink string
		Middlewares     []contracts.Middleware
	}

	// registrationScan holds mutable validation state.
	registrationScan struct {
		firstGroup contracts.APIGroup
		seen       map[string]bool
		out        []*validatedRoute
		firstIdx   int
		hasGroup   bool
	}

	// validationResult encapsulates validated routes and resolved API group.
	validationResult struct {
		group  contracts.APIGroup
		routes []*validatedRoute
	}
)

// appendRoute validates one API and appends it when valid.
func (s *registrationScan) appendRoute(
	reg *contracts.RRestAPIRegistration,
	api *contracts.ExportableAPI,
	apiIdx int,
) error {
	err := validateAPIEntry(api, apiIdx, reg.Prefix)
	if err != nil {
		return err
	}

	route, err := buildValidatedRoute(reg, api, s.seen)
	if err != nil {
		return err
	}

	s.out = append(s.out, route)

	return nil
}

// requireRegistration rejects a nil registration group.
func requireRegistration(
	reg *contracts.RRestAPIRegistration,
	regIdx int,
) error {
	if reg != nil {
		return nil
	}

	return fmt.Errorf(
		"%w: registration at index %d is nil",
		ErrNilRegistration,
		regIdx,
	)
}

// scanAPIs validates every API entry in a registration group.
func (s *registrationScan) scanAPIs(reg *contracts.RRestAPIRegistration) error {
	for apiIdx, api := range reg.Apis {
		err := s.appendRoute(reg, api, apiIdx)
		if err != nil {
			return err
		}
	}

	return nil
}

// scanRegistration validates one registration group.
func (s *registrationScan) scanRegistration(
	reg *contracts.RRestAPIRegistration,
	regIdx int,
) error {
	err := requireRegistration(reg, regIdx)
	if err != nil {
		return err
	}

	err = s.checkAPIGroup(reg, regIdx)
	if err != nil {
		return err
	}

	return s.scanAPIs(reg)
}

// validateRegistrationsWithResult validates registrations and returns routes and resolved group.
func validateRegistrationsWithResult(
	registrations []*contracts.RRestAPIRegistration,
) (*validationResult, error) {
	scan := &registrationScan{
		seen: make(map[string]bool),
		out:  make([]*validatedRoute, 0),
	}
	for regIdx, reg := range registrations {
		err := scan.scanRegistration(reg, regIdx)
		if err != nil {
			return nil, err
		}
	}

	return &validationResult{
		routes: scan.out,
		group:  scan.effectiveGroup(),
	}, nil
}

// validateRegistrations validates registrations and returns routes.
func validateRegistrations(
	registrations []*contracts.RRestAPIRegistration,
) ([]*validatedRoute, error) {
	res, err := validateRegistrationsWithResult(registrations)
	if err != nil {
		return nil, err
	}

	return res.routes, nil
}
