package expr

import (
	"reflect"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func (s *Set) OhmSelect() contracts.OhmSelect {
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

func (s *Set) OhmFrom() contracts.OhmFrom {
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

func (s *Set) OhmWhere(builder *sqlbuilder.SelectBuilder) contracts.OhmWhere {
	return func(expression contracts.Expression) *sqlbuilder.SelectBuilder {
		return s.addWhere(builder, expression)
	}
}

func (s *Set) addWhere(builder *sqlbuilder.SelectBuilder, expression contracts.Expression) *sqlbuilder.SelectBuilder {
	if builder == nil {
		s.setError(contracts.ErrInvalidInstance)
		return builder
	}
	if s.err != nil {
		return builder
	}
	return s.addWhereExpression(builder, expression)
}

func (s *Set) addWhereExpression(
	builder *sqlbuilder.SelectBuilder,
	expression contracts.Expression,
) *sqlbuilder.SelectBuilder {
	where, err := s.whereClause(expression)
	if err != nil {
		s.setError(err)
		return builder
	}
	return builder.AddWhereClause(where)
}

func (s *Set) newSelectBuilder() *sqlbuilder.SelectBuilder {
	if s.dialect == nil {
		return sqlbuilder.NewSelectBuilder()
	}
	return s.dialect.Flavor().NewSelectBuilder()
}
