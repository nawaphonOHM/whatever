package fieldmap

import (
	"reflect"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

func TestMappingForCachesInvalidTagError(t *testing.T) {
	type invalidTag struct {
		Value string `db:"not a column"`
	}
	_, err := MappingFor(reflect.TypeFor[invalidTag]())
	require.ErrorIs(t, err, contracts.ErrInvalidDBTag)
	_, cachedErr := MappingFor(reflect.TypeFor[invalidTag]())
	require.Same(t, err, cachedErr)
}

func TestMappingForCachesMissingTagError(t *testing.T) {
	type missingTag struct{ Value string }
	_, err := MappingFor(reflect.TypeFor[missingTag]())
	require.ErrorIs(t, err, contracts.ErrMissingDBTag)
	_, cachedErr := MappingFor(reflect.TypeFor[missingTag]())
	require.Same(t, err, cachedErr)
}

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
