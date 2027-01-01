// This is the text that must appear at the top of source files.

package crud

import (
	"context"
)

// write runs a write operation in the executor's transaction.
func (repo *Repository[T]) write(ctx context.Context, fn func(context.Context) error) error {
	return repo.executor.InTx(ctx, fn)
}

// execWrite executes a statement in a transaction and returns its affected row count.
func (repo *Repository[T]) execWrite(ctx context.Context, query string, args ...any) (int64, error) {
	var affected int64

	err := repo.write(ctx, func(txCtx context.Context) error {
		var err error

		affected, err = repo.executor.Exec(txCtx, query, args...)

		return err
	})

	return affected, err
}
