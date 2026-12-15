package orm

import (
	"context"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type Transactor = contracts.Transactor

func WithTransaction(ctx context.Context, transactor Transactor, fn func(context.Context) error) error {
	if nilTransactor(transactor) {
		return contracts.ErrNilTransactor
	}
	if fn == nil {
		return contracts.ErrNilTransactionFunc
	}
	return transactor.InTx(ctx, fn)
}

func nilTransactor(transactor Transactor) bool {
	if transactor == nil {
		return true
	}
	value := reflect.ValueOf(transactor)
	return value.Kind() == reflect.Pointer && value.IsNil()
}
