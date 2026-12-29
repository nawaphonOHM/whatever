package table

import (
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func applyIdentities(specs []contracts.ColumnSpec, fields columnFields,
	values map[string]contracts.IdentityKind,
) error {
	for name, kind := range values {
		if err := applyIdentity(specs, fields, name, kind); err != nil {
			return err
		}
	}
	return nil
}

func applyIdentity(specs []contracts.ColumnSpec, fields columnFields, name string, kind contracts.IdentityKind) error {
	index, err := optionFieldIndex(fields, name)
	if err != nil {
		return err
	}
	return applyIdentityKind(specs, fields, index, kind)
}

func applyIdentityKind(specs []contracts.ColumnSpec, fields columnFields, index int,
	kind contracts.IdentityKind,
) error {
	if !isIntegerField(fields.fields[index]) || !validIdentityKind(kind) {
		return fmt.Errorf("%w: %s", contracts.ErrInvalidIdentity, fields.fields[index].Name)
	}
	specs[index].Identity = kind
	return nil
}

func validIdentityKind(kind contracts.IdentityKind) bool {
	return kind == contracts.IdentityByDefault || kind == contracts.IdentityAlways
}

func isIntegerField(field reflect.StructField) bool {
	switch field.Type.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return true
	default:
		return false
	}
}
