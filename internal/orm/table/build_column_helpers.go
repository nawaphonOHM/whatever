package table

import (
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func applyColumnComments(specs []contracts.ColumnSpec, fields columnFields, comments map[string]string) error {
	for name, comment := range comments {
		index, err := optionFieldIndex(fields, name)
		if err != nil {
			return err
		}
		specs[index].Comment = comment
	}
	return nil
}

func optionFieldIndex(fields columnFields, name string) (int, error) {
	field, err := resolveField(name, fields.fields)
	if err != nil {
		return 0, err
	}
	return fields.mapping.FieldIndex(field)
}

func resolveFields(names []string, fields []reflect.StructField) ([]reflect.StructField, error) {
	resolved := make([]reflect.StructField, 0, len(names))
	for _, name := range names {
		field, err := resolveField(name, fields)
		if err != nil {
			return nil, err
		}
		resolved = append(resolved, field)
	}
	return resolved, nil
}
