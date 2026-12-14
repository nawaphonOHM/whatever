// Package orm provides a provider-neutral typed ORM facade.
package orm

import (
	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/crud"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/expr"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

type TypedTable = contracts.TypedTable
type TableBuilder[T contracts.TypedTable] = table.Builder[T]
type Metadata[T contracts.TypedTable] = table.Metadata[T]
type Repository[T contracts.TypedTable] = crud.Repository[T]
type Executor = contracts.Executor
type Dialect = contracts.Dialect
type ExpressionSet = expr.Set

func NewTable[T contracts.TypedTable](instance T) *TableBuilder[T] {
	return table.NewBuilder(instance)
}

func NewRepository[T contracts.TypedTable](
	executor Executor, dialect Dialect, metadata *Metadata[T],
) (*Repository[T], error) {
	return crud.NewRepository(executor, dialect, metadata)
}

func Expressions(dialect Dialect, cond *sqlbuilder.Cond) *ExpressionSet {
	return expr.NewSet(cond, dialect)
}
