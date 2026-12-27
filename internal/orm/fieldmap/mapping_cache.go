package fieldmap

import (
	"reflect"
	"sync"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

var mappings sync.Map

type typeMapping struct {
	mapping *Mapping
	err     error
	once    sync.Once
}

func MappingFor(t reflect.Type) (*Mapping, error) {
	key := normalizedType(t)
	if result, ok := mappings.Load(key); ok {
		return loadMapping(result, key)
	}
	stored, _ := mappings.LoadOrStore(key, &typeMapping{})
	return loadMapping(stored, key)
}

func normalizedType(t reflect.Type) reflect.Type {
	if t == nil {
		return nil
	}
	return normalizedPointerType(t)
}

func normalizedPointerType(t reflect.Type) reflect.Type {
	if t.Kind() != reflect.Pointer {
		return t
	}
	if t.Elem().Kind() == reflect.Struct {
		return t.Elem()
	}
	return t
}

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

func newMapping(t reflect.Type, fields []mappedField) *Mapping {
	mapping := &Mapping{
		typ: t, fields: fields, byColumn: make(map[string]int, len(fields)),
		byName: make(map[string][]int, len(fields)),
	}
	for index, field := range fields {
		mapping.byColumn[field.column] = index
		mapping.byName[field.field.Name] = append(mapping.byName[field.field.Name], index)
	}
	return mapping
}

func loadMapping(value any, t reflect.Type) (*Mapping, error) {
	result, ok := value.(*typeMapping)
	if !ok {
		return nil, contracts.ErrInvalidStructType
	}
	result.once.Do(func() { result.mapping, result.err = buildMapping(t) })
	return result.mapping, result.err
}
