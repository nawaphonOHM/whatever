package crud

import (
	"context"
)

func (r *Repository[T]) Update(ctx context.Context, instance T) error {
	query, args, err := buildUpdate(r.metadata, r.dialect, instance)
	if err != nil {
		return err
	}
	_, err = r.executor.Exec(ctx, query, args...)
	return err
}
