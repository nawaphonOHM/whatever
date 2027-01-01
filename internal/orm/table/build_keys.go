// This is the text that must appear at the top of source files.

package table

import (
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// resolvePrimaryFields resolves the configured primary-key and non-null field names.
func resolvePrimaryFields[T contracts.TypedTable](
	builder *Builder[T], fields []reflect.StructField,
) (primaryKeys, notNulls []reflect.StructField, err error) {
	keys, err := resolvePrimaryKeys(builder.primaryKeys, fields)
	if err != nil {
		return nil, nil, err
	}

	notNulls, err = resolveFields(builder.notNulls, fields)

	return keys, notNulls, err
}

// resolvePrimaryKeys requires at least one primary key and resolves its fields.
func resolvePrimaryKeys(names []string, fields []reflect.StructField) ([]reflect.StructField, error) {
	if len(names) == 0 {
		return nil, contracts.ErrNoPrimaryKey
	}

	return resolveAndValidatePrimaryKeys(names, fields)
}

// resolveAndValidatePrimaryKeys resolves the fields and rejects duplicate primary keys.
func resolveAndValidatePrimaryKeys(names []string, fields []reflect.StructField) ([]reflect.StructField, error) {
	keys, err := resolveFields(names, fields)
	if err != nil {
		return nil, err
	}

	err = validateUniqueKeys(keys)
	if err != nil {
		return nil, err
	}

	return keys, nil
}

// validateUniqueKeys rejects duplicate fields in a primary key.
func validateUniqueKeys(fields []reflect.StructField) error {
	if hasDuplicateFields(fields) {
		return fmt.Errorf("%w: duplicate primary-key field", contracts.ErrInvalidPrimaryKey)
	}

	return nil
}

// validatePrimaryKeyName accepts an empty name or a valid identifier.
func validatePrimaryKeyName(name string) error {
	if name != "" && !tableIdentifierPattern.MatchString(name) {
		return contracts.ErrInvalidPrimaryKeyName
	}

	return nil
}

// hasDuplicateFields reports whether field names occur more than once.
func hasDuplicateFields(fields []reflect.StructField) bool {
	seen := make(map[string]struct{}, len(fields))
	for index := range fields {
		if _, ok := seen[fields[index].Name]; ok {
			return true
		}

		seen[fields[index].Name] = struct{}{}
	}

	return false
}
