package crud

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

type updateInput[T contracts.TypedTable] struct {
	metadata *table.Metadata[T]
	values   []any
	flavor   sqlbuilder.Flavor
}

func buildUpdate[T contracts.TypedTable](
	metadata *table.Metadata[T], dialect contracts.Dialect, instance T,
) (string, []any, error) {
	mapping := metadata.Mapping()
	values, err := mapping.Values(instance)
	if err != nil {
		return "", nil, err
	}
	builder := dialect.Flavor().NewUpdateBuilder().Update(dialect.Flavor().Quote(metadata.TableName()))
	input := updateInput[T]{
		metadata: metadata, values: values, flavor: dialect.Flavor(),
	}
	return compileUpdate(builder, input)
}

func compileUpdate[T contracts.TypedTable](
	builder *sqlbuilder.UpdateBuilder, input updateInput[T],
) (string, []any, error) {
	key, updated, err := addAssignments(builder, input)
	if err != nil {
		return "", nil, err
	}
	if !updated {
		return "", nil, ErrNoUpdatableFields
	}
	return updateWithPrimaryKey(builder, input, key)
}

func updateWithPrimaryKey[T contracts.TypedTable](
	builder *sqlbuilder.UpdateBuilder, input updateInput[T], key any,
) (string, []any, error) {
	column := input.flavor.Quote(input.metadata.PrimaryKeyColumn())
	builder.Where(builder.E(column, key))
	query, args := builder.BuildWithFlavor(input.flavor)
	return query, args, nil
}

type updateAssignments struct {
	builder         *sqlbuilder.UpdateBuilder
	key             *any
	assignments     []string
	primaryKeyIndex int
}

func addAssignments[T contracts.TypedTable](
	builder *sqlbuilder.UpdateBuilder, input updateInput[T],
) (any, bool, error) {
	var key any
	mapping := input.metadata.Mapping()
	fieldCount := mapping.Len()
	state := updateAssignments{
		assignments: make([]string, 0, fieldCount-1),
		key:         &key, primaryKeyIndex: input.metadata.PrimaryKeyIndex(), builder: builder,
	}
	for index := range fieldCount {
		column := input.flavor.Quote(mapping.ColumnAt(index))
		if err := state.add(index, column, input.values[index]); err != nil {
			return nil, false, err
		}
	}
	setAssignments(builder, state.assignments)
	return key, len(state.assignments) > 0, nil
}

func (s *updateAssignments) add(index int, column string, value any) error {
	if index == s.primaryKeyIndex {
		*s.key = value
		return nil
	}
	s.assignments = append(s.assignments, s.builder.Assign(column, value))
	return nil
}

func setAssignments(builder *sqlbuilder.UpdateBuilder, assignments []string) {
	if len(assignments) > 0 {
		builder.Set(assignments...)
	}
}
