package table

import (
	"fmt"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func resolvePrimaryFields[T contracts.TypedTable](
	b *Builder[T], fields []reflect.StructField,
) (primaryKeys, notNulls []reflect.StructField, err error) {
	keys, err := resolvePrimaryKeys(b.primaryKeys, fields)
	if err != nil {
		return nil, nil, err
	}
	notNulls, err = resolveFields(b.notNulls, fields)
	return keys, notNulls, err
}

func resolvePrimaryKeys(names []string, fields []reflect.StructField) ([]reflect.StructField, error) {
	if len(names) == 0 {
		return nil, contracts.ErrNoPrimaryKey
	}
	return resolveAndValidatePrimaryKeys(names, fields)
}

func resolveAndValidatePrimaryKeys(names []string, fields []reflect.StructField) ([]reflect.StructField, error) {
	keys, err := resolveFields(names, fields)
	if err != nil {
		return nil, err
	}
	if err := validateUniqueKeys(keys); err != nil {
		return nil, err
	}
	return keys, nil
}

func validateUniqueKeys(fields []reflect.StructField) error {
	if hasDuplicateFields(fields) {
		return fmt.Errorf("%w: duplicate primary-key field", contracts.ErrInvalidPrimaryKey)
	}
	return nil
}

func validatePrimaryKeyName(name string) error {
	if name != "" && !tableIdentifierPattern.MatchString(name) {
		return contracts.ErrInvalidPrimaryKeyName
	}
	return nil
}

func hasDuplicateFields(fields []reflect.StructField) bool {
	seen := make(map[string]struct{}, len(fields))
	for _, field := range fields {
		if _, ok := seen[field.Name]; ok {
			return true
		}
		seen[field.Name] = struct{}{}
	}
	return false
}
