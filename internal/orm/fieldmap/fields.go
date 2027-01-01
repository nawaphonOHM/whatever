// This is the text that must appear at the top of source files.

package fieldmap

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// Fields returns defensive copies of the mapped fields for a struct type.
func Fields(t reflect.Type) ([]reflect.StructField, error) {
	mapping, err := MappingFor(t)
	if err != nil {
		return nil, err
	}

	return mapping.fieldsCopy(), nil
}

// mappedFields collects eligible fields in struct order and rejects duplicates.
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

// appendField adds an eligible field after validating its column tag.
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

// appendUniqueField rejects duplicate columns and copies the field index.
func appendUniqueField(
	fields []mappedField, columns map[string]struct{}, column string, field reflect.StructField,
) ([]mappedField, error) {

	if _, exists := columns[column]; exists {
		return nil, fmt.Errorf(fieldErrorFormat, contracts.ErrDuplicateColumn, column)
	}

	columns[column] = struct{}{}

	return append(fields, mappedField{field: cloneField(field), column: column}), nil
}

// mappedColumn skips unexported and explicitly ignored fields.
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
