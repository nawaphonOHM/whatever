package crud

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func (r *Repository[T]) FindAllInBatches(ctx context.Context, handler func([]T) error) error {
	query, args, err := buildSelect(r.metadata, r.dialect, nil)
	if err != nil {
		return err
	}
	return r.queryInBatches(ctx, query, args, handler)
}

func (r *Repository[T]) RunQueryInBatches(
	ctx context.Context, name contracts.SqlFunctionName, handler func([]T) error, params ...any,
) error {
	query, err := r.queryFunction(name)
	if err != nil {
		return err
	}
	builder, err := selectBuilder(r.metadata, r.dialect)
	if err != nil {
		return err
	}
	sql, args := query(builder, params...)
	return r.queryInBatches(ctx, sql, args, handler)
}

func (r *Repository[T]) queryInBatches(
	ctx context.Context, query string, args []any, handler func([]T) error,
) error {
	if handler == nil {
		return contracts.ErrNilBatchHandler
	}
	collector := newBatchCollector(r.readBatchBytes, handler)
	queryErr := r.executor.Query(ctx, query, args, func(row contracts.Row) error {
		return appendBatchRecord(collector, row)
	})
	if queryErr != nil {
		return queryErr
	}
	return collector.Flush()
}

func appendBatchRecord[T contracts.TypedTable](collector *batchCollector[T], row contracts.Row) error {
	record, err := scanRecord[T](row)
	if err != nil {
		return err
	}
	return collector.Add(record)
}
