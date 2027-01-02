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
		InTx(_ context.Context, _ func(context.Context) error) error
	}

	// Executor executes statements and queries within or outside transactions.
	Executor interface {
		Transactor
		// Exec executes a statement and returns the number of affected rows.
		Exec(_ context.Context, _ string, _ ...any) (int64, error)
		// Query executes a query and calls each for every returned row.
		Query(_ context.Context, _ string, _ []any, _ func(Row) error) error
	}
)
