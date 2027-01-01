// This is the text that must appear at the top of source files.

//go:build testcontainers

package mongodb_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/testcontainers/mongodb"
)

func TestContainer_Integration_Endpoints(t *testing.T) {
	requireSharedReady(t)

	ctx := t.Context()

	assertContainerGetters(t, sharedContainer)
	assertHostAndPort(ctx, t, sharedContainer)
	assertConnString(ctx, t, sharedContainer)
	assertContainerConfig(ctx, t, sharedContainer)
}

// assertContainerGetters checks the shared container's configured values.
func assertContainerGetters(t *testing.T, c *mongodb.Container) {
	t.Helper()
	assert.Equal(t, testDBName, c.Database())
	assert.Equal(t, testUser, c.Username())
	assert.Equal(t, testPass, c.Password())
	assert.NotNil(t, c.RawContainer())
}

// assertHostAndPort checks that the mapped endpoint is usable.
func assertHostAndPort(ctx context.Context, t *testing.T, c *mongodb.Container) (string, int) {
	t.Helper()

	host, hErr := c.Host(ctx)
	port, pErr := c.Port(ctx)

	require.NoError(t, hErr)
	require.NoError(t, pErr)
	assert.NotEmpty(t, host)
	assert.Positive(t, port)

	return host, port
}

// assertConnString checks the MongoDB connection URI.
func assertConnString(ctx context.Context, t *testing.T, c *mongodb.Container) {
	t.Helper()

	connStr, err := c.ConnectionString(ctx)
	require.NoError(t, err)
	assert.Contains(t, connStr, "mongodb://")
}

// assertContainerConfig checks the generated connection configuration.
func assertContainerConfig(ctx context.Context, t *testing.T, c *mongodb.Container) {
	t.Helper()

	cfg, err := c.Config(ctx)
	require.NoError(t, err)
	assert.NotEmpty(t, cfg.Host)
	assert.Positive(t, cfg.Port)
	assert.Equal(t, testDBName, cfg.Database)
	assert.Equal(t, testUser, cfg.Username)
	assert.Equal(t, testPass, cfg.Password)
}
