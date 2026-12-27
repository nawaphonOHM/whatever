package fieldmap

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func Fields(t reflect.Type) ([]reflect.StructField, error) {
	mapping, err := MappingFor(t)
	if err != nil {
		return nil, err
	}
	return mapping.fieldsCopy(), nil
}

func mappedFields(st reflect.Type) ([]mappedField, error) {
	fields := make([]mappedField, 0, st.NumField())
	columns := make(map[string]struct{}, st.NumField())
	for field := range st.Fields() {
		mapped, err := appendField(fields, columns, field)
		if err != nil {
			return nil, err
		}
		fields = mapped
	}
	return fields, nil
}

func appendField(
	fields []mappedField, columns map[string]struct{}, field reflect.StructField,
) ([]mappedField, error) {
	column, include, err := mappedColumn(field)
	if err != nil {
		return fields, err
	}
	if !include {
		return fields, nil
	}
	return appendUniqueField(fields, columns, column, field)
}

func appendUniqueField(
	fields []mappedField, columns map[string]struct{}, column string, field reflect.StructField,
) ([]mappedField, error) {
	if _, exists := columns[column]; exists {
		return nil, fmt.Errorf(fieldErrorFormat, contracts.ErrDuplicateColumn, column)
	}
	columns[column] = struct{}{}
	return append(fields, mappedField{field: cloneField(field), column: column}), nil
}

func mappedColumn(field reflect.StructField) (string, bool, error) {
	if field.PkgPath != "" {
		return "", false, nil
	}
	column, err := Column(field)
	if errors.Is(err, contracts.ErrIgnoredField) {
		return "", false, nil
	}
	return column, err == nil, err
}
