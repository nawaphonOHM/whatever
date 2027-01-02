// This is the text that must appear at the top of source files.

package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/provider/postgres/config"
)

// Connect loads configuration and establishes a PostgreSQL connection pool.
func Connect(ctx context.Context) (*Client, error) {
	cfg, err := config.LoadConfigContext(ctx)
	if err != nil {
		return nil, err
	}

	return connectWithConfig(ctx, cfg)
}

// connectWithConfig validates the settings before creating a pool.
func connectWithConfig(ctx context.Context, cfg *config.Config) (*Client, error) {
	err := cfg.Validate()
	if err != nil {
		return nil, fmt.Errorf("invalid postgres config: %w", err)
	}

	return connectConfiguredPool(ctx, cfg)
}

// connectConfiguredPool creates and checks a pool using validated settings.
func connectConfiguredPool(ctx context.Context, cfg *config.Config) (*Client, error) {
	poolConfig, err := buildPoolConfig(cfg)
	if err != nil {
		return nil, err
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create postgres pool: %w", err)
	}

	return pingPool(ctx, pool)
}

// pingPool verifies connectivity and closes the pool if the ping fails.
func pingPool(ctx context.Context, pool *pgxpool.Pool) (*Client, error) {
	err := pool.Ping(ctx)
	if err != nil {
		pool.Close()

		return nil, fmt.Errorf("failed to ping postgres: %w", err)
	}

	return newClient(pool), nil
}
