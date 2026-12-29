package postgres

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nawaphonOHM/whatever/v3/internal/orm/provider/postgres/config"
	"github.com/stretchr/testify/require"
)

const (
	testMaxConns       int32 = 5
	testMinConns       int32 = 2
	testConnectTimeout       = 3 * time.Second
	testIdleTimeout          = 2 * time.Minute
)

func TestBuildPoolConfigAppliesConfigValues(t *testing.T) {
	parsed, err := buildPoolConfig(poolTestConfig())
	require.NoError(t, err)
	assertPoolConfig(t, parsed)
}

func poolTestConfig() *config.Config {
	return &config.Config{
		Host: "localhost", Port: config.DefaultConfig().Port, SSLMode: "disable",
		Username: "orm user", Password: "p@ssword", Database: "test db",
		AppName: "orm-test", MaxConns: testMaxConns, MinConns: testMinConns,
		ConnectTimeout: testConnectTimeout, MaxConnIdleTime: testIdleTimeout,
	}
}

func assertPoolConfig(t *testing.T, parsed *pgxpool.Config) {
	t.Helper()
	require.EqualValues(t, testMaxConns, parsed.MaxConns)
	require.EqualValues(t, testMinConns, parsed.MinConns)
	require.Equal(t, testIdleTimeout, parsed.MaxConnIdleTime)
	require.Equal(t, testConnectTimeout, parsed.ConnConfig.ConnectTimeout)
	require.Equal(t, "orm-test", parsed.ConnConfig.RuntimeParams["application_name"])
	require.Equal(t, "test db", parsed.ConnConfig.Database)
	require.Equal(t, "orm user", parsed.ConnConfig.User)
	require.Equal(t, "p@ssword", parsed.ConnConfig.Password)
}
