// This is the text that must appear at the top of source files.

package fieldmap

import (
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// Values returns mapped values in field order for a matching struct instance.
func (mapping *Mapping) Values(instance any) ([]any, error) {
	if mapping == nil {
		return nil, contracts.ErrInvalidStructType
	}

	value, err := structValue(instance)
	if err != nil {
		return nil, err
	}

	return mapping.valuesForMapping(value)
}

// valuesForMapping validates the value before reading all mapped fields.
func (mapping *Mapping) valuesForMapping(value reflect.Value) ([]any, error) {
	err := validateMappingValue(mapping, value)
	if err != nil {
		return nil, err
	}

	return valuesForMapped(value, mapping.fields)
}

// valuesFor reads the requested fields after checking they belong to the mapping.
func (mapping *Mapping) valuesFor(value reflect.Value, fields []reflect.StructField) ([]any, error) {
	err := validateMappingValue(mapping, value)
	if err != nil {
		return nil, err
	}

	mapped, err := fieldsForMapping(mapping, fields)
	if err != nil {
		return nil, err
	}

	return valuesForMapped(value, mapped)
}

// validateMappingValue requires the exact struct type described by the mapping.
func validateMappingValue(m *Mapping, value reflect.Value) error {
	if m == nil || value.Type() != m.typ {
		return fmt.Errorf(fieldErrorFormat, contracts.ErrInvalidStructType, value.Type())
	}

	return nil
}

// fieldsForMapping resolves requested fields while preserving their order.
func fieldsForMapping(mapping *Mapping, fields []reflect.StructField) ([]mappedField, error) {
	mapped := make([]mappedField, 0, len(fields))
	for fieldIndex := range fields {
		index, err := mappingFieldIndex(mapping, fields[fieldIndex])
		if err != nil {
			return nil, err
		}

		mapped = append(mapped, mapping.fields[index])
	}

	return mapped, nil
}

// mappingFieldIndex finds a requested field's index in the mapping.
func mappingFieldIndex(m *Mapping, field reflect.StructField) (int, error) {
	column, err := m.ColumnOf(field)
	if err != nil {
		return 0, err
	}

	return m.byColumn[column], nil
}

// valuesForMapped extracts the requested mapped field values in order.
func valuesForMapped(value reflect.Value, fields []mappedField) ([]any, error) {
	values := make([]any, 0, len(fields))
	for index := range fields {
		mappedValue, err := valueFor(value, fields[index].field)
		if err != nil {
			return nil, err
		}

		values = append(values, mappedValue)
	}

	return values, nil
}
