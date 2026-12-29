//go:build testcontainers

package orm_test

import (
	"context"
	"errors"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/stretchr/testify/require"
)

func commitRecord(
	ctx context.Context, client *orm.Client, repository *orm.Repository[*integrationRecord], record *integrationRecord,
) error {
	return orm.WithTransaction(ctx, client, func(txCtx context.Context) error {
		return repository.Insert(txCtx, record)
	})
}

func rollbackRecord(
	ctx context.Context, client *orm.Client, repository *orm.Repository[*integrationRecord], record *integrationRecord,
) error {
	return orm.WithTransaction(ctx, client, func(txCtx context.Context) error {
		if insertErr := repository.Insert(txCtx, record); insertErr != nil {
			return insertErr
		}
		return errTransactionRollback
	})
}

type nestedIntegrationRecords struct {
	before *integrationRecord
	nested *integrationRecord
	after  *integrationRecord
}

func newNestedRecords() nestedIntegrationRecords {
	return nestedIntegrationRecords{
		before: &integrationRecord{Name: "Before savepoint", Age: integrationInsertedAge},
		nested: &integrationRecord{Name: "Inside savepoint", Age: integrationInsertedAge},
		after:  &integrationRecord{Name: "After savepoint", Age: integrationInsertedAge},
	}
}

func insertAroundSavepoint(
	ctx context.Context,
	client *orm.Client,
	repository *orm.Repository[*integrationRecord],
	records nestedIntegrationRecords,
) error {
	return orm.WithTransaction(ctx, client, func(txCtx context.Context) error {
		if insertErr := repository.Insert(txCtx, records.before); insertErr != nil {
			return insertErr
		}
		if err := rollbackNestedRecord(txCtx, client, repository, records.nested); !isSavepointFailure(err) {
			return err
		}
		return repository.Insert(txCtx, records.after)
	})
}

func rollbackNestedRecord(
	ctx context.Context, client *orm.Client, repository *orm.Repository[*integrationRecord], record *integrationRecord,
) error {
	return orm.WithTransaction(ctx, client, func(txCtx context.Context) error {
		if insertErr := repository.Insert(txCtx, record); insertErr != nil {
			return insertErr
		}
		return errSavepointRollback
	})
}

func isSavepointFailure(err error) bool {
	return errors.Is(err, errSavepointRollback)
}

func assertRecordExists(t *testing.T, ctx context.Context, repository *orm.Repository[*integrationRecord], id int64) {
	t.Helper()
	_, err := repository.FindByKey(ctx, &integrationRecord{ID: id})
	require.NoError(t, err)
}

func assertRecordMissing(t *testing.T, ctx context.Context, repository *orm.Repository[*integrationRecord], id int64) {
	t.Helper()
	_, err := repository.FindByKey(ctx, &integrationRecord{ID: id})
	require.ErrorIs(t, err, orm.ErrNotFound)
}
