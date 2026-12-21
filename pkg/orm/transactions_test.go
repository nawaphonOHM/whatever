package orm

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type testTransactor struct{ calls int }

func (t *testTransactor) InTx(ctx context.Context, fn func(context.Context) error) error {
	t.calls++
	return fn(ctx)
}

func TestWithTransactionRejectsNilTransactor(t *testing.T) {
	err := WithTransaction(context.Background(), nil, func(context.Context) error { return nil })
	require.ErrorIs(t, err, ErrNilTransactor)
}

func TestWithTransactionRejectsTypedNilTransactor(t *testing.T) {
	var transactor *testTransactor
	err := WithTransaction(context.Background(), transactor, func(context.Context) error { return nil })
	require.ErrorIs(t, err, ErrNilTransactor)
}

func TestWithTransactionRejectsNilCallback(t *testing.T) {
	err := WithTransaction(context.Background(), &testTransactor{}, nil)
	require.ErrorIs(t, err, ErrNilTransactionFunc)
}

func TestWithTransactionRunsCallback(t *testing.T) {
	transactor := &testTransactor{}
	called := false
	err := WithTransaction(context.Background(), transactor, func(context.Context) error {
		called = true
		return nil
	})
	require.NoError(t, err)
	require.Equal(t, 1, transactor.calls)
	require.True(t, called)
}

func TestNewRepositoryRejectsInvalidBatchSizeEnvironment(t *testing.T) {
	t.Setenv("OHM9996_ORM_READ_BATCH_SIZE", "invalid")
	var metadata *Metadata[*ddlFacadeRecord]
	_, err := NewRepository[*ddlFacadeRecord](&Client{}, metadata)
	require.ErrorIs(t, err, ErrInvalidReadBatchSize)
}
