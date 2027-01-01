// This is the text that must appear at the top of source files.

package server

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
	"github.com/stretchr/testify/assert"
)

type (
	// pathCase is one CalculateFullPath table row.
	pathCase struct {
		name     string
		prefix   contracts.Pathz
		path     contracts.Pathz
		expected string
		group    contracts.APIGroup
		version  contracts.APIVersioning
	}
)

const (
	// testAPIItemsList is a normalized standard-group items path.
	testAPIItemsList = "/api/items/list"
	// testAPIV1Users is a normalized versioned users path.
	testAPIV1Users = "/api/v1/users"
	// testListPath is the list endpoint path fixture.
	testListPath = "/list"
	// testItemsPrefix is the items route prefix fixture.
	testItemsPrefix = "/items"
	// testAPIPrefix is the standard API prefix fixture.
	testAPIPrefix = "/api"
	// testRootPath is the root path fixture.
	testRootPath = "/"
)

// TestCalculateFullPath covers path normalization cases.
func TestCalculateFullPath(t *testing.T) {
	for _, tt := range pathCases() {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateFullPath(tt.group, tt.version, tt.prefix, tt.path)
			assert.Equal(t, tt.expected, got)
		})
	}
}

// pathCases returns CalculateFullPath coverage rows.
func pathCases() []*pathCase {
	cases := standardPathCases()
	return append(cases, rawPathCases()...)
}
