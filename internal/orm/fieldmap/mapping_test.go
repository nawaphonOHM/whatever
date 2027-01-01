// This is the text that must appear at the top of source files.

package fieldmap

import (
	"reflect"
	"sync"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

type (
	// concurrentSample provides a separate mapping for concurrent cache lookups.
	concurrentSample struct {
		Name string `db:"name"`
	}

	// mappingLookup records the result of a concurrent mapping lookup.
	mappingLookup struct {
		mapping *Mapping
		err     error
	}
)

const (
	// mappingCallers is the number of simultaneous cache lookups.
	mappingCallers = 24
	// scanAge is the age written by scan-target tests.
	scanAge = 37
	// invalidFieldIndex is used to mutate returned field metadata.
	invalidFieldIndex = 100
)

// TestMappingForCachesPointer checks that pointer and value types share a mapping.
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

// TestMappingReturnsDefensiveFields checks that returned field indexes cannot mutate the mapping.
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

// TestMappingColumnOfUsesFieldNameAndIndex checks lookup and rejection of altered field metadata.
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

// TestMappingForIsConcurrent checks that concurrent lookups return the same cached mapping.
func TestMappingForIsConcurrent(t *testing.T) {
	t.Parallel()

	results := concurrentLookups(reflect.TypeFor[*concurrentSample]())
	require.Len(t, results, mappingCallers)

	for _, result := range results {
		require.NoError(t, result.err)
		require.Same(t, results[0].mapping, result.mapping)
	}
}

// concurrentLookups collects mapping results from concurrent callers for the given type.
func concurrentLookups(typeOf reflect.Type) []mappingLookup {
	results := make(chan mappingLookup, mappingCallers)

	var wait sync.WaitGroup

	for range mappingCallers {
		wait.Go(func() {
			mapping, err := MappingFor(typeOf)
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
