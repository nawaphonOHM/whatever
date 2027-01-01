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

var (
	// errTransactionRollback forces the outer transaction to roll back.
	errTransactionRollback = errors.New("rollback transaction")
	// errSavepointRollback forces the nested transaction to roll back.
	errSavepointRollback = errors.New("rollback savepoint")
)

func TestPostgresTransactionCommitsAndRollsBack(t *testing.T) {
	ctx, client, repository := newTransactionRepository(t)
	committed := &integrationRecord{Name: "Committed", Age: integrationInsertedAge}
	require.NoError(t, commitRecord(ctx, client, repository, committed))
	require.NotZero(t, committed.ID)

	rolledBack := &integrationRecord{Name: "Rolled back", Age: integrationInsertedAge}
	err := rollbackRecord(ctx, client, repository, rolledBack)
	require.ErrorIs(t, err, errTransactionRollback)
	assertRecordMissing(t, ctx, repository, rolledBack.ID)
	assertRecordExists(t, ctx, repository, committed.ID)
}

func TestPostgresNestedTransactionUsesSavepoint(t *testing.T) {
	ctx, client, repository := newTransactionRepository(t)
	records := newNestedRecords()
	err := insertAroundSavepoint(ctx, client, repository, records)
	require.NoError(t, err)
	assertRecordExists(t, ctx, repository, records.before.ID)
	assertRecordMissing(t, ctx, repository, records.nested.ID)
	assertRecordExists(t, ctx, repository, records.after.ID)
}

// newTransactionRepository starts a client and creates the transaction test table.
func newTransactionRepository(t *testing.T) (context.Context, *orm.Client, *orm.Repository[*integrationRecord]) {
	t.Helper()

	ctx, client := startIntegrationClient(t)
	repository := newIntegrationRepository(t, client)
	require.NoError(t, repository.CreateSchema(ctx))

	return ctx, client, repository
}
