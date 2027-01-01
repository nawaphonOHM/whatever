// This is the text that must appear at the top of source files.

package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// transactionContextKey identifies the transaction stored in a callback context.
	transactionContextKey struct{}
)

// InTx runs fn in a transaction, using a savepoint when the context already contains one.
func (client *Client) InTx(ctx context.Context, fn func(context.Context) error) error {
	err := validateTransaction(client, fn)
	if err != nil {
		return err
	}

	if parent := transactionFromContext(ctx); parent != nil {
		return runNestedTransaction(ctx, parent, fn)
	}

	return runPoolTransaction(ctx, client, fn)
}

// validateTransaction checks the client and callback before starting a transaction.
func validateTransaction(client *Client, fn func(context.Context) error) error {
	err := client.validate()
	if err != nil {
		return err
	}

	if fn == nil {
		return contracts.ErrNilTransactionFunc
	}

	return nil
}

// runPoolTransaction begins a pool transaction and transfers its lifecycle to runTransaction.
func runPoolTransaction(ctx context.Context, client *Client, fn func(context.Context) error) error {
	transaction, err := client.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres transaction begin failed: %w", err)
	}

	return runTransaction(ctx, transaction, fn)
}

// runNestedTransaction begins a savepoint and transfers its lifecycle to runTransaction.
func runNestedTransaction(ctx context.Context, parent pgx.Tx, fn func(context.Context) error) error {
	transaction, err := parent.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres savepoint begin failed: %w", err)
	}

	return runTransaction(ctx, transaction, fn)
}

// runTransaction supplies the transaction to fn, commits on success, and otherwise rolls back.
func runTransaction(ctx context.Context, transaction pgx.Tx, fn func(context.Context) error) (err error) {
	committed := false
	defer rollbackUnlessCommitted(ctx, transaction, &committed, &err)

	txCtx := context.WithValue(ctx, transactionContextKey{}, transaction)
	err = fn(txCtx)
	if err != nil {
		return err
	}

	err = transaction.Commit(ctx)
	if err != nil {
		return fmt.Errorf("postgres transaction commit failed: %w", err)
	}

	committed = true

	return nil
}

// rollbackUnlessCommitted rolls back with an uncancelled context when commit did not succeed.
func rollbackUnlessCommitted(ctx context.Context, transaction pgx.Tx, committed *bool, result *error) {
	if *committed {
		return
	}

	rollbackErr := transaction.Rollback(context.WithoutCancel(ctx))
	appendRollbackError(result, rollbackErr)
}

// appendRollbackError joins a rollback failure to the result unless the transaction was already closed.
func appendRollbackError(result *error, rollbackErr error) {
	if rollbackErr == nil {
		return
	}

	if errors.Is(rollbackErr, pgx.ErrTxClosed) {
		return
	}

	*result = errors.Join(*result, fmt.Errorf("postgres transaction rollback failed: %w", rollbackErr))
}

// transactionFromContext returns the active transaction, if present.
func transactionFromContext(ctx context.Context) pgx.Tx {
	transaction, ok := ctx.Value(transactionContextKey{}).(pgx.Tx)
	if !ok {
		return nil
	}

	return transaction
}

// queryTarget selects the context transaction or the fallback executor.
func queryTarget(ctx context.Context, fallback queryExecutor) queryExecutor {
	transaction := transactionFromContext(ctx)
	if transaction == nil {
		return fallback
	}

	return transaction
}
