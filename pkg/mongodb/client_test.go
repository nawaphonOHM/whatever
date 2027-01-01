// This is the text that must appear at the top of source files.

package mongodb_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/nawaphonOHM/whatever/v3/pkg/mongodb"
)

// Constants for environment variable keys and test fixtures.
const (
	envHost          = "OHM9996_MONGODB_HOST"
	envPort          = "OHM9996_MONGODB_PORT"
	envUsername      = "OHM9996_MONGODB_USERNAME"
	envPassword      = "OHM9996_MONGODB_PASSWORD"
	testFailHost     = "127.0.0.1"
	testFailPort     = "59999"
	testDefaultHost  = "localhost"
	testDefaultPort  = "28018"
	testUser         = "testuser"
	testPassword     = "testpass"
	errPingSubstring = "failed to ping mongodb"
	testPingTimeout  = 100 * time.Millisecond
)

// TestConnect_InvalidConfig tests connection failure on invalid configuration.
func TestConnect_InvalidConfig(t *testing.T) {
	t.Setenv(envHost, testFailHost)
	t.Setenv(envPort, "invalid-port")
	t.Setenv(envUsername, testUser)
	t.Setenv(envPassword, testPassword)

	ctx := t.Context()
	client, err := mongodb.Connect(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to load mongodb config")
	assert.Nil(t, client)
}

// TestConnect_PingFailure tests connection timeout when MongoDB is unreachable.
func TestConnect_PingFailure(t *testing.T) {
	setupPingFailureEnv(t)

	exitCalled, cleanup := setupExitCapture()

	defer cleanup()

	ctx, cancel := context.WithTimeout(t.Context(), testPingTimeout)
	defer cancel()

	client, err := mongodb.Connect(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), errPingSubstring)
	assert.Nil(t, client)
	assert.True(t, *exitCalled)
}

// TestConnect_CanceledContext verifies behavior when context is pre-canceled.
func TestConnect_CanceledContext(t *testing.T) {
	setupDefaultEnv(t)

	exitCalled, cleanup := setupExitCapture()

	defer cleanup()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	client, err := mongodb.Connect(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), errPingSubstring)
	assert.Nil(t, client)
	assert.True(t, *exitCalled)
}

// TestCollectionCompatibility verifies Collection type alias and ErrNoDocuments matching.
// It also checks that wrapped errors retain their driver identity.
func TestCollectionCompatibility(t *testing.T) {
	var (
		driverColl *mongo.Collection
		publicColl *mongodb.Collection
	)

	assert.Nil(t, driverColl)

	publicColl = driverColl
	assert.Nil(t, publicColl)

	assert.ErrorIs(t, mongodb.ErrNoDocuments, mongo.ErrNoDocuments)

	wrappedErr := fmt.Errorf("failed query: %w", mongodb.ErrNoDocuments)
	assert.ErrorIs(t, wrappedErr, mongodb.ErrNoDocuments)
	assert.ErrorIs(t, wrappedErr, mongo.ErrNoDocuments)
}

// setupPingFailureEnv configures environment variables for an unreachable target port.
func setupPingFailureEnv(t *testing.T) {
	t.Helper()
	t.Setenv(envHost, testFailHost)
	t.Setenv(envPort, testFailPort)
	t.Setenv(envUsername, testUser)
	t.Setenv(envPassword, testPassword)
}

// setupDefaultEnv configures the shared test connection settings.
// The mock Firestore fallback test also relies on this configuration.
func setupDefaultEnv(t *testing.T) {
	t.Helper()
	t.Setenv(envHost, testDefaultHost)
	t.Setenv(envPort, testDefaultPort)
	t.Setenv(envUsername, testUser)
	t.Setenv(envPassword, testPassword)
}

// setupExitCapture records calls to the exit hook and returns a restore function.
func setupExitCapture() (*bool, func()) {
	var exitCalled bool

	prev := mongodb.SetExitFunc(func(int) { exitCalled = true })

	return &exitCalled, func() { mongodb.SetExitFunc(prev) }
}
