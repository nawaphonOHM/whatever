// This is the text that must appear at the top of source files.

package fieldmap

import (
	"reflect"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

// TestMappingForCachesInvalidTagError checks that invalid-tag errors are cached.
func TestMappingForCachesInvalidTagError(t *testing.T) {
	type invalidTag struct {
		Value string `db:"not a column"`
	}

	_, err := MappingFor(reflect.TypeFor[invalidTag]())
	require.ErrorIs(t, err, contracts.ErrInvalidDBTag)

	_, cachedErr := MappingFor(reflect.TypeFor[invalidTag]())
	require.Same(t, err, cachedErr)
}

// TestMappingForCachesMissingTagError checks that missing-tag errors are cached.
func TestMappingForCachesMissingTagError(t *testing.T) {
	type missingTag struct{ Value string }

	_, err := MappingFor(reflect.TypeFor[missingTag]())
	require.ErrorIs(t, err, contracts.ErrMissingDBTag)

	_, cachedErr := MappingFor(reflect.TypeFor[missingTag]())
	require.Same(t, err, cachedErr)
}

// TestMappingForCachesDuplicateColumnError checks that duplicate-column errors are cached.
func TestMappingForCachesDuplicateColumnError(t *testing.T) {
	type duplicateColumns struct {
		First  string `db:"same"`
		Second string `db:"same"`
	}

	_, err := MappingFor(reflect.TypeFor[duplicateColumns]())
	require.ErrorIs(t, err, contracts.ErrDuplicateColumn)

	_, cachedErr := MappingFor(reflect.TypeFor[duplicateColumns]())
	require.Same(t, err, cachedErr)
}
