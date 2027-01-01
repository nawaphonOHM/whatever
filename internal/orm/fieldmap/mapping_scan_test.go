// This is the text that must appear at the top of source files.

package fieldmap

import (
	"reflect"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

const (
	// scannedName is the name written through a scan target.
	scannedName = "Grace"
)

// TestMappingScanTargets checks requested column ordering and preservation of omitted fields.
func TestMappingScanTargets(t *testing.T) {
	tests := []struct {
		scanTargets func(*testing.T, []any)
		expected    *sample
		name        string
		reordered   bool
	}{
		{
			scanTargets: func(t *testing.T, targets []any) {
				t.Helper()

				setTarget(t, targets, 0, scanAge)
				setTarget(t, targets, 1, scannedName)
			},
			expected:  &sample{ID: initialID, Name: scannedName, Age: scanAge},
			name:      "reordered columns",
			reordered: true,
		},
		{
			scanTargets: func(t *testing.T, targets []any) {
				t.Helper()

				setTarget(t, targets, 0, scannedName)
				setTarget(t, targets, 1, updatedID)
			},
			expected: &sample{ID: updatedID, Name: scannedName, Age: testAge},
			name:     "partial columns",
		},
	}

	for index := range tests {
		test := &tests[index]
		t.Run(test.name, func(t *testing.T) {
			mapping, err := MappingFor(reflect.TypeFor[sample]())
			require.NoError(t, err)

			instance := &sample{ID: initialID, Name: "Ada", Age: testAge}
			columns := []string{"name", "id"}

			if test.reordered {
				columns = []string{"age", "name"}
			}

			targets, err := mapping.ScanTargets(reflect.ValueOf(instance), columns)
			require.NoError(t, err)
			test.scanTargets(t, targets)
			require.Equal(t, test.expected, instance)
		})
	}
}

// TestMappingScanTargetsCachesUnknownColumnError checks that an unknown-column error is cached.
func TestMappingScanTargetsCachesUnknownColumnError(t *testing.T) {
	mapping, err := MappingFor(reflect.TypeFor[sample]())
	require.NoError(t, err)

	columns := []string{"missing"}
	_, firstErr := mapping.ScanTargets(reflect.ValueOf(&sample{}), columns)
	_, cachedErr := mapping.ScanTargets(reflect.ValueOf(&sample{}), columns)

	require.ErrorIs(t, firstErr, contracts.ErrUnknownField)
	require.Same(t, firstErr, cachedErr)
}
