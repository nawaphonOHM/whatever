// Package orm provides a typed PostgreSQL ORM facade.
package orm

import (
	"context"

	"github.com/huandu/go-sqlbuilder"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/crud"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/expr"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/provider/postgres"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/provider/postgres/config"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/table"
)

type Client = postgres.Client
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

func Connect(ctx context.Context) (*Client, error) {
	return postgres.Connect(ctx)
}

func NewRepository[T contracts.TypedTable](client *Client, metadata *Metadata[T]) (*Repository[T], error) {
	if client == nil {
		return nil, crud.ErrNilClient
	}
	return crud.NewRepository(client.Executor(), client.Dialect(), metadata)
}

func Expressions(client *Client, cond *sqlbuilder.Cond) *ExpressionSet {
	if client == nil {
		return expr.NewSet(cond, nil)
	}
	return expr.NewSet(cond, client.Dialect())
}

func SetExitFunc(exit func(int)) func(int) {
	return config.SetExitFunc(exit)
}
