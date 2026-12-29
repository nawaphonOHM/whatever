package contracts

import "context"

type Row interface {
	// Columns returns the names of the columns in the current row.
	Columns() []string
	// Scan copies the current row's values into dest.
	Scan(...any) error
}

// Transactor runs a callback within a transaction and supplies its context.
type Transactor interface {
	// InTx executes fn atomically and supplies a transaction-scoped context.
	InTx(context.Context, func(context.Context) error) error
}

type Executor interface {
	Transactor
	// Exec executes a statement and returns the number of affected rows.
	Exec(context.Context, string, ...any) (int64, error)
	// Query executes a query and calls each for every returned row.
	Query(context.Context, string, []any, func(Row) error) error
}
