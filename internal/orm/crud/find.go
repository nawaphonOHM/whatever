package crud

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func (r *Repository[T]) FindByPK(ctx context.Context, key any) (T, error) {
	var zero T
	keyValue := key
	rows, err := r.queryRows(ctx, &keyValue)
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

func (r *Repository[T]) queryRows(ctx context.Context, key *any) ([]T, error) {
	query, args, err := buildSelect(r.metadata, r.dialect, key)
	if err != nil {
		return nil, err
	}
	return r.scanRows(ctx, query, args)
}
