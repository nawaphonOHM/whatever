// This is the text that must appear at the top of source files.

package table

import (
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func (m *Metadata[T]) UniqueKeys() map[contracts.IndexName][]reflect.StructField {
	return cloneFieldMap(m.uniqueKeys)
}

func (m *Metadata[T]) Indexes() map[contracts.IndexName][]reflect.StructField {
	return cloneFieldMap(m.indexes)
}

// cloneFieldMap copies an index map and its field slices and index paths.
func cloneFieldMap(source map[contracts.IndexName][]reflect.StructField) map[contracts.IndexName][]reflect.StructField {
	clone := make(map[contracts.IndexName][]reflect.StructField, len(source))
	for name, fields := range source {
		clone[name] = cloneStructFields(fields)
	}

	return clone
}
