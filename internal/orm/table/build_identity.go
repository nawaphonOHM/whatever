// This is the text that must appear at the top of source files.

package table

import (
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// applyIdentities applies the configured identity kind to each named column.
func applyIdentities(specs []contracts.ColumnSpec, fields columnFields,
	values map[string]contracts.IdentityKind,
) error {
	for name, kind := range values {
		err := applyIdentity(specs, fields, name, kind)
		if err != nil {
			return err
		}
	}

	return nil
}

// applyIdentity resolves the named field before assigning its identity kind.
func applyIdentity(specs []contracts.ColumnSpec, fields columnFields, name string, kind contracts.IdentityKind) error {
	index, err := optionFieldIndex(fields, name)
	if err != nil {
		return err
	}

	return applyIdentityKind(specs, fields, index, kind)
}

// applyIdentityKind validates the field and kind before updating the column specification.
func applyIdentityKind(specs []contracts.ColumnSpec, fields columnFields, index int,
	kind contracts.IdentityKind,
) error {
	if !isIntegerField(fields.fields[index]) || !validIdentityKind(kind) {
		return fmt.Errorf("%w: %s", contracts.ErrInvalidIdentity, fields.fields[index].Name)
	}

	specs[index].Identity = kind

	return nil
}

// validIdentityKind reports whether kind is a supported explicit identity mode.
func validIdentityKind(kind contracts.IdentityKind) bool {
	return kind == contracts.IdentityByDefault || kind == contracts.IdentityAlways
}

// isIntegerField reports whether the field has a signed or unsigned integer kind.
func isIntegerField(field reflect.StructField) bool {
	switch field.Type.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return true
	default:
		return false
	}
}
