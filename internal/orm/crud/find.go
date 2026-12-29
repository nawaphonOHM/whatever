package crud

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func (r *Repository[T]) FindByKey(ctx context.Context, probe T) (T, error) {
	var zero T
	values, err := r.mapping.Values(probe)
	if err != nil {
		return zero, err
	}
	return r.findProbeResult(ctx, values)
}

func (r *Repository[T]) findProbeResult(ctx context.Context, values []any) (T, error) {
	var zero T
	rows, err := r.queryRows(ctx, values)
	if err != nil {
		return zero, err
	}
	if len(rows) == 0 {
		return zero, contracts.ErrNotFound
	}
	return rows[0], nil
}

func (r *Repository[T]) FindAll(ctx context.Context) ([]T, error) {
	return r.queryRows(ctx, nil)
}

func (r *Repository[T]) queryRows(ctx context.Context, keyValues []any) ([]T, error) {
	query, args, err := buildSelect(r.metadata, r.dialect, keyValues)
	if err != nil {
		return nil, err
	}
	return r.scanRows(ctx, query, args)
}
