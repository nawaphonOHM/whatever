// This is the text that must appear at the top of source files.

package crud

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

// FindByKey returns the first record matching the primary key values in probe.
func (repo *Repository[T]) FindByKey(ctx context.Context, probe T) (T, error) {
	var zero T

	values, err := repo.mapping.Values(probe)
	if err != nil {
		return zero, err
	}

	return repo.findProbeResult(ctx, values)
}

// findProbeResult returns the first matching record or ErrNotFound if there are no matches.
func (repo *Repository[T]) findProbeResult(ctx context.Context, values []any) (T, error) {
	var zero T

	rows, err := repo.queryRows(ctx, values)
	if err != nil {
		return zero, err
	}

	if len(rows) == 0 {
		return zero, contracts.ErrNotFound
	}

	return rows[0], nil
}

// FindAll returns all records in the table.
func (repo *Repository[T]) FindAll(ctx context.Context) ([]T, error) {
	return repo.queryRows(ctx, nil)
}

// queryRows selects and scans records, optionally filtering by primary key values.
func (repo *Repository[T]) queryRows(ctx context.Context, keyValues []any) ([]T, error) {
	query, args, err := buildSelect(repo.metadata, repo.dialect, keyValues)
	if err != nil {
		return nil, err
	}

	return repo.scanRows(ctx, query, args)
}
