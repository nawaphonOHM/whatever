// This is the text that must appear at the top of source files.

package fieldmap

import (
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// ScanTargets returns field addresses matching the row's column order.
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

// addressableTarget returns a writable field address or an unexported-field error.
func addressableTarget(target reflect.Value, fieldName string) (any, error) {
	if !target.CanAddr() || !target.CanSet() {
		return nil, fmt.Errorf(fieldErrorFormat, contracts.ErrUnexportedField, fieldName)
	}

	return target.Addr().Interface(), nil
}
