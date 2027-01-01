// This is the text that must appear at the top of source files.

package postgres_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/testcontainers/postgres"
)

// TestOptionsApplyPostgresSettings checks that options are applied in order.
func TestOptionsApplyPostgresSettings(t *testing.T) {
	// Each option should update the corresponding field without discarding the others.
	options := postgres.NewOptions(postgres.WithImage("postgres:test"), postgres.WithUsername("app"),
		postgres.WithPassword("secret"), postgres.WithDatabase("appdb"), postgres.WithEnv("TZ", "UTC"),
		postgres.WithInitScripts("schema.sql", "data.sql"))
	require.Equal(t, "postgres:test", options.Image)
	require.Equal(t, "app", options.Username)
	require.Equal(t, "secret", options.Password)
	require.Equal(t, "appdb", options.Database)
	require.Equal(t, "UTC", options.Env["TZ"])
	require.Equal(t, []string{"schema.sql", "data.sql"}, options.InitScripts)
}

// TestNilContainerErrors checks the nil receiver's connection error.
func TestNilContainerErrors(t *testing.T) {
	var container *postgres.Container

	// The public sentinels must retain their identity as well as errors.Is compatibility.
	_, err := container.ConnectionString(t.Context())
	require.ErrorIs(t, err, postgres.ErrNilContainer)
	require.Same(t, postgres.ErrNilContainer, err)

	_, err = container.Host(t.Context())
	require.Same(t, postgres.ErrNilContainer, err)

	_, err = container.Port(t.Context())
	require.Same(t, postgres.ErrNilContainer, err)
	require.Same(t, postgres.ErrNilContainer, container.Terminate(t.Context()))
}

// TestContainerNotRunningErrors checks errors without starting a container.
func TestContainerNotRunningErrors(t *testing.T) {
	// A wrapper without a raw container must not attempt any Docker operation.
	container := postgres.NewContainer(nil, nil)

	// All connection and lifecycle methods expose the same not-running sentinel.
	_, err := container.ConnectionString(t.Context())
	require.Same(t, postgres.ErrContainerNotRunning, err)

	_, err = container.Host(t.Context())
	require.Same(t, postgres.ErrContainerNotRunning, err)

	_, err = container.Port(t.Context())
	require.Same(t, postgres.ErrContainerNotRunning, err)
	require.Same(t, postgres.ErrContainerNotRunning, container.Terminate(t.Context()))
}
