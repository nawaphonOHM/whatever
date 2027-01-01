// This is the text that must appear at the top of source files.

package table

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
)

type (
	// columnFields associates the mapped columns with their Go fields.
	columnFields struct {
		mapping *fieldmap.Mapping
		fields  []reflect.StructField
	}
)

// resolveColumnSpecs applies the builder's column options to the mapped fields.
func resolveColumnSpecs[T contracts.TypedTable](
	builder *Builder[T], mapping *fieldmap.Mapping, fields []reflect.StructField,
) ([]contracts.ColumnSpec, error) {
	specs := make([]contracts.ColumnSpec, mapping.Len())
	fieldOptions := columnFields{mapping: mapping, fields: fields}
	err := applyTypeOverrides(specs, fieldOptions, builder.columnTypes)
	if err != nil {
		return nil, err
	}

	err = applyRemainingOptions(specs, fieldOptions, builder.defaults, builder.identities)
	if err != nil {
		return nil, err
	}

	return specs, applyColumnComments(specs, fieldOptions, builder.columnComments)
}

// applyRemainingOptions applies defaults before identity options to resolved columns.
func applyRemainingOptions(specs []contracts.ColumnSpec, fields columnFields, defaults map[string]string,
	identities map[string]contracts.IdentityKind,
) error {
	err := applyDefaults(specs, fields, defaults)
	if err != nil {
		return err
	}

	return applyIdentities(specs, fields, identities)
}

// applyTypeOverrides applies each configured SQL type to its mapped column.
func applyTypeOverrides(specs []contracts.ColumnSpec, fields columnFields, values map[string]string) error {
	for name, sqlType := range values {
		err := applyTypeOverride(specs, fields, name, sqlType)
		if err != nil {
			return err
		}
	}

	return nil
}

// applyTypeOverride rejects blank types and resolves the named field before assigning its type.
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

// applyDefaults applies each configured default expression to its mapped column.
func applyDefaults(specs []contracts.ColumnSpec, fields columnFields, values map[string]string) error {
	for name, expression := range values {
		err := applyColumnDefault(specs, fields, name, expression)
		if err != nil {
			return err
		}
	}

	return nil
}

// applyColumnDefault rejects blank expressions and resolves the field before assigning its default.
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
