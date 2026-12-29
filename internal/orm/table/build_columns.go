package table

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
)

func resolveColumnSpecs[T contracts.TypedTable](
	b *Builder[T], mapping *fieldmap.Mapping, fields []reflect.StructField,
) ([]contracts.ColumnSpec, error) {
	specs := make([]contracts.ColumnSpec, mapping.Len())
	fieldOptions := columnFields{mapping: mapping, fields: fields}
	if err := applyTypeOverrides(specs, fieldOptions, b.columnTypes); err != nil {
		return nil, err
	}
	if err := applyRemainingOptions(specs, fieldOptions, b.defaults, b.identities); err != nil {
		return nil, err
	}
	return specs, applyColumnComments(specs, fieldOptions, b.columnComments)
}

type columnFields struct {
	mapping *fieldmap.Mapping
	fields  []reflect.StructField
}

func applyRemainingOptions(specs []contracts.ColumnSpec, fields columnFields, defaults map[string]string,
	identities map[string]contracts.IdentityKind,
) error {
	if err := applyDefaults(specs, fields, defaults); err != nil {
		return err
	}
	return applyIdentities(specs, fields, identities)
}

func applyTypeOverrides(specs []contracts.ColumnSpec, fields columnFields, values map[string]string) error {
	for name, sqlType := range values {
		if err := applyTypeOverride(specs, fields, name, sqlType); err != nil {
			return err
		}
	}
	return nil
}

func applyTypeOverride(specs []contracts.ColumnSpec, fields columnFields, name, sqlType string) error {
	if strings.TrimSpace(sqlType) == "" {
		return fmt.Errorf("%w: %s", contracts.ErrInvalidColumnType, name)
	}
	index, err := optionFieldIndex(fields, name)
	if err != nil {
		return err
	}
	specs[index].TypeOverride = sqlType
	return nil
}

func applyDefaults(specs []contracts.ColumnSpec, fields columnFields, values map[string]string) error {
	for name, expression := range values {
		if err := applyColumnDefault(specs, fields, name, expression); err != nil {
			return err
		}
	}
	return nil
}

func applyColumnDefault(specs []contracts.ColumnSpec, fields columnFields, name, expression string) error {
	if strings.TrimSpace(expression) == "" {
		return fmt.Errorf("%w: %s", contracts.ErrInvalidColumnDefault, name)
	}
	index, err := optionFieldIndex(fields, name)
	if err != nil {
		return err
	}
	specs[index].Default = expression
	return nil
}
