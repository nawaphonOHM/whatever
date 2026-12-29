//go:build testcontainers

package orm_test

import (
	"context"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/stretchr/testify/require"
)

func TestPostgresReadBatchesUseMemorySizeFromEnvironment(t *testing.T) {
	t.Setenv("OHM9996_ORM_READ_BATCH_SIZE", "1B")
	ctx, client := startIntegrationClient(t)
	repository := newIntegrationRepository(t, client)
	require.NoError(t, repository.CreateSchema(ctx))
	insertBatchRecords(t, ctx, repository)
	batches, err := readAllBatches(ctx, repository)
	require.NoError(t, err)
	require.Len(t, batches, integrationBatchRecordCount)
	assertSingleRecordBatches(t, batches)
	assertNamedQueryBatches(t, ctx, repository)
}

func readAllBatches(
	ctx context.Context, repository *orm.Repository[*integrationRecord],
) ([][]*integrationRecord, error) {
	var batches [][]*integrationRecord
	err := repository.FindAllInBatches(ctx, func(batch []*integrationRecord) error {
		batches = append(batches, batch)
		return nil
	})
	return batches, err
}

func insertBatchRecords(t *testing.T, ctx context.Context, repository *orm.Repository[*integrationRecord]) {
	t.Helper()
	for range integrationBatchRecordCount {
		record := &integrationRecord{Name: "Batch record", Age: integrationInitialAge}
		require.NoError(t, repository.Insert(ctx, record))
	}
}

func assertSingleRecordBatches(t *testing.T, batches [][]*integrationRecord) {
	t.Helper()
	for _, batch := range batches {
		require.Len(t, batch, 1)
	}
}

func assertNamedQueryBatches(t *testing.T, ctx context.Context, repository *orm.Repository[*integrationRecord]) {
	t.Helper()
	var batches [][]*integrationRecord
	err := repository.RunQueryInBatches(ctx, "byAge", func(batch []*integrationRecord) error {
		batches = append(batches, batch)
		return nil
	}, integrationInitialAge)
	require.NoError(t, err)
	require.Len(t, batches, integrationBatchRecordCount)
	assertSingleRecordBatches(t, batches)
}
