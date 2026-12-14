package crud

import (
	"reflect"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

type updateInput struct {
	fields     []reflect.StructField
	values     []any
	primaryKey reflect.StructField
	flavor     sqlbuilder.Flavor
}

func buildUpdate[T contracts.TypedTable](
	metadata *table.Metadata[T], dialect contracts.Dialect, instance T,
) (string, []any, error) {
	fields := metadata.Fields()
	values, err := fieldmap.Values(instance, fields)
	if err != nil {
		return "", nil, err
	}
	builder := dialect.Flavor().NewUpdateBuilder().Update(dialect.Flavor().Quote(metadata.TableName()))
	input := updateInput{
		fields: fields, values: values, primaryKey: metadata.PrimaryKey(), flavor: dialect.Flavor(),
	}
	return compileUpdate(builder, input)
}

func compileUpdate(builder *sqlbuilder.UpdateBuilder, input updateInput) (string, []any, error) {
	key, updated, err := addAssignments(builder, input)
	if err != nil {
		return "", nil, err
	}
	if !updated {
		return "", nil, ErrNoUpdatableFields
	}
	return updateWithPrimaryKey(builder, input, key)
}

func updateWithPrimaryKey(
	builder *sqlbuilder.UpdateBuilder, input updateInput, key any,
) (string, []any, error) {
	column, err := fieldmap.Column(input.primaryKey)
	if err != nil {
		return "", nil, err
	}
	builder.Where(builder.E(input.flavor.Quote(column), key))
	query, args := builder.BuildWithFlavor(input.flavor)
	return query, args, nil
}

type updateAssignments struct {
	key         any
	builder     *sqlbuilder.UpdateBuilder
	assignments []string
	primaryKey  reflect.StructField
	flavor      sqlbuilder.Flavor
}

func addAssignments(builder *sqlbuilder.UpdateBuilder, input updateInput) (any, bool, error) {
	state := updateAssignments{
		assignments: make([]string, 0, len(input.fields)-1),
		primaryKey:  input.primaryKey, flavor: input.flavor, builder: builder,
	}
	for i, field := range input.fields {
		if err := state.add(field, input.values[i]); err != nil {
			return nil, false, err
		}
	}
	setAssignments(builder, state.assignments)
	return state.key, len(state.assignments) > 0, nil
}

func (s *updateAssignments) add(field reflect.StructField, value any) error {
	if field.Name == s.primaryKey.Name {
		s.key = value
		return nil
	}
	column, err := fieldmap.Column(field)
	if err != nil {
		return err
	}
	s.assignments = append(s.assignments, s.builder.Assign(s.flavor.Quote(column), value))
	return nil
}

func setAssignments(builder *sqlbuilder.UpdateBuilder, assignments []string) {
	if len(assignments) > 0 {
		builder.Set(assignments...)
	}
}
