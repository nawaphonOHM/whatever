package table

import (
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
)

func (b *Builder[T]) Build() (*Metadata[T], error) {
	return buildMetadata(b)
}

func buildMetadata[T contracts.TypedTable](b *Builder[T]) (*Metadata[T], error) {
	input, err := prepare(b.instance)
	if err != nil {
		return nil, err
	}
	fields := fieldsFromMapping(input.mapping)
	resolved, err := resolveMetadata(b, input.mapping, fields)
	if err != nil {
		return nil, err
	}
	return makeMetadata(b, input, resolved)
}

func resolveMetadata[T contracts.TypedTable](
	b *Builder[T], mapping *fieldmap.Mapping, fields []reflect.StructField,
) (resolvedMetadata, error) {
	if err := validatePrimaryKeyName(b.primaryKeyName); err != nil {
		return resolvedMetadata{}, err
	}
	resolved, err := resolveMetadataFields(b, mapping, fields)
	if err != nil {
		return resolvedMetadata{}, err
	}
	return validateResolved(b, fields, resolved)
}

func resolveMetadataFields[T contracts.TypedTable](
	b *Builder[T], mapping *fieldmap.Mapping, fields []reflect.StructField,
) (resolvedMetadata, error) {
	resolved, err := resolveKeyAndIndexMetadata(b, fields)
	if err != nil {
		return resolvedMetadata{}, err
	}
	return resolveDeclaredSpecs(b, mapping, fields, resolved)
}

func resolveDeclaredSpecs[T contracts.TypedTable](b *Builder[T], mapping *fieldmap.Mapping,
	fields []reflect.StructField, resolved resolvedMetadata,
) (resolvedMetadata, error) {
	result, err := resolveColumnsAndChecks(b, mapping, fields, resolved)
	if err != nil {
		return resolvedMetadata{}, err
	}
	result.indexSpecs, err = resolveIndexSpecs(b, result.uniqueKeys, result.indexes)
	if err != nil {
		return resolvedMetadata{}, err
	}
	return result, nil
}

func resolveColumnsAndChecks[T contracts.TypedTable](b *Builder[T], mapping *fieldmap.Mapping,
	fields []reflect.StructField, resolved resolvedMetadata,
) (resolvedMetadata, error) {
	columnSpecs, err := resolveColumnSpecs(b, mapping, fields)
	if err != nil {
		return resolvedMetadata{}, err
	}
	result := resolved
	result.columnSpecs = columnSpecs
	result.checks, result.primaryKeyComment, err = resolveCheckSpecs(b)
	if err != nil {
		return resolvedMetadata{}, err
	}
	return result, nil
}

func resolveKeyAndIndexMetadata[T contracts.TypedTable](
	b *Builder[T], fields []reflect.StructField,
) (resolvedMetadata, error) {
	primaryKeys, notNulls, err := resolvePrimaryFields(b, fields)
	if err != nil {
		return resolvedMetadata{}, err
	}
	uniqueKeys, indexes, err := resolveIndexes(b, fields)
	if err != nil {
		return resolvedMetadata{}, err
	}
	return resolvedMetadata{
		primaryKeys: primaryKeys, notNulls: notNulls,
		uniqueKeys: uniqueKeys, indexes: indexes,
	}, nil
}
