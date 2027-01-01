// This is the text that must appear at the top of source files.

package fieldmap

import (
	"reflect"
	"sync"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// typeMapping caches either the mapping or the error for one normalized type.
	typeMapping struct {
		mapping *Mapping
		err     error
		once    sync.Once
	}
)

var (
	// mappings stores lazily initialized mappings keyed by normalized type.
	mappings sync.Map
)

// MappingFor returns the cached mapping for a struct or pointer-to-struct type.
func MappingFor(t reflect.Type) (*Mapping, error) {
	key := normalizedType(t)
	if result, ok := mappings.Load(key); ok {
		return loadMapping(result, key)
	}

	stored, _ := mappings.LoadOrStore(key, &typeMapping{})

	return loadMapping(stored, key)
}

// normalizedType leaves nil intact and normalizes pointers to structs.
func normalizedType(t reflect.Type) reflect.Type {
	if t == nil {
		return nil
	}

	return normalizedPointerType(t)
}

// normalizedPointerType shares the cache key for a struct and its pointer.
func normalizedPointerType(typeOf reflect.Type) reflect.Type {
	if typeOf.Kind() != reflect.Pointer {
		return typeOf
	}

	if typeOf.Elem().Kind() == reflect.Struct {
		return typeOf.Elem()
	}

	return typeOf
}

// buildMapping validates the type and collects its mapped fields.
func buildMapping(t reflect.Type) (*Mapping, error) {
	typeOf, err := structType(t)
	if err != nil {
		return nil, err
	}

	fields, err := mappedFields(typeOf)
	if err != nil {
		return nil, err
	}

	return newMapping(typeOf, fields), nil
}

// newMapping builds column and field-name indexes over the collected fields.
func newMapping(t reflect.Type, fields []mappedField) *Mapping {
	mapping := &Mapping{
		typ: t, fields: fields, byColumn: make(map[string]int, len(fields)),
		byName: make(map[string][]int, len(fields)),
	}
	for index := range fields {
		field := &fields[index]
		mapping.byColumn[field.column] = index
		mapping.byName[field.field.Name] = append(mapping.byName[field.field.Name], index)
	}

	return mapping
}

// loadMapping initializes a cached entry at most once, including failures.
func loadMapping(value any, t reflect.Type) (*Mapping, error) {
	result, ok := value.(*typeMapping)
	if !ok {
		return nil, contracts.ErrInvalidStructType
	}

	result.once.Do(func() { result.mapping, result.err = buildMapping(t) })

	return result.mapping, result.err
}
