package crud

import (
	"reflect"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type insertFieldsState struct {
	columns   []string
	args      []any
	flavor    sqlbuilder.Flavor
	returnsID bool
}

type insertFieldsResult struct {
	columns   []string
	args      []any
	returnsID bool
}

func insertFields(input insertInput, identityColumn string, dialect contracts.Dialect) (insertFieldsResult, error) {
	state := insertFieldsState{
		columns: make([]string, 0, input.mapping.Len()),
		args:    make([]any, 0, len(input.values)), flavor: dialect.Flavor(),
	}
	for index := 0; index < input.mapping.Len(); index++ {
		column := input.mapping.ColumnAt(index)
		if err := state.append(column, input.values[index], identityColumn); err != nil {
			return insertFieldsResult{}, err
		}
	}
	return insertFieldsResult{
		columns: state.columns, args: state.args, returnsID: state.returnsID,
	}, nil
}

func (s *insertFieldsState) append(column string, value any, identityColumn string) error {
	if omitIdentity(column, value, identityColumn) {
		s.returnsID = true
		return nil
	}
	s.columns = append(s.columns, s.flavor.Quote(column))
	s.args = append(s.args, value)
	return nil
}

func omitIdentity(column string, value any, identityColumn string) bool {
	return identityColumn != "" && column == identityColumn && isZero(value)
}

func isZero(value any) bool {
	if value == nil {
		return true
	}
	return reflect.ValueOf(value).IsZero()
}
