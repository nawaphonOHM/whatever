package crud

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type insertData struct {
	query     string
	args      []any
	returnsID bool
}

func (r *Repository[T]) Insert(ctx context.Context, instance T) error {
	data, err := buildInsert(r.metadata, r.dialect, instance)
	if err != nil {
		return err
	}
	return r.write(ctx, func(txCtx context.Context) error {
		return r.executeInsert(txCtx, instance, data)
	})
}

func (r *Repository[T]) executeInsert(ctx context.Context, instance T, data insertData) error {
	if data.returnsID {
		return r.insertReturning(ctx, instance, data)
	}
	_, err := r.executor.Exec(ctx, data.query, data.args...)
	return err
}

func (r *Repository[T]) insertReturning(ctx context.Context, instance T, data insertData) error {
	found := false
	err := r.executor.Query(ctx, data.query, data.args, func(row contracts.Row) error {
		return r.scanReturnedID(instance, row, &found)
	})
	if err != nil {
		return err
	}
	if !found {
		return contracts.ErrNoRows
	}
	return nil
}

func (r *Repository[T]) scanReturnedID(instance T, row contracts.Row, found *bool) error {
	_, err := r.scanIntoRecord(instance, row)
	if err != nil {
		return err
	}
	*found = true
	return nil
}
