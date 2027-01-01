// This is the text that must appear at the top of source files.

package orm

import (
	"context"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// Transactor runs callbacks in a transaction-scoped context.
	Transactor = contracts.Transactor
)

// WithTransaction runs fn in a transaction after validating its arguments.
func WithTransaction(ctx context.Context, transactor Transactor, fn func(context.Context) error) error {
	if nilTransactor(transactor) {
		return contracts.ErrNilTransactor
	}

	if fn == nil {
		return contracts.ErrNilTransactionFunc
	}

	return transactor.InTx(ctx, fn)
}

// nilTransactor recognizes both nil interfaces and interfaces containing nil pointers.
func nilTransactor(transactor Transactor) bool {
	if transactor == nil {
		return true
	}

	value := reflect.ValueOf(transactor)

	return value.Kind() == reflect.Pointer && value.IsNil()
}
