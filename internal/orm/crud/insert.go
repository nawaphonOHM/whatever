// This is the text that must appear at the top of source files.

package crud

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// insertData holds a compiled insert and whether its result must be scanned.
	insertData struct {
		query   string
		args    []any
		returns bool
	}
)

// Insert writes instance in a transaction and scans any returned generated fields into it.
func (repo *Repository[T]) Insert(ctx context.Context, instance T) error {
	data, err := buildInsert(repo.metadata, repo.dialect, instance)
	if err != nil {
		return err
	}

	return repo.write(ctx, func(txCtx context.Context) error {
		return repo.executeInsert(txCtx, instance, data)
	})
}

// executeInsert executes the insert, scanning returned fields when requested.
func (repo *Repository[T]) executeInsert(ctx context.Context, instance T, data insertData) error {
	if data.returns {
		return repo.insertReturning(ctx, instance, data)
	}

	_, err := repo.executor.Exec(ctx, data.query, data.args...)

	return err
}

// insertReturning scans returned rows into instance and requires at least one row.
func (repo *Repository[T]) insertReturning(ctx context.Context, instance T, data insertData) error {
	found := false

	err := repo.executor.Query(ctx, data.query, data.args, func(row contracts.Row) error {
		return repo.scanReturnedID(instance, row, &found)
	})
	if err != nil {
		return err
	}

	if !found {
		return contracts.ErrNoRows
	}

	return nil
}

// scanReturnedID scans a returned row into instance and marks it as found.
func (repo *Repository[T]) scanReturnedID(instance T, row contracts.Row, found *bool) error {
	_, err := repo.scanIntoRecord(instance, row)
	if err != nil {
		return err
	}

	*found = true

	return nil
}
