package fieldmap

import (
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func ScanTargets(instance any, row contracts.Row) ([]any, error) {
	value, err := destinationValue(instance)
	if err != nil {
		return nil, err
	}
	fields, err := Fields(value.Type())
	if err != nil {
		return nil, err
	}
	return targetsFor(value, fields, row.Columns())
}

func targetsFor(value reflect.Value, fields []reflect.StructField, columns []string) ([]any, error) {
	byColumn, err := columnsByName(fields)
	if err != nil {
		return nil, err
	}
	return targetsForColumns(value, byColumn, columns)
}

func targetsForColumns(value reflect.Value, fields map[string]reflect.StructField, columns []string) ([]any, error) {
	targets := make([]any, 0, len(columns))
	for _, column := range columns {
		target, err := targetFor(value, fields, column)
		if err != nil {
			return nil, err
		}
		targets = append(targets, target)
	}
	return targets, nil
}

func targetFor(value reflect.Value, fields map[string]reflect.StructField, column string) (any, error) {
	field, ok := fields[column]
	if !ok {
		return nil, fmt.Errorf(fieldErrorFormat, contracts.ErrUnknownField, column)
	}
	target, err := fieldValue(value, field.Index)
	if err != nil {
		return nil, err
	}
	return addressableTarget(target, field.Name)
}

func addressableTarget(target reflect.Value, fieldName string) (any, error) {
	if !target.CanAddr() || !target.CanSet() {
		return nil, fmt.Errorf(fieldErrorFormat, contracts.ErrUnexportedField, fieldName)
	}
	return target.Addr().Interface(), nil
}

func columnsByName(fields []reflect.StructField) (map[string]reflect.StructField, error) {
	columns := make(map[string]reflect.StructField, len(fields))
	for _, field := range fields {
		column, err := Column(field)
		if err != nil {
			return nil, err
		}
		columns[column] = field
	}
	return columns, nil
}
