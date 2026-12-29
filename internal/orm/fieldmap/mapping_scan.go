package fieldmap

import (
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func (m *Mapping) ScanTargets(destination reflect.Value, columns []string) ([]any, error) {
	if m == nil {
		return nil, contracts.ErrInvalidStructType
	}
	return scanMappingTargets(m, destination, columns)
}

func scanMappingTargets(m *Mapping, destination reflect.Value, columns []string) ([]any, error) {
	value, err := mappingDestination(m, destination)
	if err != nil {
		return nil, err
	}
	plan := m.scanPlanFor(columns)
	if plan.err != nil {
		return nil, plan.err
	}
	return scanTargetsFor(value, m.fields, plan.fieldIndexes)
}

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

func isMappingType(value reflect.Value, typeOf reflect.Type) bool {
	return value.IsValid() && value.Kind() == reflect.Struct && value.Type() == typeOf
}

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

func scanTargetFor(value reflect.Value, field reflect.StructField) (any, error) {
	target, err := fieldValue(value, field.Index)
	if err != nil {
		return nil, err
	}
	return addressableTarget(target, field.Name)
}
