// This is the text that must appear at the top of source files.

package crud

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// fakeExecutor records statements and transaction use while returning configured rows and counts.
	fakeExecutor struct {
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

	// fakeTransactionContextKey marks contexts passed to fake transaction callbacks.
	fakeTransactionContextKey struct{}
)

// InTx records a transaction and invokes its callback unless a transaction error is configured.
func (executor *fakeExecutor) InTx(ctx context.Context, fn func(context.Context) error) error {
	executor.txCalls++
	if executor.txErr != nil {
		return *executor.txErr
	}

	return fn(context.WithValue(ctx, fakeTransactionContextKey{}, true))
}

// Exec records a statement and returns the configured affected row count.
func (executor *fakeExecutor) Exec(ctx context.Context, query string, args ...any) (int64, error) {
	err := ctx.Err()
	if err != nil {
		return 0, err
	}

	executor.execs = append(executor.execs, query)
	executor.execArgs = append(executor.execArgs, args)
	executor.execInTx = append(executor.execInTx, inFakeTransaction(ctx))

	return executor.affected, nil
}

// Query records the query and passes configured rows to each.
func (executor *fakeExecutor) Query(
	ctx context.Context, query string, args []any, each func(contracts.Row) error,
) error {
	err := ctx.Err()
	if err != nil {
		return err
	}

	executor.query = query
	executor.queryArgs = args
	executor.queryInTx = append(executor.queryInTx, inFakeTransaction(ctx))

	return scanFakeRows(executor.rows, each)
}

// inFakeTransaction reports whether the context was marked by fakeExecutor.InTx.
func inFakeTransaction(ctx context.Context) bool {
	inTransaction, ok := ctx.Value(fakeTransactionContextKey{}).(bool)
	return ok && inTransaction
}
