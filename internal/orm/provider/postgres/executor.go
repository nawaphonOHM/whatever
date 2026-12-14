package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/contracts"
)

func (c *Client) Exec(ctx context.Context, query string, args ...any) (int64, error) {
	if err := c.validate(); err != nil {
		return 0, err
	}
	return execute(ctx, c.pool, query, args...)
}

func execute(ctx context.Context, pool *pgxpool.Pool, query string, args ...any) (int64, error) {
	result, err := pool.Exec(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("postgres exec failed: %w", err)
	}
	return result.RowsAffected(), nil
}

func (c *Client) Query(ctx context.Context, query string, args []any, each func(contracts.Row) error) error {
	if err := c.validate(); err != nil {
		return err
	}
	if each == nil {
		return contracts.ErrInvalidInstance
	}
	return (postgresQuery{pool: c.pool}).queryRows(ctx, query, args, each)
}

type postgresQuery struct {
	pool *pgxpool.Pool
}

func (q postgresQuery) queryRows(
	ctx context.Context, query string, args []any, each func(contracts.Row) error,
) error {
	rows, err := q.pool.Query(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("postgres query failed: %w", err)
	}
	defer rows.Close()
	return visitRows(rows, each)
}

func (c *Client) validate() error {
	if c == nil || c.pool == nil {
		return ErrNilClient
	}
	return nil
}

func visitRows(rows pgx.Rows, each func(contracts.Row) error) error {
	for rows.Next() {
		if err := each(newRow(rows)); err != nil {
			return err
		}
	}
	return rows.Err()
}
