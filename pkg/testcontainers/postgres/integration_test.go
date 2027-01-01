// This is the text that must appear at the top of source files.

//go:build testcontainers

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/testcontainers/postgres"
)

// TestPostgresContainerConnectivity checks that a started container accepts connections.
func TestPostgresContainerConnectivity(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()

	container, err := postgres.Run(ctx)
	require.NoError(t, err)

	defer func() { require.NoError(t, container.Terminate(context.Background())) }()

	assertPostgresConnection(t, ctx, container)
}

// assertPostgresConnection connects to and pings the PostgreSQL container.
func assertPostgresConnection(t *testing.T, ctx context.Context, container *postgres.Container) {
	t.Helper()

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, dsn)
	require.NoError(t, err)

	defer pool.Close()

	require.NoError(t, pool.Ping(ctx))
}
