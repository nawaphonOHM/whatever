// This is the text that must appear at the top of source files.

package fieldmap

import (
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// ScanTargets returns addresses for columns in the requested order.
func (mapping *Mapping) ScanTargets(destination reflect.Value, columns []string) ([]any, error) {
	if mapping == nil {
		return nil, contracts.ErrInvalidStructType
	}

	return scanMappingTargets(mapping, destination, columns)
}

// scanMappingTargets validates the destination and applies the cached scan plan.
func scanMappingTargets(mapping *Mapping, destination reflect.Value, columns []string) ([]any, error) {
	value, err := mappingDestination(mapping, destination)
	if err != nil {
		return nil, err
	}

	plan := mapping.scanPlanFor(columns)
	if plan.err != nil {
		return nil, plan.err
	}

	return scanTargetsFor(value, mapping.fields, plan.fieldIndexes)
}

// mappingDestination checks that the destination matches the mapping's type.
func mappingDestination(m *Mapping, value reflect.Value) (reflect.Value, error) {
	structValue, err := dereferenceValue(value)
	if err != nil {
		return reflect.Value{}, err
	}

	if !isMappingType(structValue, m.typ) {
		return reflect.Value{}, fmt.Errorf(fieldErrorFormat, contracts.ErrInvalidStructType, structValue.Type())
	}

	return structValue, nil
}

// isMappingType checks for a valid struct value of the exact mapped type.
func isMappingType(value reflect.Value, typeOf reflect.Type) bool {
	return value.IsValid() && value.Kind() == reflect.Struct && value.Type() == typeOf
}

// scanTargetsFor resolves addresses in scan-plan order.
func scanTargetsFor(value reflect.Value, fields []mappedField, indexes []int) ([]any, error) {
	targets := make([]any, 0, len(indexes))
	for _, index := range indexes {
		address, err := scanTargetFor(value, fields[index].field)
		if err != nil {
			return nil, err
		}

		targets = append(targets, address)
	}

	return targets, nil
}

// scanTargetFor resolves the address of one mapped field.
func scanTargetFor(value reflect.Value, field reflect.StructField) (any, error) {
	target, err := fieldValue(value, field.Index)
	if err != nil {
		return nil, err
	}

	return addressableTarget(target, field.Name)
}
