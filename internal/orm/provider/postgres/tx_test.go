package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	// testTransaction records transaction lifecycle calls and can return configured errors.
	testTransaction struct {
		pgx.Tx
		child               pgx.Tx
		beginErr            error
		commitErr           error
		rollbackErr         error
		rollbackCtxErr      error
		rollbackHasDeadline bool
		rollbackCtxValue    any
		begins              int
		commits             int
		rollbacks           int
	}
	// testContextKey distinguishes the context value used in rollback tests.
	testContextKey struct{}
)

var (
	// ErrTxCallbackFailed simulates a transaction callback failure.
	ErrTxCallbackFailed = errors.New("callback failed")
	// ErrTxRollbackFailed simulates a transaction rollback failure.
	ErrTxRollbackFailed = errors.New("rollback failed")
	// ErrTxCommitFailed simulates a transaction commit failure.
	ErrTxCommitFailed = errors.New("commit failed")
	// ErrTxNestedCallbackFailed simulates a nested transaction callback failure.
	ErrTxNestedCallbackFailed = errors.New("nested callback failed")
	// ErrTxBeginFailed simulates a savepoint creation failure.
	ErrTxBeginFailed = errors.New("savepoint begin failed")
)

// Begin records a savepoint attempt and returns the configured child and error.
func (tx *testTransaction) Begin(context.Context) (pgx.Tx, error) {
	tx.begins++
	return tx.child, tx.beginErr
}

// Commit records a commit attempt and returns the configured error.
func (tx *testTransaction) Commit(context.Context) error {
	tx.commits++
	return tx.commitErr
}

// Rollback records the context and rollback attempt and returns the configured error.
func (tx *testTransaction) Rollback(ctx context.Context) error {
	tx.rollbacks++

	tx.rollbackCtxErr = ctx.Err()
	_, tx.rollbackHasDeadline = ctx.Deadline()
	tx.rollbackCtxValue = ctx.Value(testContextKey{})

	return tx.rollbackErr
}

func TestRunTransactionCommitsAndProvidesTransactionContext(t *testing.T) {
	tx := &testTransaction{}
	ctx := t.Context()
	err := runTransaction(ctx, tx, func(txCtx context.Context) error {
		require.Same(t, tx, transactionFromContext(txCtx))
		require.Same(t, tx, queryTarget(txCtx, nil))

		return nil
	})
	require.NoError(t, err)
	require.Equal(t, 1, tx.commits)
	require.Zero(t, tx.rollbacks)
	require.Nil(t, transactionFromContext(ctx))
}

func TestRunTransactionRollsBackOnCallbackError(t *testing.T) {
	callbackErr := ErrTxCallbackFailed
	rollbackErr := ErrTxRollbackFailed
	tx := &testTransaction{rollbackErr: rollbackErr}
	err := runTransaction(t.Context(), tx, func(context.Context) error { return callbackErr })
	require.ErrorIs(t, err, callbackErr)
	require.ErrorIs(t, err, rollbackErr)
	require.Zero(t, tx.commits)
	require.Equal(t, 1, tx.rollbacks)
}

func TestRunTransactionRollsBackOnCommitError(t *testing.T) {
	commitErr := ErrTxCommitFailed
	tx := &testTransaction{commitErr: commitErr, rollbackErr: pgx.ErrTxClosed}
	err := runTransaction(t.Context(), tx, func(context.Context) error { return nil })
	require.ErrorIs(t, err, commitErr)
	require.NotErrorIs(t, err, pgx.ErrTxClosed)
	require.Equal(t, 1, tx.commits)
	require.Equal(t, 1, tx.rollbacks)
}

func TestRunTransactionReturnsCommitAndRollbackErrors(t *testing.T) {
	commitErr := ErrTxCommitFailed
	rollbackErr := ErrTxRollbackFailed
	tx := &testTransaction{commitErr: commitErr, rollbackErr: rollbackErr}
	err := runTransaction(t.Context(), tx, func(context.Context) error { return nil })
	require.ErrorIs(t, err, commitErr)
	require.ErrorIs(t, err, rollbackErr)
	require.Equal(t, 1, tx.commits)
	require.Equal(t, 1, tx.rollbacks)
}

func TestRunTransactionRollsBackOnPanic(t *testing.T) {
	tx := &testTransaction{}
	require.PanicsWithValue(t, "callback panic", func() {
		err := runTransaction(t.Context(), tx, func(context.Context) error { panic("callback panic") })
		assert.NoError(t, err)
	})
	require.Zero(t, tx.commits)
	require.Equal(t, 1, tx.rollbacks)
}

func TestRunTransactionRollsBackWithoutCancellation(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.WithValue(t.Context(), testContextKey{}, "value"), time.Now())
	defer cancel()

	tx := &testTransaction{}
	err := runTransaction(ctx, tx, func(context.Context) error { return ctx.Err() })
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.Equal(t, 1, tx.rollbacks)
	require.NoError(t, tx.rollbackCtxErr)
	require.False(t, tx.rollbackHasDeadline)
	require.Equal(t, "value", tx.rollbackCtxValue)
}

func TestNestedTransactionOwnsOnlySavepoint(t *testing.T) {
	child := &testTransaction{}
	parent := &testTransaction{child: child}
	callbackErr := ErrTxNestedCallbackFailed
	ctx := context.WithValue(t.Context(), transactionContextKey{}, parent)
	err := runNestedTransaction(ctx, parent, func(txCtx context.Context) error {
		require.Same(t, child, transactionFromContext(txCtx))

		return callbackErr
	})
	require.ErrorIs(t, err, callbackErr)
	require.Equal(t, 1, parent.begins)
	require.Zero(t, parent.commits)
	require.Zero(t, parent.rollbacks)
	require.Zero(t, child.commits)
	require.Equal(t, 1, child.rollbacks)
	require.Same(t, parent, transactionFromContext(ctx))
}

func TestNestedTransactionCommitAndBeginFailure(t *testing.T) {
	child := &testTransaction{}
	parent := &testTransaction{child: child}
	err := runNestedTransaction(t.Context(), parent, func(context.Context) error { return nil })
	require.NoError(t, err)
	require.Equal(t, 1, child.commits)
	require.Zero(t, child.rollbacks)
	require.Zero(t, parent.commits)
	require.Zero(t, parent.rollbacks)

	beginErr := ErrTxBeginFailed

	parent.beginErr = beginErr
	err = runNestedTransaction(t.Context(), parent, func(context.Context) error {
		t.Fatal("callback must not run when begin fails")

		return nil
	})
	require.ErrorIs(t, err, beginErr)
	require.Zero(t, parent.rollbacks)
	require.Equal(t, 1, child.commits)
	require.Zero(t, child.rollbacks)
}
