// This is the text that must appear at the top of source files.

package crud

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// FindAllInBatches reads all records and passes each batch to handler.
func (repo *Repository[T]) FindAllInBatches(ctx context.Context, handler func([]T) error) error {
	query, args, err := buildSelect(repo.metadata, repo.dialect, nil)
	if err != nil {
		return err
	}

	return repo.queryInBatches(ctx, query, args, handler)
}

// RunQueryInBatches executes a registered query and passes each batch to handler.
func (repo *Repository[T]) RunQueryInBatches(
	ctx context.Context, name contracts.SqlFunctionName, handler func([]T) error, params ...any,
) error {

	query, err := repo.queryFunction(name)
	if err != nil {
		return err
	}

	builder, err := selectBuilder(repo.metadata, repo.dialect)
	if err != nil {
		return err
	}

	sql, args := query(builder, params...)

	return repo.queryInBatches(ctx, sql, args, handler)
}

// queryInBatches scans results into batches flushed at an estimated byte threshold, then delivers the final batch.
func (repo *Repository[T]) queryInBatches(
	ctx context.Context, query string, args []any, handler func([]T) error,
) error {

	if handler == nil {
		return contracts.ErrNilBatchHandler
	}

	collector := newBatchCollector(repo.readBatchBytes, handler)

	queryErr := repo.executor.Query(ctx, query, args, func(row contracts.Row) error {
		return repo.appendBatchRecord(collector, row)
	})
	if queryErr != nil {
		return queryErr
	}

	return collector.Flush()
}

// appendBatchRecord scans a row and adds the resulting record to the collector.
func (repo *Repository[T]) appendBatchRecord(collector *batchCollector[T], row contracts.Row) error {
	record, err := repo.scanRecord(row)
	if err != nil {
		return err
	}

	return collector.Add(record)
}
