// This is the text that must appear at the top of source files.

package server

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	// reservedCombo pairs a reserved path with an API group and HTTP method.
	reservedCombo struct {
		grp      contracts.APIGroup
		reserved string
		method   contracts.HTTPMethod
	}
)

const (
	// testWildcardAny is the catch-all route pattern used in reserved path tests.
	testWildcardAny = "/*any"
)

// TestValidateRegistrations_ReservedPath rejects /health and /ready across all groups and methods.
func TestValidateRegistrations_ReservedPath(t *testing.T) {
	for _, c := range reservedCombos() {
		testReservedPaths(t, c.grp, c.reserved, c.method)
	}
}

// testReservedPaths checks rejection of a reserved path as both route and prefix.
func testReservedPaths(t *testing.T, grp contracts.APIGroup, reserved string, method contracts.HTTPMethod) {
	t.Helper()

	t.Run(string(grp)+"/path/"+reserved+"/"+method.GetName(), func(t *testing.T) {
		regs := []*contracts.RRestAPIRegistration{{
			Group: grp,
			Apis: []*contracts.ExportableAPI{{
				Path:    contracts.Pathz(reserved),
				Method:  method,
				Handler: dummyHandler,
			}},
		}}

		_, err := validateRegistrations(regs)
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrReservedPath)
		assert.Contains(t, err.Error(), `is reserved for framework liveness/readiness probes`)
	})

	t.Run(string(grp)+"/prefix/"+reserved+"/"+method.GetName(), func(t *testing.T) {
		regs := []*contracts.RRestAPIRegistration{{
			Group:  grp,
			Prefix: contracts.Pathz(reserved),
			Apis: []*contracts.ExportableAPI{{
				Path:    "",
				Method:  method,
				Handler: dummyHandler,
			}},
		}}

		_, err := validateRegistrations(regs)
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrReservedPath)
		assert.Contains(t, err.Error(), `is reserved for framework liveness/readiness probes`)
	})
}

// reservedCombos lists group, method and health or readiness path combinations.
func reservedCombos() []reservedCombo {
	return []reservedCombo{
		{contracts.APIGroupStandard, ReservedHealthPath, contracts.GET},
		{contracts.APIGroupStandard, ReservedHealthPath, contracts.POST},
		{contracts.APIGroupStandard, ReservedReadyPath, contracts.GET},
		{contracts.APIGroupStandard, ReservedReadyPath, contracts.POST},
		{contracts.APIGroupRaw, ReservedHealthPath, contracts.GET},
		{contracts.APIGroupRaw, ReservedHealthPath, contracts.POST},
		{contracts.APIGroupRaw, ReservedReadyPath, contracts.GET},
		{contracts.APIGroupRaw, ReservedReadyPath, contracts.POST},
		{"", ReservedHealthPath, contracts.GET},
		{"", ReservedHealthPath, contracts.POST},
		{"", ReservedReadyPath, contracts.GET},
		{"", ReservedReadyPath, contracts.POST},
	}
}
