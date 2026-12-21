package crud

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type fakeExecutor struct {
	txErr     *error
	query     string
	queryArgs []any
	execs     []string
	execArgs  [][]any
	execInTx  []bool
	queryInTx []bool
	rows      []fakeRow
	affected  int64
	txCalls   int
}

type fakeTransactionContextKey struct{}

func (f *fakeExecutor) InTx(ctx context.Context, fn func(context.Context) error) error {
	f.txCalls++
	if f.txErr != nil {
		return *f.txErr
	}
	return fn(context.WithValue(ctx, fakeTransactionContextKey{}, true))
}

func (f *fakeExecutor) Exec(ctx context.Context, query string, args ...any) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	f.execs = append(f.execs, query)
	f.execArgs = append(f.execArgs, args)
	f.execInTx = append(f.execInTx, inFakeTransaction(ctx))
	return f.affected, nil
}

func (f *fakeExecutor) Query(ctx context.Context, query string, args []any, each func(contracts.Row) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	f.query = query
	f.queryArgs = args
	f.queryInTx = append(f.queryInTx, inFakeTransaction(ctx))
	return scanFakeRows(f.rows, each)
}

func inFakeTransaction(ctx context.Context) bool {
	inTransaction, ok := ctx.Value(fakeTransactionContextKey{}).(bool)
	return ok && inTransaction
}
