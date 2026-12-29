package crud

import (
	"context"
	"errors"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

const (
	emptyReadBatchLimit = 100
	largeReadBatchLimit = 1024
	queryBatchAge       = 20
	firstBatchAge       = 20
	secondBatchAge      = 21
)

func TestFindAllInBatchesSplitsOversizedRows(t *testing.T) {
	executor := batchExecutor()
	repository := testRepositoryWithBatchSize(t, executor, 1)
	var batches [][]*testRecord
	err := repository.FindAllInBatches(context.Background(), func(batch []*testRecord) error {
		batches = append(batches, batch)
		return nil
	})
	require.NoError(t, err)
	require.Len(t, batches, 2)
	require.Len(t, batches[0], 1)
	require.Len(t, batches[1], 1)
	require.Equal(t, []bool{false}, executor.queryInTx)
}

func TestFindAllInBatchesHandlesEmptyResultsAndNilHandler(t *testing.T) {
	repository := testRepositoryWithBatchSize(t, &fakeExecutor{}, emptyReadBatchLimit)
	require.ErrorIs(t, repository.FindAllInBatches(context.Background(), nil), contracts.ErrNilBatchHandler)
	called := false
	err := repository.FindAllInBatches(context.Background(), func([]*testRecord) error {
		called = true
		return nil
	})
	require.NoError(t, err)
	require.False(t, called)
}

func TestRunQueryInBatchesCollectsRowsBelowMemoryLimit(t *testing.T) {
	executor := batchExecutor()
	metadata, err := namedMetadata()
	require.NoError(t, err)
	repository, err := NewRepositoryWithReadBatchSize(executor, testDialect{}, metadata, largeReadBatchLimit)
	require.NoError(t, err)
	var batches [][]*testRecord
	err = repository.RunQueryInBatches(context.Background(), "byAge", func(batch []*testRecord) error {
		batches = append(batches, batch)
		return nil
	}, queryBatchAge)
	require.NoError(t, err)
	assertOneBatch(t, batches)
	require.Equal(t, []any{queryBatchAge}, executor.queryArgs)
}

func assertOneBatch(t *testing.T, batches [][]*testRecord) {
	t.Helper()
	require.Len(t, batches, 1)
	require.Len(t, batches[0], 2)
}

func TestFindAllInBatchesStopsOnHandlerError(t *testing.T) {
	want := errors.New("handler failed")
	executor := batchExecutor()
	repository := testRepositoryWithBatchSize(t, executor, 1)
	calls := 0
	err := repository.FindAllInBatches(context.Background(), func([]*testRecord) error {
		calls++
		return want
	})
	require.ErrorIs(t, err, want)
	require.Equal(t, 1, calls)
}

func TestRunQueryInBatchesRejectsUnknownName(t *testing.T) {
	executor := &fakeExecutor{}
	repository := namedRepository(t, executor)
	err := repository.RunQueryInBatches(context.Background(), "missing", func([]*testRecord) error { return nil })
	require.ErrorIs(t, err, contracts.ErrUnknownFunction)
}

func batchExecutor() *fakeExecutor {
	return &fakeExecutor{rows: []fakeRow{
		{columns: []string{"id", "name", "age"}, values: []any{1, "Ada", firstBatchAge}},
		{columns: []string{"id", "name", "age"}, values: []any{2, "Lin", secondBatchAge}},
	}}
}
