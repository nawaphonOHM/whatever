// This is the text that must appear at the top of source files.

package orm

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type (
	// testTransactor records invocations while executing callbacks synchronously.
	testTransactor struct{ calls int }
)

// InTx records the transaction and invokes its callback.
func (t *testTransactor) InTx(ctx context.Context, fn func(context.Context) error) error {
	t.calls++
	return fn(ctx)
}

func TestWithTransactionRejectsNilTransactor(t *testing.T) {
	err := WithTransaction(t.Context(), nil, func(context.Context) error { return nil })
	require.ErrorIs(t, err, ErrNilTransactor)
}

func TestWithTransactionRejectsTypedNilTransactor(t *testing.T) {
	var transactor *testTransactor

	err := WithTransaction(t.Context(), transactor, func(context.Context) error { return nil })
	require.ErrorIs(t, err, ErrNilTransactor)
}

func TestWithTransactionRejectsNilCallback(t *testing.T) {
	err := WithTransaction(t.Context(), &testTransactor{}, nil)
	require.ErrorIs(t, err, ErrNilTransactionFunc)
}

func TestWithTransactionRunsCallback(t *testing.T) {
	transactor := &testTransactor{}
	called := false
	err := WithTransaction(t.Context(), transactor, func(context.Context) error {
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
