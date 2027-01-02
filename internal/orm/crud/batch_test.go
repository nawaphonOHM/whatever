package crud

import (
	"errors"
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
	"github.com/stretchr/testify/require"
)

const (
	// emptyReadBatchLimit is the byte limit used for the empty-result test.
	emptyReadBatchLimit = 100
	// largeReadBatchLimit keeps both fixture rows in one batch.
	largeReadBatchLimit = 1024
	// queryBatchAge is the age parameter for the named batch query.
	queryBatchAge = 20
	// firstBatchAge is the age of the first batch fixture row.
	firstBatchAge = 20
	// secondBatchAge is the age of the second batch fixture row.
	secondBatchAge = 21
)

var (
	// ErrBatchHandlerFailed simulates a failed batch handler.
	ErrBatchHandlerFailed = errors.New("handler failed")
)

func TestFindAllInBatchesSplitsOversizedRows(t *testing.T) {
	executor := batchExecutor()
	repository := testRepositoryWithBatchSize(t, executor, 1)

	var batches [][]*testRecord

	err := repository.FindAllInBatches(t.Context(), func(batch []*testRecord) error {
		batches = append(batches, batch)
		return nil
	})
	require.NoError(t, err)
	require.Len(t, batches, 2)
	require.Len(t, batches[0], 1)
	require.Len(t, batches[1], 1)
	require.Equal(t, &testRecord{ID: 1, Name: "Ada", Age: firstBatchAge}, batches[0][0])
	require.Equal(t, &testRecord{ID: 2, Name: "Lin", Age: secondBatchAge}, batches[1][0])
	require.Equal(t, []bool{false}, executor.queryInTx)
}

func TestFindAllInBatchesHandlesEmptyResultsAndNilHandler(t *testing.T) {
	repository := testRepositoryWithBatchSize(t, &fakeExecutor{}, emptyReadBatchLimit)
	require.ErrorIs(t, repository.FindAllInBatches(t.Context(), nil), contracts.ErrNilBatchHandler)

	called := false
	err := repository.FindAllInBatches(t.Context(), func([]*testRecord) error {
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

	err = repository.RunQueryInBatches(t.Context(), "byAge", func(batch []*testRecord) error {
		batches = append(batches, batch)
		return nil
	}, queryBatchAge)
	require.NoError(t, err)
	assertOneBatch(t, batches)
	require.Equal(t, []any{queryBatchAge}, executor.queryArgs)
}

func TestFindAllInBatchesStopsOnHandlerError(t *testing.T) {
	want := ErrBatchHandlerFailed
	executor := batchExecutor()
	repository := testRepositoryWithBatchSize(t, executor, 1)
	calls := 0
	err := repository.FindAllInBatches(t.Context(), func([]*testRecord) error {
		calls++
		return want
	})
	require.ErrorIs(t, err, want)
	require.Equal(t, 1, calls)
}

func TestRunQueryInBatchesRejectsUnknownName(t *testing.T) {
	executor := &fakeExecutor{}
	repository := namedRepository(t, executor)
	err := repository.RunQueryInBatches(t.Context(), "missing", func([]*testRecord) error { return nil })
	require.ErrorIs(t, err, contracts.ErrUnknownFunction)
}

// assertOneBatch checks that both fixture records were delivered together in order.
func assertOneBatch(t *testing.T, batches [][]*testRecord) {
	t.Helper()
	require.Len(t, batches, 1)
	require.Len(t, batches[0], 2)
	require.Equal(t, []*testRecord{
		{ID: 1, Name: "Ada", Age: firstBatchAge},
		{ID: 2, Name: "Lin", Age: secondBatchAge},
	}, batches[0])
}

// batchExecutor supplies the two rows used by the batch read tests.
func batchExecutor() *fakeExecutor {
	return &fakeExecutor{rows: []fakeRow{
		{columns: []string{"id", "name", "age"}, values: []any{1, "Ada", firstBatchAge}},
		{columns: []string{"id", "name", "age"}, values: []any{2, "Lin", secondBatchAge}},
	}}
}
