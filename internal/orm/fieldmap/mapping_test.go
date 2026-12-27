package fieldmap

import (
	"reflect"
	"sync"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

const (
	mappingCallers    = 24
	scanAge           = 37
	invalidFieldIndex = 100
)

func TestMappingForCachesPointer(t *testing.T) {
	mapping, err := MappingFor(reflect.TypeFor[sample]())
	require.NoError(t, err)
	pointerMapping, err := MappingFor(reflect.TypeFor[*sample]())
	require.NoError(t, err)
	require.Same(t, mapping, pointerMapping)
	require.Equal(t, reflect.TypeFor[sample](), mapping.Type())
	require.Equal(t, "name", mapping.ColumnAt(0))
	require.True(t, mapping.HasColumn("age"))
}

func TestMappingReturnsDefensiveFields(t *testing.T) {
	mapping, err := MappingFor(reflect.TypeFor[sample]())
	require.NoError(t, err)
	field := mapping.FieldAt(0)
	field.Index[0] = invalidFieldIndex
	require.Equal(t, "name", mapping.ColumnAt(0))
	fields, err := Fields(reflect.TypeFor[sample]())
	require.NoError(t, err)
	fields[0].Index[0] = invalidFieldIndex
	require.Equal(t, 0, mapping.FieldAt(0).Index[0])
}

func TestMappingColumnOfUsesFieldNameAndIndex(t *testing.T) {
	mapping, err := MappingFor(reflect.TypeFor[sample]())
	require.NoError(t, err)
	field, ok := reflect.TypeFor[sample]().FieldByName("Name")
	require.True(t, ok)
	column, err := mapping.ColumnOf(field)
	require.NoError(t, err)
	require.Equal(t, "name", column)
	field.Name = "Other"
	_, err = mapping.ColumnOf(field)
	require.ErrorIs(t, err, contracts.ErrUnknownField)
}

func TestMappingForIsConcurrent(t *testing.T) {
	t.Parallel()
	results := concurrentLookups(reflect.TypeFor[*concurrentSample]())
	require.Len(t, results, mappingCallers)
	for _, result := range results {
		require.NoError(t, result.err)
		require.Same(t, results[0].mapping, result.mapping)
	}
}

type concurrentSample struct {
	Name string `db:"name"`
}

type mappingLookup struct {
	mapping *Mapping
	err     error
}

func concurrentLookups(t reflect.Type) []mappingLookup {
	results := make(chan mappingLookup, mappingCallers)
	var wait sync.WaitGroup
	for range mappingCallers {
		wait.Go(func() {
			mapping, err := MappingFor(t)
			results <- mappingLookup{mapping: mapping, err: err}
		})
	}
	wait.Wait()
	close(results)
	lookups := make([]mappingLookup, 0, mappingCallers)
	for result := range results {
		lookups = append(lookups, result)
	}
	return lookups
}
