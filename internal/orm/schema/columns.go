package schema

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type columnOptions struct {
	metadata contracts.TableSchema
	dialect  contracts.Dialect
	required map[string]bool
}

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

func newColumnOptions(metadata contracts.TableSchema, dialect contracts.Dialect) columnOptions {
	required := make(map[string]bool)
	markRequired(required, metadata.NotNullFields())
	markRequired(required, metadata.PrimaryKeys())
	markIdentityRequired(required, metadata)
	return columnOptions{metadata: metadata, dialect: dialect, required: required}
}

func markIdentityRequired(required map[string]bool, metadata contracts.TableSchema) {
	for index := 0; index < metadata.FieldCount(); index++ {
		if metadata.ColumnSpec(index).Identity != contracts.IdentityNone {
			required[metadata.FieldAt(index).Name] = true
		}
	}
}

func markRequired(required map[string]bool, fields []reflect.StructField) {
	for _, field := range fields {
		required[field.Name] = true
	}
}

func columnDefinition(options columnOptions, index int) (string, error) {
	metadata := options.metadata
	field := metadata.FieldAt(index)
	column, err := metadata.ColumnOf(field)
	if err != nil {
		return "", err
	}
	return typedColumnDefinition(options, index, field, column)
}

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
