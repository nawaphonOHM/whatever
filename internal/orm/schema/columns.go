// This is the text that must appear at the top of source files.

package schema

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// columnOptions carries the dialect and required-field set used to render columns.
	columnOptions struct {
		metadata contracts.TableSchema
		dialect  contracts.Dialect
		required map[string]bool
	}
)

// columnDefinitions renders mapped columns in field order.
func columnDefinitions(metadata contracts.TableSchema, dialect contracts.Dialect) ([]string, error) {
	options := newColumnOptions(metadata, dialect)
	definitions := make([]string, 0, metadata.FieldCount())
	for index := 0; index < metadata.FieldCount(); index++ {
		definition, err := columnDefinition(options, index)
		if err != nil {
			return nil, err
		}

		definitions = append(definitions, definition)
	}

	return definitions, nil
}

// newColumnOptions marks primary-key, explicitly non-null, and identity fields as required.
func newColumnOptions(metadata contracts.TableSchema, dialect contracts.Dialect) columnOptions {
	required := make(map[string]bool)
	markRequired(required, metadata.NotNullFields())
	markRequired(required, metadata.PrimaryKeys())
	markIdentityRequired(required, metadata)

	return columnOptions{metadata: metadata, dialect: dialect, required: required}
}

// markIdentityRequired includes identity fields in the required-field set.
func markIdentityRequired(required map[string]bool, metadata contracts.TableSchema) {
	for index := 0; index < metadata.FieldCount(); index++ {
		if metadata.ColumnSpec(index).Identity != contracts.IdentityNone {
			required[metadata.FieldAt(index).Name] = true
		}
	}
}

// markRequired adds field names to the required-field set.
func markRequired(required map[string]bool, fields []reflect.StructField) {
	for index := range fields {
		required[fields[index].Name] = true
	}
}

// columnDefinition resolves a mapped column name and renders its definition.
func columnDefinition(options columnOptions, index int) (string, error) {
	metadata := options.metadata
	field := metadata.FieldAt(index)

	column, err := metadata.ColumnOf(field)
	if err != nil {
		return "", err
	}

	return typedColumnDefinition(options, index, field, column)
}

// typedColumnDefinition combines a quoted column name, SQL type, and constraints.
func typedColumnDefinition(
	options columnOptions, index int, field reflect.StructField, column string,
) (string, error) {
	metadata := options.metadata
	primaryKey := isPrimaryKey(metadata, field)

	typeName, err := columnType(field, metadata.ColumnSpec(index), primaryKey, options.dialect)
	if err != nil {
		return "", err
	}

	definition := strings.Join([]string{options.dialect.Flavor().Quote(column), typeName}, " ")

	return addColumnConstraints(definition, options, index), nil
}

// columnType uses an explicit override or asks the dialect to map the Go field type.
func columnType(field reflect.StructField, spec contracts.ColumnSpec, primaryKey bool,
	dialect contracts.Dialect,
) (string, error) {
	if spec.TypeOverride != "" {
		return spec.TypeOverride, nil
	}

	typeName, err := dialect.ColumnType(field.Type, primaryKey)
	if err != nil {
		return "", fmt.Errorf("%w: %s: %v", contracts.ErrUnsupportedType, field.Name, err)
	}

	return typeName, nil
}
