// This is the text that must appear at the top of source files.

package fieldmap

import (
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// Values returns the requested mapped field values in the supplied order.
func Values(instance any, fields []reflect.StructField) ([]any, error) {
	value, err := structValue(instance)
	if err != nil {
		return nil, err
	}

	mapping, err := MappingFor(value.Type())
	if err != nil {
		return nil, err
	}

	return mapping.valuesFor(value, fields)
}

// fieldValue follows a field index path, dereferencing pointers along the way.
func fieldValue(value reflect.Value, index []int) (reflect.Value, error) {
	current := value
	for _, position := range index {
		var err error

		current, err = dereferenceValue(current)
		if err != nil {
			return reflect.Value{}, err
		}

		current = current.Field(position)
	}

	return current, nil
}

// valueFor retrieves a mapped field as an interface when it is accessible.
func valueFor(value reflect.Value, field reflect.StructField) (any, error) {
	mapped, err := fieldValue(value, field.Index)
	if err != nil {
		return nil, err
	}

	if !mapped.CanInterface() {
		return nil, fmt.Errorf(fieldErrorFormat, contracts.ErrUnexportedField, field.Name)
	}

	return mapped.Interface(), nil
}
