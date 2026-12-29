package table

import (
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func resolveField(name string, fields []reflect.StructField) (reflect.StructField, error) {
	for _, field := range fields {
		if field.Name == name {
			return field, nil
		}
	}
	return reflect.StructField{}, fmt.Errorf("%w: %s", contracts.ErrUnknownField, name)
}

func validateResolved[T contracts.TypedTable](b *Builder[T], fields []reflect.StructField,
	resolved resolvedMetadata,
) (resolvedMetadata, error) {
	if err := runChecks(b.checks, fields); err != nil {
		return resolvedMetadata{}, err
	}
	return resolved, nil
}

func runChecks(checks []contracts.Check, fields []reflect.StructField) error {
	arguments := checkArguments(fields)
	for _, check := range checks {
		if err := runCheck(check, arguments); err != nil {
			return err
		}
	}
	return nil
}

func checkArguments(fields []reflect.StructField) []*reflect.StructField {
	checkedFields := cloneStructFields(fields)
	arguments := make([]*reflect.StructField, len(checkedFields))
	for i := range checkedFields {
		arguments[i] = &checkedFields[i]
	}
	return arguments
}

func runCheck(check contracts.Check, arguments []*reflect.StructField) error {
	if !check(arguments...) {
		return contracts.ErrCheckFailed
	}
	return nil
}
