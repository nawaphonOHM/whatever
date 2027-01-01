// This is the text that must appear at the top of source files.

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

type (
	// Client manages a PostgreSQL connection and provides ORM services.
	Client = postgres.Client
	// TypedTable supplies the table name associated with a model type.
	TypedTable = contracts.TypedTable
	// TableBuilder configures table metadata for a model.
	TableBuilder[T contracts.TypedTable] = table.Builder[T]
	// Metadata describes a model's table, columns, and registered functions.
	Metadata[T contracts.TypedTable] = table.Metadata[T]
	// Repository executes operations on a model's table.
	Repository[T contracts.TypedTable] = crud.Repository[T]
	// Executor executes SQL statements and transactions.
	Executor = contracts.Executor
	// Dialect describes the SQL behavior of a database provider.
	Dialect = contracts.Dialect
	// ExpressionSet constructs expressions for the supplied table metadata.
	ExpressionSet = expr.Set
)

// NewTable starts building table metadata for the supplied model instance.
func NewTable[T contracts.TypedTable](instance T) *TableBuilder[T] {
	return table.NewBuilder(instance)
}

// Connect opens a PostgreSQL client using the environment configuration.
func Connect(ctx context.Context) (*Client, error) {
	return postgres.Connect(ctx)
}

// Expressions creates an expression set bound to metadata, a dialect, and a SQL condition builder.
func Expressions[T contracts.TypedTable](metadata *Metadata[T], dialect Dialect, cond *sqlbuilder.Cond) *ExpressionSet {
	return expr.NewSet(metadata, cond, dialect)
}

// SetExitFunc replaces the configuration exit function and returns the previous function.
func SetExitFunc(exit func(int)) func(int) {
	return config.SetExitFunc(exit)
}
