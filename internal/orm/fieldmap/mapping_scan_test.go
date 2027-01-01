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

// TestMappingScanTargetsReorderedColumns checks that targets follow the requested column order.
func TestMappingScanTargetsReorderedColumns(t *testing.T) {
	mapping, err := MappingFor(reflect.TypeFor[sample]())
	require.NoError(t, err)

	instance := &sample{ID: initialID, Name: "Ada", Age: testAge}
	targets, err := mapping.ScanTargets(reflect.ValueOf(instance), []string{"age", "name"})
	require.NoError(t, err)
	setTarget(t, targets, 0, scanAge)
	setTarget(t, targets, 1, scannedName)
	require.Equal(t, &sample{ID: initialID, Name: scannedName, Age: scanAge}, instance)
}

// TestMappingScanTargetsPartialColumns checks that scanning a subset leaves other fields unchanged.
func TestMappingScanTargetsPartialColumns(t *testing.T) {
	mapping, err := MappingFor(reflect.TypeFor[sample]())
	require.NoError(t, err)

	instance := &sample{ID: initialID, Name: "Ada", Age: testAge}
	targets, err := mapping.ScanTargets(reflect.ValueOf(instance), []string{"name", "id"})
	require.NoError(t, err)
	setTarget(t, targets, 0, scannedName)
	setTarget(t, targets, 1, updatedID)
	require.Equal(t, &sample{ID: updatedID, Name: scannedName, Age: testAge}, instance)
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
