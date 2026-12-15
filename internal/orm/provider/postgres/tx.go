package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type transactionContextKey struct{}

func (c *Client) InTx(ctx context.Context, fn func(context.Context) error) error {
	if err := validateTransaction(c, fn); err != nil {
		return err
	}
	if parent := transactionFromContext(ctx); parent != nil {
		return runNestedTransaction(ctx, parent, fn)
	}
	return runPoolTransaction(ctx, c, fn)
}

func validateTransaction(client *Client, fn func(context.Context) error) error {
	if err := client.validate(); err != nil {
		return err
	}
	if fn == nil {
		return contracts.ErrNilTransactionFunc
	}
	return nil
}

func runPoolTransaction(ctx context.Context, client *Client, fn func(context.Context) error) error {
	transaction, err := client.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres transaction begin failed: %w", err)
	}
	return runTransaction(ctx, transaction, fn)
}

func runNestedTransaction(ctx context.Context, parent pgx.Tx, fn func(context.Context) error) error {
	transaction, err := parent.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres savepoint begin failed: %w", err)
	}
	return runTransaction(ctx, transaction, fn)
}

func runTransaction(ctx context.Context, transaction pgx.Tx, fn func(context.Context) error) (err error) {
	committed := false
	defer rollbackUnlessCommitted(ctx, transaction, &committed, &err)
	txCtx := context.WithValue(ctx, transactionContextKey{}, transaction)
	if err = fn(txCtx); err != nil {
		return err
	}
	if err = transaction.Commit(ctx); err != nil {
		return fmt.Errorf("postgres transaction commit failed: %w", err)
	}
	committed = true
	return nil
}

func rollbackUnlessCommitted(ctx context.Context, transaction pgx.Tx, committed *bool, result *error) {
	if *committed {
		return
	}
	rollbackErr := transaction.Rollback(context.WithoutCancel(ctx))
	appendRollbackError(result, rollbackErr)
}

func appendRollbackError(result *error, rollbackErr error) {
	if rollbackErr == nil {
		return
	}
	if errors.Is(rollbackErr, pgx.ErrTxClosed) {
		return
	}
	*result = errors.Join(*result, fmt.Errorf("postgres transaction rollback failed: %w", rollbackErr))
}

func transactionFromContext(ctx context.Context) pgx.Tx {
	transaction, ok := ctx.Value(transactionContextKey{}).(pgx.Tx)
	if !ok {
		return nil
	}
	return transaction
}

func queryTarget(ctx context.Context, fallback queryExecutor) queryExecutor {
	transaction := transactionFromContext(ctx)
	if transaction == nil {
		return fallback
	}
	return transaction
}
