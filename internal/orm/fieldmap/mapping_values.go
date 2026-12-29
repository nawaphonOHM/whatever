package fieldmap

import (
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func (m *Mapping) Values(instance any) ([]any, error) {
	if m == nil {
		return nil, contracts.ErrInvalidStructType
	}
	value, err := structValue(instance)
	if err != nil {
		return nil, err
	}
	return m.valuesForMapping(value)
}

func (m *Mapping) valuesForMapping(value reflect.Value) ([]any, error) {
	if err := validateMappingValue(m, value); err != nil {
		return nil, err
	}
	return valuesForMapped(value, m.fields)
}

func (m *Mapping) valuesFor(value reflect.Value, fields []reflect.StructField) ([]any, error) {
	if err := validateMappingValue(m, value); err != nil {
		return nil, err
	}
	mapped, err := fieldsForMapping(m, fields)
	if err != nil {
		return nil, err
	}
	return valuesForMapped(value, mapped)
}

func validateMappingValue(m *Mapping, value reflect.Value) error {
	if m == nil || value.Type() != m.typ {
		return fmt.Errorf(fieldErrorFormat, contracts.ErrInvalidStructType, value.Type())
	}
	return nil
}

func fieldsForMapping(m *Mapping, fields []reflect.StructField) ([]mappedField, error) {
	mapped := make([]mappedField, 0, len(fields))
	for _, field := range fields {
		index, err := mappingFieldIndex(m, field)
		if err != nil {
			return nil, err
		}
		mapped = append(mapped, m.fields[index])
	}
	return mapped, nil
}

func mappingFieldIndex(m *Mapping, field reflect.StructField) (int, error) {
	column, err := m.ColumnOf(field)
	if err != nil {
		return 0, err
	}
	return m.byColumn[column], nil
}

func valuesForMapped(value reflect.Value, fields []mappedField) ([]any, error) {
	values := make([]any, 0, len(fields))
	for _, field := range fields {
		mappedValue, err := valueFor(value, field.field)
		if err != nil {
			return nil, err
		}
		values = append(values, mappedValue)
	}
	return values, nil
}
