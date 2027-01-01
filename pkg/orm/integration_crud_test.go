//go:build testcontainers

// This is the text that must appear at the top of source files.

package orm_test

import (
	"context"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/stretchr/testify/require"
)

func TestPostgresCRUDRoundTrip(t *testing.T) {
	ctx, client := startIntegrationClient(t)
	repository := newIntegrationRepository(t, client)
	require.NoError(t, repository.CreateSchema(ctx))

	record := &integrationRecord{Name: "Ada Lovelace", Age: integrationInitialAge}
	require.NoError(t, repository.Insert(ctx, record))
	require.NotZero(t, record.ID)
	assertUpdatedRecord(t, ctx, repository, record)
	assertDeletedRecord(t, ctx, repository, record.ID)
}

// assertUpdatedRecord updates a record and checks both keyed and full reads.
func assertUpdatedRecord(
	t *testing.T, ctx context.Context, repository *orm.Repository[*integrationRecord], record *integrationRecord,
) {

	t.Helper()

	record.Age = integrationUpdatedAge
	require.NoError(t, repository.Update(ctx, record))

	found, err := repository.FindByKey(ctx, &integrationRecord{ID: record.ID})
	require.NoError(t, err)
	require.Equal(t, integrationUpdatedAge, found.Age)

	all, err := repository.FindAll(ctx)
	require.NoError(t, err)
	require.Len(t, all, 1)
}

// assertDeletedRecord checks that deleting the key removes its record.
func assertDeletedRecord(t *testing.T, ctx context.Context, repository *orm.Repository[*integrationRecord], id int64) {
	t.Helper()

	count, err := repository.DeleteByKey(ctx, &integrationRecord{ID: id})
	require.NoError(t, err)
	require.Equal(t, int64(1), count)

	_, err = repository.FindByKey(ctx, &integrationRecord{ID: id})
	require.ErrorIs(t, err, orm.ErrNotFound)
}
