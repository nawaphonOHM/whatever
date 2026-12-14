package table

import (
	"maps"
	"reflect"
)

func cloneMap[K comparable, V any](source map[K]V) map[K]V {
	clone := make(map[K]V, len(source))
	maps.Copy(clone, source)
	return clone
}

func cloneStructFields(fields []reflect.StructField) []reflect.StructField {
	clone := append([]reflect.StructField(nil), fields...)
	for i := range clone {
		clone[i] = cloneStructField(clone[i])
	}
	return clone
}

func cloneStructField(field reflect.StructField) reflect.StructField {
	field.Index = append([]int(nil), field.Index...)
	return field
}
