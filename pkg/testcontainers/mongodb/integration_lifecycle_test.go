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

func TestContainer_Integration_Lifecycle(t *testing.T) {
	ctx := t.Context()
	c := runEphemeralContainer(ctx, t)
	assertEphemeralHealthy(ctx, t, c)
	assertTerminateCleanly(ctx, t, c)
	assertCanceledRunError(t)
}

// runEphemeralContainer starts a separate container for the lifecycle test.
func runEphemeralContainer(ctx context.Context, t *testing.T) *mongodb.Container {
	t.Helper()

	c, err := mongodb.Run(ctx, mongodb.WithDatabase("ephemeral_db"))
	require.NoError(t, err)
	require.NotNil(t, c)

	return c
}

// assertEphemeralHealthy checks connectivity to the ephemeral container.
func assertEphemeralHealthy(ctx context.Context, t *testing.T, c *mongodb.Container) {
	t.Helper()

	client, err := c.Client(ctx)
	require.NoError(t, err)
	require.NoError(t, client.Ping(ctx))
}

// assertTerminateCleanly verifies termination of the ephemeral container.
func assertTerminateCleanly(ctx context.Context, t *testing.T, c *mongodb.Container) {
	t.Helper()
	require.NoError(t, c.Terminate(ctx))
}

// assertCanceledRunError checks that startup fails for a canceled context.
func assertCanceledRunError(t *testing.T) {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	c, err := mongodb.Run(ctx)
	require.Error(t, err)
	assert.Nil(t, c)
}
