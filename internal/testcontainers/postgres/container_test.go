package postgres

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOptionsApplyPostgresSettings(t *testing.T) {
	options := NewOptions(WithImage("postgres:test"), WithUsername("app"),
		WithPassword("secret"), WithDatabase("appdb"), WithEnv("TZ", "UTC"),
		WithInitScripts("schema.sql", "data.sql"))
	require.Equal(t, "postgres:test", options.Image)
	require.Equal(t, "app", options.Username)
	require.Equal(t, "secret", options.Password)
	require.Equal(t, "appdb", options.Database)
	require.Equal(t, "UTC", options.Env["TZ"])
	require.Equal(t, []string{"schema.sql", "data.sql"}, options.InitScripts)
}

func TestNilContainerErrors(t *testing.T) {
	var container *Container
	_, err := container.ConnectionString(t.Context())
	require.ErrorIs(t, err, ErrNilContainer)
}
