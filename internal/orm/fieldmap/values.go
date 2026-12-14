package fieldmap

import (
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func Values(instance any, fields []reflect.StructField) ([]any, error) {
	value, err := structValue(instance)
	if err != nil {
		return nil, err
	}
	return valuesFor(value, fields)
}

func valuesFor(value reflect.Value, fields []reflect.StructField) ([]any, error) {
	values := make([]any, 0, len(fields))
	for _, field := range fields {
		mappedValue, err := valueFor(value, field)
		if err != nil {
			return nil, err
		}
		values = append(values, mappedValue)
	}
	return values, nil
}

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
