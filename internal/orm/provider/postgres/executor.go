// This is the text that must appear at the top of source files.

package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

type (
	// queryExecutor is the pgx query surface shared by pools and transactions.
	queryExecutor interface {
		Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
		Query(context.Context, string, ...any) (pgx.Rows, error)
	}
	// postgresQuery executes and visits rows on a selected query target.
	postgresQuery struct {
		target queryExecutor
	}
)

// Exec executes a statement and returns the number of affected rows.
func (c *Client) Exec(ctx context.Context, query string, args ...any) (int64, error) {
	err := c.validate()
	if err != nil {
		return 0, err
	}

	return execute(ctx, queryTarget(ctx, c.pool), query, args...)
}

// Query invokes each for every row returned by the query.
func (client *Client) Query(ctx context.Context, query string, args []any, each func(contracts.Row) error) error {
	err := client.validate()
	if err != nil {
		return err
	}

	if each == nil {
		return contracts.ErrInvalidInstance
	}

	return (postgresQuery{target: queryTarget(ctx, client.pool)}).queryRows(ctx, query, args, each)
}

// execute runs a statement on the selected target and reports affected rows.
func execute(ctx context.Context, target queryExecutor, query string, args ...any) (int64, error) {
	result, err := target.Exec(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("postgres exec failed: %w", err)
	}

	return result.RowsAffected(), nil
}

// queryRows runs a query, visits its rows, and closes the result.
func (q postgresQuery) queryRows(
	ctx context.Context, query string, args []any, each func(contracts.Row) error,
) error {

	rows, err := q.target.Query(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("postgres query failed: %w", err)
	}
	defer rows.Close()

	return visitRows(rows, each)
}

// validate rejects an uninitialized client or connection pool.
func (c *Client) validate() error {
	if c == nil || c.pool == nil {
		return ErrNilClient
	}

	return nil
}

// visitRows passes each result to the callback and propagates iteration errors.
func visitRows(rows pgx.Rows, each func(contracts.Row) error) error {
	for rows.Next() {
		err := each(newRow(rows))
		if err != nil {
			return err
		}
	}

	return rows.Err()
}
