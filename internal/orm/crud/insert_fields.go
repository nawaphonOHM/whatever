package crud

import (
	"reflect"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/fieldmap"
)

type insertFieldsState struct {
	columns    []string
	args       []any
	identity   *reflect.StructField
	primaryKey reflect.StructField
	flavor     sqlbuilder.Flavor
}

type insertFieldsResult struct {
	identity *reflect.StructField
	columns  []string
	args     []any
}

func insertFields(fields []reflect.StructField, values []any, primaryKey reflect.StructField,
	dialect contracts.Dialect,
) (insertFieldsResult, error) {
	state := insertFieldsState{
		columns: make([]string, 0, len(fields)), args: make([]any, 0, len(values)),
		primaryKey: primaryKey, flavor: dialect.Flavor(),
	}
	for i, field := range fields {
		if err := state.append(field, values[i]); err != nil {
			return insertFieldsResult{}, err
		}
	}
	return insertFieldsResult{
		columns: state.columns, args: state.args, identity: state.identity,
	}, nil
}

func (s *insertFieldsState) append(field reflect.StructField, value any) error {
	if omitIdentity(field, value, s.primaryKey) {
		identity := s.primaryKey
		s.identity = &identity
		return nil
	}
	column, err := fieldmap.Column(field)
	if err != nil {
		return err
	}
	s.columns = append(s.columns, s.flavor.Quote(column))
	s.args = append(s.args, value)
	return nil
}

func omitIdentity(field reflect.StructField, value any, primaryKey reflect.StructField) bool {
	return field.Name == primaryKey.Name && isInteger(field.Type) && isZero(value)
}

func isInteger(t reflect.Type) bool {
	return t.Kind() >= reflect.Int && t.Kind() <= reflect.Int64
}

func isZero(value any) bool {
	if value == nil {
		return true
	}
	return reflect.ValueOf(value).IsZero()
}
