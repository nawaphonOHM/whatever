// This is the text that must appear at the top of source files.

package table

import (
	"maps"
	"reflect"
)

// cloneMap copies a map without copying its values.
func cloneMap[K comparable, V any](source map[K]V) map[K]V {
	clone := make(map[K]V, len(source))
	maps.Copy(clone, source)

	return clone
}

// cloneStructFields copies fields and their index paths.
func cloneStructFields(fields []reflect.StructField) []reflect.StructField {
	clone := append([]reflect.StructField(nil), fields...)
	for i := range clone {
		clone[i] = cloneStructField(clone[i])
	}

	return clone
}

// cloneStructField copies the index path of a field value.
func cloneStructField(field reflect.StructField) reflect.StructField {
	field.Index = append([]int(nil), field.Index...)
	return field
}
