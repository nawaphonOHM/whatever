// This is the text that must appear at the top of source files.

package expr

import (
	"reflect"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// OhmSelect returns a builder function selecting the supplied mapped fields.
func (set *Set) OhmSelect() contracts.OhmSelect {
	return func(fields ...*reflect.StructField) *sqlbuilder.SelectBuilder {
		builder := set.newSelectBuilder()
		columns := make([]string, 0, len(fields))
		for _, field := range fields {
			column, err := set.quoteField(field)
			if err != nil {
				set.setError(err)

				return builder
			}

			columns = append(columns, column)
		}

		return builder.Select(columns...)
	}
}

// OhmFrom returns a builder function selecting from validated table names.
func (set *Set) OhmFrom() contracts.OhmFrom {
	return func(tableNames ...contracts.TableName) *sqlbuilder.SelectBuilder {
		builder := set.newSelectBuilder()

		tables, err := set.quoteTables(tableNames)
		if err != nil {
			set.setError(err)

			return builder
		}

		return builder.From(tables...)
	}
}

// OhmWhere returns a function that adds an owned expression to builder.
func (set *Set) OhmWhere(builder *sqlbuilder.SelectBuilder) contracts.OhmWhere {
	return func(expression contracts.Expression) *sqlbuilder.SelectBuilder {
		return set.addWhere(builder, expression)
	}
}

// addWhere checks the builder and set state before adding a condition.
func (set *Set) addWhere(builder *sqlbuilder.SelectBuilder, expression contracts.Expression) *sqlbuilder.SelectBuilder {
	if builder == nil {
		set.setError(contracts.ErrInvalidInstance)

		return builder
	}

	if set.err != nil {
		return builder
	}

	return set.addWhereExpression(builder, expression)
}

// addWhereExpression resolves an owned expression and adds its where clause.
func (set *Set) addWhereExpression(
	builder *sqlbuilder.SelectBuilder,
	expression contracts.Expression,
) *sqlbuilder.SelectBuilder {

	where, err := set.whereClause(expression)
	if err != nil {
		set.setError(err)

		return builder
	}

	return builder.AddWhereClause(where)
}

// newSelectBuilder uses the configured dialect when one is available.
func (set *Set) newSelectBuilder() *sqlbuilder.SelectBuilder {
	if set.dialect == nil {
		return sqlbuilder.NewSelectBuilder()
	}

	return set.dialect.Flavor().NewSelectBuilder()
}
