// This is the text that must appear at the top of source files.

package table

import (
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
)

// Build validates the configured table and returns its metadata.
func (b *Builder[T]) Build() (*Metadata[T], error) {
	return buildMetadata(b)
}

// buildMetadata prepares the mapping, resolves the options, and constructs metadata.
func buildMetadata[T contracts.TypedTable](builder *Builder[T]) (*Metadata[T], error) {
	input, err := prepare(builder.instance)
	if err != nil {
		return nil, err
	}

	fields := fieldsFromMapping(input.mapping)

	resolved, err := resolveMetadata(builder, input.mapping, fields)
	if err != nil {
		return nil, err
	}

	return makeMetadata(builder, input, resolved)
}

// resolveMetadata validates the key name and resolved fields and runs runtime checks.
func resolveMetadata[T contracts.TypedTable](
	builder *Builder[T], mapping *fieldmap.Mapping, fields []reflect.StructField,
) (resolvedMetadata, error) {
	err := validatePrimaryKeyName(builder.primaryKeyName)
	if err != nil {
		return resolvedMetadata{}, err
	}

	resolved, err := resolveMetadataFields(builder, mapping, fields)
	if err != nil {
		return resolvedMetadata{}, err
	}

	return validateResolved(builder, fields, resolved)
}

// resolveMetadataFields resolves keys, indexes, columns, and constraint specifications.
func resolveMetadataFields[T contracts.TypedTable](
	builder *Builder[T], mapping *fieldmap.Mapping, fields []reflect.StructField,
) (resolvedMetadata, error) {
	resolved, err := resolveKeyAndIndexMetadata(builder, fields)
	if err != nil {
		return resolvedMetadata{}, err
	}

	return resolveDeclaredSpecs(builder, mapping, fields, resolved)
}

// resolveDeclaredSpecs adds column, check, and index specifications to resolved metadata.
func resolveDeclaredSpecs[T contracts.TypedTable](builder *Builder[T], mapping *fieldmap.Mapping,
	fields []reflect.StructField, resolved resolvedMetadata,
) (resolvedMetadata, error) {
	result, err := resolveColumnsAndChecks(builder, mapping, fields, resolved)
	if err != nil {
		return resolvedMetadata{}, err
	}

	result.indexSpecs, err = resolveIndexSpecs(builder, result.uniqueKeys, result.indexes)
	if err != nil {
		return resolvedMetadata{}, err
	}

	return result, nil
}

// resolveColumnsAndChecks resolves column options and named check constraints.
func resolveColumnsAndChecks[T contracts.TypedTable](builder *Builder[T], mapping *fieldmap.Mapping,
	fields []reflect.StructField, resolved resolvedMetadata,
) (resolvedMetadata, error) {
	columnSpecs, err := resolveColumnSpecs(builder, mapping, fields)
	if err != nil {
		return resolvedMetadata{}, err
	}

	result := resolved

	result.columnSpecs = columnSpecs

	result.checks, result.primaryKeyComment, err = resolveCheckSpecs(builder)
	if err != nil {
		return resolvedMetadata{}, err
	}

	return result, nil
}

// resolveKeyAndIndexMetadata resolves key and index field names against the mapping.
func resolveKeyAndIndexMetadata[T contracts.TypedTable](
	builder *Builder[T], fields []reflect.StructField,
) (resolvedMetadata, error) {
	primaryKeys, notNulls, err := resolvePrimaryFields(builder, fields)
	if err != nil {
		return resolvedMetadata{}, err
	}

	uniqueKeys, indexes, err := resolveIndexes(builder, fields)
	if err != nil {
		return resolvedMetadata{}, err
	}

	return resolvedMetadata{
		primaryKeys: primaryKeys, notNulls: notNulls,
		uniqueKeys: uniqueKeys, indexes: indexes,
	}, nil
}
