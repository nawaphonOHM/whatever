// This is the text that must appear at the top of source files.

//go:build testcontainers

package firestore_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/testcontainers/firestore"
)

// TestContainer_Integration_Lifecycle checks startup, endpoints, and termination.
func TestContainer_Integration_Lifecycle(t *testing.T) {
	ctx := t.Context()
	c := runEphemeralContainer(ctx, t)
	assertContainerEndpoints(ctx, t, c)
	assertContainerMetadata(t, c)
	assertTerminateCleanly(ctx, t, c)
	assertCanceledRunError(t)
}

// TestContainer_Integration_DatastoreModeLifecycle exercises datastore mode.
// It also verifies the wrapper reports the requested mode before shutdown.
func TestContainer_Integration_DatastoreModeLifecycle(t *testing.T) {
	ctx := t.Context()
	c, err := firestore.Run(ctx, firestore.WithDatastoreMode(true))
	require.NoError(t, err)
	require.NotNil(t, c)
	assert.True(t, c.DatastoreMode())
	require.NoError(t, c.Terminate(ctx))
}

// runEphemeralContainer starts a separate container for lifecycle checks.
func runEphemeralContainer(ctx context.Context, t *testing.T) *firestore.Container {
	t.Helper()

	c, err := firestore.Run(ctx, firestore.WithProjectID("ephemeral-project"))
	require.NoError(t, err)
	require.NotNil(t, c)

	return c
}

// assertContainerEndpoints verifies the mapped host, port, and URI agree.
func assertContainerEndpoints(ctx context.Context, t *testing.T, c *firestore.Container) {
	t.Helper()

	host, hErr := c.Host(ctx)
	port, pErr := c.Port(ctx)
	uri, uErr := c.URI(ctx)

	require.NoError(t, hErr)
	require.NoError(t, pErr)
	require.NoError(t, uErr)

	assert.NotEmpty(t, host)
	assert.Positive(t, port)
	assert.Equal(t, fmt.Sprintf("%s:%d", host, port), uri)
}

// assertContainerMetadata verifies the default container metadata.
func assertContainerMetadata(t *testing.T, c *firestore.Container) {
	t.Helper()
	assert.NotEmpty(t, c.ProjectID())
	assert.False(t, c.DatastoreMode())
	assert.NotNil(t, c.RawContainer())
}

// assertTerminateCleanly verifies that the container stops successfully.
func assertTerminateCleanly(ctx context.Context, t *testing.T, c *firestore.Container) {
	t.Helper()
	require.NoError(t, c.Terminate(ctx))
}

// assertCanceledRunError verifies that a canceled start returns no container.
func assertCanceledRunError(t *testing.T) {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	c, err := firestore.Run(ctx)
	require.Error(t, err)
	assert.Nil(t, c)
}
