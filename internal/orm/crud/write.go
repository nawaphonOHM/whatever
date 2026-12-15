package crud

import "context"

func (r *Repository[T]) write(ctx context.Context, fn func(context.Context) error) error {
	return r.executor.InTx(ctx, fn)
}

func (r *Repository[T]) execWrite(ctx context.Context, query string, args ...any) (int64, error) {
	var affected int64
	err := r.write(ctx, func(txCtx context.Context) error {
		var err error
		affected, err = r.executor.Exec(txCtx, query, args...)
		return err
	})
	return affected, err
}
