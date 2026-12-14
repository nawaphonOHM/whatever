package postgres

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOptionsApplyPostgresSettings(t *testing.T) {
	options := NewOptions(WithImage("postgres:test"), WithUsername("app"),
		WithPassword("secret"), WithDatabase("appdb"), WithEnv("TZ", "UTC"))
	require.Equal(t, "postgres:test", options.Image)
	require.Equal(t, "app", options.Username)
	require.Equal(t, "secret", options.Password)
	require.Equal(t, "appdb", options.Database)
	require.Equal(t, "UTC", options.Env["TZ"])
}

func TestNilContainerErrors(t *testing.T) {
	var container *Container
	_, err := container.ConnectionString(t.Context())
	require.ErrorIs(t, err, ErrNilContainer)
}
