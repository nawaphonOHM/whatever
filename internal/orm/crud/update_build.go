// This is the text that must appear at the top of source files.

package crud

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

type (
	// updateInput holds the metadata, record values and SQL flavor for an update.
	updateInput[T contracts.TypedTable] struct {
		metadata *table.Metadata[T]
		values   []any
		flavor   sqlbuilder.Flavor
	}
)

// buildUpdate extracts record values and builds a primary-key-constrained update.
func buildUpdate[Record contracts.TypedTable](
	metadata *table.Metadata[Record], dialect contracts.Dialect, instance Record,
) (string, []any, error) {

	mapping := metadata.Mapping()

	values, err := mapping.Values(instance)
	if err != nil {
		return "", nil, err
	}

	flavor := dialect.Flavor()
	builder := flavor.NewUpdateBuilder().Update(quoteTable(flavor, metadata.QualifiedName()))
	input := updateInput[Record]{
		metadata: metadata, values: values, flavor: flavor,
	}

	return compileUpdate(builder, input)
}

// compileUpdate adds non-key assignments and primary key conditions to an update.
func compileUpdate[T contracts.TypedTable](
	builder *sqlbuilder.UpdateBuilder, input updateInput[T],
) (string, []any, error) {

	updated, err := addAssignments(builder, input)
	if err != nil {
		return "", nil, err
	}

	if !updated {
		return "", nil, ErrNoUpdatableFields
	}

	return buildUpdateWhere(builder, input)
}

// buildUpdateWhere adds primary key conditions and compiles the update statement.
func buildUpdateWhere[T contracts.TypedTable](
	builder *sqlbuilder.UpdateBuilder, input updateInput[T],
) (string, []any, error) {

	conditions, err := whereKey(builder, input.metadata, input.flavor, input.values)
	if err != nil {
		return "", nil, err
	}

	builder.Where(conditions...)

	query, args := builder.BuildWithFlavor(input.flavor)

	return query, args, nil
}

// addAssignments sets all non-primary-key columns and reports whether any were added.
func addAssignments[T contracts.TypedTable](
	builder *sqlbuilder.UpdateBuilder, input updateInput[T],
) (bool, error) {

	mapping := input.metadata.Mapping()
	fieldCount := mapping.Len()
	assignments := make([]string, 0, fieldCount-len(input.metadata.PrimaryKeyIndexes()))

	for index := range fieldCount {
		if input.metadata.IsPrimaryKeyIndex(index) {
			continue
		}

		column := input.flavor.Quote(mapping.ColumnAt(index))

		assignments = append(assignments, builder.Assign(column, input.values[index]))
	}

	builder.Set(assignments...)

	return len(assignments) > 0, nil
}
