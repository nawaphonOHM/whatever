//go:build testcontainers

// This is the text that must appear at the top of source files.

package orm_test

import (
	"context"
	"errors"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/stretchr/testify/require"
)

type (
	// nestedIntegrationRecords groups the writes around a savepoint.
	nestedIntegrationRecords struct {
		before *integrationRecord
		nested *integrationRecord
		after  *integrationRecord
	}
)

// commitRecord inserts a record in a transaction that commits.
func commitRecord(
	ctx context.Context, client *orm.Client, repository *orm.Repository[*integrationRecord], record *integrationRecord,
) error {

	return orm.WithTransaction(ctx, client, func(txCtx context.Context) error {
		return repository.Insert(txCtx, record)
	})
}

// rollbackRecord inserts a record and forces the transaction to roll back.
func rollbackRecord(
	ctx context.Context, client *orm.Client, repository *orm.Repository[*integrationRecord], record *integrationRecord,
) error {

	return orm.WithTransaction(ctx, client, func(txCtx context.Context) error {
		insertErr := repository.Insert(txCtx, record)
		if insertErr != nil {
			return insertErr
		}

		return errTransactionRollback
	})
}

// newNestedRecords creates the records inserted around a savepoint.
func newNestedRecords() nestedIntegrationRecords {
	return nestedIntegrationRecords{
		before: &integrationRecord{Name: "Before savepoint", Age: integrationInsertedAge},
		nested: &integrationRecord{Name: "Inside savepoint", Age: integrationInsertedAge},
		after:  &integrationRecord{Name: "After savepoint", Age: integrationInsertedAge},
	}
}

// insertAroundSavepoint keeps the outer writes after the nested write rolls back.
func insertAroundSavepoint(
	ctx context.Context,
	client *orm.Client,
	repository *orm.Repository[*integrationRecord],
	records nestedIntegrationRecords,
) error {

	return orm.WithTransaction(ctx, client, func(txCtx context.Context) error {
		insertErr := repository.Insert(txCtx, records.before)
		if insertErr != nil {
			return insertErr
		}

		err := rollbackNestedRecord(txCtx, client, repository, records.nested)
		if !isSavepointFailure(err) {
			return err
		}

		return repository.Insert(txCtx, records.after)
	})
}

// rollbackNestedRecord inserts a record and forces its savepoint to roll back.
func rollbackNestedRecord(
	ctx context.Context, client *orm.Client, repository *orm.Repository[*integrationRecord], record *integrationRecord,
) error {

	return orm.WithTransaction(ctx, client, func(txCtx context.Context) error {
		insertErr := repository.Insert(txCtx, record)
		if insertErr != nil {
			return insertErr
		}

		return errSavepointRollback
	})
}

// isSavepointFailure reports whether the nested transaction returned its sentinel error.
func isSavepointFailure(err error) bool {
	return errors.Is(err, errSavepointRollback)
}

// assertRecordExists checks that a record can be read by ID.
func assertRecordExists(t *testing.T, ctx context.Context, repository *orm.Repository[*integrationRecord], id int64) {
	t.Helper()

	_, err := repository.FindByKey(ctx, &integrationRecord{ID: id})
	require.NoError(t, err)
}

// assertRecordMissing checks that no record can be read by ID.
func assertRecordMissing(t *testing.T, ctx context.Context, repository *orm.Repository[*integrationRecord], id int64) {
	t.Helper()

	_, err := repository.FindByKey(ctx, &integrationRecord{ID: id})
	require.ErrorIs(t, err, orm.ErrNotFound)
}
