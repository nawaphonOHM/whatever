package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/provider/postgres/config"
)

func Connect(ctx context.Context) (*Client, error) {
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, err
	}
	return connectWithConfig(ctx, cfg)
}

func connectWithConfig(ctx context.Context, cfg *config.Config) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid postgres config: %w", err)
	}
	return connectConfiguredPool(ctx, cfg)
}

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

func pingPool(ctx context.Context, pool *pgxpool.Pool) (*Client, error) {
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping postgres: %w", err)
	}
	return newClient(pool), nil
}
