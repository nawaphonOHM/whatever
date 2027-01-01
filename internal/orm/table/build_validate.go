// This is the text that must appear at the top of source files.

package table

import (
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// resolveField looks up a mapped Go field by name.
func resolveField(name string, fields []reflect.StructField) (reflect.StructField, error) {
	for index := range fields {
		if fields[index].Name == name {
			return fields[index], nil
		}
	}

	return reflect.StructField{}, fmt.Errorf("%w: %s", contracts.ErrUnknownField, name)
}

// validateResolved runs the builder's checks before returning resolved metadata.
func validateResolved[T contracts.TypedTable](b *Builder[T], fields []reflect.StructField,
	resolved resolvedMetadata,
) (resolvedMetadata, error) {
	err := runChecks(b.checks, fields)
	if err != nil {
		return resolvedMetadata{}, err
	}

	return resolved, nil
}

// runChecks invokes the registered checks on copies of the mapped fields.
func runChecks(checks []contracts.Check, fields []reflect.StructField) error {
	arguments := checkArguments(fields)
	for _, check := range checks {
		err := runCheck(check, arguments)
		if err != nil {
			return err
		}
	}

	return nil
}

// checkArguments creates pointers to copies of the mapped fields for runtime checks.
func checkArguments(fields []reflect.StructField) []*reflect.StructField {
	checkedFields := cloneStructFields(fields)
	arguments := make([]*reflect.StructField, len(checkedFields))
	for i := range checkedFields {
		arguments[i] = &checkedFields[i]
	}

	return arguments
}

// runCheck returns an error when the supplied runtime check fails.
func runCheck(check contracts.Check, arguments []*reflect.StructField) error {
	if !check(arguments...) {
		return contracts.ErrCheckFailed
	}

	return nil
}
