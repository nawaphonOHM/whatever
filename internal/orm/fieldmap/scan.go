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
	mapping, err := MappingFor(value.Type())
	if err != nil {
		return nil, err
	}
	return mapping.ScanTargets(value, row.Columns())
}

func addressableTarget(target reflect.Value, fieldName string) (any, error) {
	if !target.CanAddr() || !target.CanSet() {
		return nil, fmt.Errorf(fieldErrorFormat, contracts.ErrUnexportedField, fieldName)
	}
	return target.Addr().Interface(), nil
}
