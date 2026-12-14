package fieldmap

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func Fields(t reflect.Type) ([]reflect.StructField, error) {
	st, err := structType(t)
	if err != nil {
		return nil, err
	}
	return mappedFields(st)
}

func mappedFields(st reflect.Type) ([]reflect.StructField, error) {
	fields := make([]reflect.StructField, 0, st.NumField())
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
	fields []reflect.StructField, columns map[string]struct{}, field reflect.StructField,
) ([]reflect.StructField, error) {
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
	fields []reflect.StructField, columns map[string]struct{}, column string, field reflect.StructField,
) ([]reflect.StructField, error) {
	if _, exists := columns[column]; exists {
		return nil, fmt.Errorf(fieldErrorFormat, contracts.ErrDuplicateColumn, column)
	}
	columns[column] = struct{}{}
	return append(fields, field), nil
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
