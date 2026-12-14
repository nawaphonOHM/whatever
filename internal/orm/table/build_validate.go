package table

import (
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func resolvePrimaryKey(name string, fields []reflect.StructField) (reflect.StructField, error) {
	if name == "" {
		return reflect.StructField{}, contracts.ErrNoPrimaryKey
	}
	return resolveField(name, fields)
}

func resolveField(name string, fields []reflect.StructField) (reflect.StructField, error) {
	for _, field := range fields {
		if field.Name == name {
			return field, nil
		}
	}
	return reflect.StructField{}, fmt.Errorf("%w: %s", contracts.ErrUnknownField, name)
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
