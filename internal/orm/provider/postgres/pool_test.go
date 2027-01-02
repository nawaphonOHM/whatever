// This is the text that must appear at the top of source files.

package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/provider/postgres/config"
	"github.com/stretchr/testify/require"
)

const (
	// testMaxConns is the maximum pool size used by the configuration test.
	testMaxConns int32 = 5
	// testMinConns is the minimum pool size used by the configuration test.
	testMinConns int32 = 2
	// testConnectTimeout is the connection timeout used by the configuration test.
	testConnectTimeout = 3 * time.Second
	// testIdleTimeout is the idle timeout used by the configuration test.
	testIdleTimeout = 2 * time.Minute
)

func TestBuildPoolConfigAppliesConfigValues(t *testing.T) {
	parsed, err := buildPoolConfig(poolTestConfig())
	require.NoError(t, err)
	assertPoolConfig(t, parsed)
}

func TestConnectMissingHostWithCanceledContext(t *testing.T) {
	t.Setenv("OHM9996_POSTGRES_HOST", "")

	previousExitFunc := config.SetExitFunc(func(int) {})
	t.Cleanup(func() { config.SetExitFunc(previousExitFunc) })

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	client, err := Connect(ctx)

	require.Nil(t, client)
	require.ErrorIs(t, err, config.ErrMissingHost)
}

// poolTestConfig supplies connection settings with non-default pool values.
func poolTestConfig() *config.Config {
	return &config.Config{
		Host: "localhost", Port: config.DefaultConfig().Port, SSLMode: "disable",
		Username: "orm user", Password: "p@ssword", Database: "test db",
		AppName: "orm-test", MaxConns: testMaxConns, MinConns: testMinConns,
		ConnectTimeout: testConnectTimeout, MaxConnIdleTime: testIdleTimeout,
	}
}

// assertPoolConfig checks that the pgx configuration retains the test settings.
func assertPoolConfig(t *testing.T, parsed *pgxpool.Config) {
	t.Helper()
	require.Equal(t, testMaxConns, parsed.MaxConns)
	require.Equal(t, testMinConns, parsed.MinConns)
	require.Equal(t, testIdleTimeout, parsed.MaxConnIdleTime)
	require.Equal(t, testConnectTimeout, parsed.ConnConfig.ConnectTimeout)
	require.Equal(t, "orm-test", parsed.ConnConfig.RuntimeParams["application_name"])
	require.Equal(t, "test db", parsed.ConnConfig.Database)
	require.Equal(t, "orm user", parsed.ConnConfig.User)
	require.Equal(t, "p@ssword", parsed.ConnConfig.Password)
}
