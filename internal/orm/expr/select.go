package expr

import (
	"reflect"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func (s *Set) CustomSelect() contracts.CustomSelect {
	return func(fields ...*reflect.StructField) *sqlbuilder.SelectBuilder {
		builder := s.newSelectBuilder()
		columns := make([]string, 0, len(fields))
		for _, field := range fields {
			column, err := s.quoteField(field)
			if err != nil {
				s.setError(err)
				return builder
			}
			columns = append(columns, column)
		}
		return builder.Select(columns...)
	}
}

func (s *Set) CustomFrom() contracts.CustomFrom {
	return func(tableNames ...contracts.TableName) *sqlbuilder.SelectBuilder {
		builder := s.newSelectBuilder()
		tables, err := s.quoteTables(tableNames)
		if err != nil {
			s.setError(err)
			return builder
		}
		return builder.From(tables...)
	}
}

func (s *Set) CustomWhere(builder *sqlbuilder.SelectBuilder) contracts.CustomWhere {
	return func(where *sqlbuilder.WhereClause) *sqlbuilder.SelectBuilder {
		if builder == nil || where == nil {
			s.setError(contracts.ErrInvalidInstance)
			return builder
		}
		return builder.AddWhereClause(where)
	}
}

func (s *Set) newSelectBuilder() *sqlbuilder.SelectBuilder {
	if s.dialect == nil {
		return sqlbuilder.NewSelectBuilder()
	}
	return s.dialect.Flavor().NewSelectBuilder()
}
