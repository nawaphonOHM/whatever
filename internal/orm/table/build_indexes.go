// This is the text that must appear at the top of source files.

package table

import (
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// resolveIndexes resolves the builder's unique and non-unique index fields.
func resolveIndexes[T contracts.TypedTable](builder *Builder[T], fields []reflect.StructField) (
	uniqueKeys, indexes map[contracts.IndexName][]reflect.StructField,
	err error,
) {
	uniqueKeys, err = resolveIndexMap(builder.uniqueKeys, fields)
	if err != nil {
		return nil, nil, err
	}

	indexes, err = resolveIndexMap(builder.indexes, fields)

	return uniqueKeys, indexes, err
}

// resolveIndexMap resolves each index's field names against the mapped fields.
func resolveIndexMap(source map[contracts.IndexName][]string, fields []reflect.StructField) (
	map[contracts.IndexName][]reflect.StructField,
	error,
) {
	resolved := make(map[contracts.IndexName][]reflect.StructField, len(source))
	for name, names := range source {
		items, err := resolveIndex(name, names, fields)
		if err != nil {
			return nil, err
		}

		resolved[name] = items
	}

	return resolved, nil
}

// resolveIndex validates an index and resolves its field names.
func resolveIndex(
	name contracts.IndexName, names []string, fields []reflect.StructField,
) ([]reflect.StructField, error) {
	err := validateIndex(name, names)
	if err != nil {
		return nil, err
	}

	return resolveFields(names, fields)
}

// validateIndex rejects empty names or field lists and validates the identifier.
func validateIndex(name contracts.IndexName, names []string) error {
	if name == "" || len(names) == 0 {
		return contracts.ErrEmptyIndex
	}

	return validateIndexName(name)
}

// validateIndexName checks that an index name is a valid identifier.
func validateIndexName(name contracts.IndexName) error {
	if !tableIdentifierPattern.MatchString(string(name)) {
		return contracts.ErrInvalidIndex
	}

	return nil
}
