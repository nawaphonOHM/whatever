package crud

import "context"

func (r *Repository[T]) Delete(ctx context.Context, key any) (int64, error) {
	query, args, err := buildDelete(r.metadata, r.dialect, key)
	if err != nil {
		return 0, err
	}
	return r.execWrite(ctx, query, args...)
}
