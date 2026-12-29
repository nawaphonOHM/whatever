package crud

import "context"

func (r *Repository[T]) DeleteByKey(ctx context.Context, probe T) (int64, error) {
	values, err := r.mapping.Values(probe)
	if err != nil {
		return 0, err
	}
	query, args, err := buildDelete(r.metadata, r.dialect, values)
	if err != nil {
		return 0, err
	}
	return r.execWrite(ctx, query, args...)
}
