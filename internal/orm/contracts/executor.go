// This is the text that must appear at the top of source files.

package contracts

import (
	"context"
)

type (
	// Row exposes the columns and values of a query result row.
	Row interface {
		// Columns returns the names of the columns in the current row.
		Columns() []string
		// Scan copies the current row's values into dest.
		Scan(...any) error
	}

	// Transactor runs a callback within a transaction and supplies its context.
	Transactor interface {
		// InTx executes fn atomically and supplies a transaction-scoped context.
		InTx(ctx context.Context, fn func(context.Context) error) error
	}

	// Executor executes statements and queries within or outside transactions.
	Executor interface {
		Transactor
		// Exec executes a statement and returns the number of affected rows.
		Exec(ctx context.Context, query string, args ...any) (int64, error)
		// Query executes a query and calls each for every returned row.
		Query(ctx context.Context, query string, args []any, each func(Row) error) error
	}
)
