package table

import (
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
)

type buildInput struct {
	mapping   *fieldmap.Mapping
	tableName string
}

func (b *Builder[T]) Build() (*Metadata[T], error) {
	return buildMetadata(b)
}

func buildMetadata[T contracts.TypedTable](b *Builder[T]) (*Metadata[T], error) {
	input, err := prepare(b.instance)
	if err != nil {
		return nil, err
	}
	fields := fieldsFromMapping(input.mapping)
	resolved, err := resolveMetadata(b, fields)
	if err != nil {
		return nil, err
	}
	return makeMetadata(b, input, resolved)
}

func resolveMetadata[T contracts.TypedTable](
	b *Builder[T], fields []reflect.StructField,
) (resolvedMetadata, error) {
	primaryKey, notNulls, err := resolvePrimaryFields(b, fields)
	if err != nil {
		return resolvedMetadata{}, err
	}
	uniqueKeys, indexes, err := resolveIndexes(b, fields)
	if err != nil {
		return resolvedMetadata{}, err
	}
	resolved := resolvedMetadata{
		primaryKey: primaryKey, notNulls: notNulls,
		uniqueKeys: uniqueKeys, indexes: indexes,
	}
	return validateResolved(b, fields, resolved)
}

func validateResolved[T contracts.TypedTable](
	b *Builder[T], fields []reflect.StructField, resolved resolvedMetadata,
) (resolvedMetadata, error) {
	if err := runChecks(b.checks, fields); err != nil {
		return resolvedMetadata{}, err
	}
	return resolved, nil
}

func resolvePrimaryFields[T contracts.TypedTable](
	b *Builder[T], fields []reflect.StructField,
) (reflect.StructField, []reflect.StructField, error) {
	primaryKey, err := resolvePrimaryKey(b.primaryKey, fields)
	if err != nil {
		return reflect.StructField{}, nil, err
	}
	notNulls, err := resolveFields(b.notNulls, fields)
	if err != nil {
		return reflect.StructField{}, nil, err
	}
	return primaryKey, notNulls, nil
}

func resolveFields(names []string, fields []reflect.StructField) ([]reflect.StructField, error) {
	resolved := make([]reflect.StructField, 0, len(names))
	for _, name := range names {
		field, err := resolveField(name, fields)
		if err != nil {
			return nil, err
		}
		resolved = append(resolved, field)
	}
	return resolved, nil
}
