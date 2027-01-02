package client

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var (
	// ErrFirestorePingFailure simulates a failed Firestore ping.
	errFirestorePingFailure = errors.New("simulated firestore ping failed")
	// ErrFirestoreProbeFailure simulates a failed Firestore probe.
	errFirestoreProbeFailure = errors.New("simulated firestore probe failed")
)

// TestConnect_Firestore_Success tests successful connection initialization targeting Firestore.
func TestConnect_Firestore_Success(t *testing.T) {
	setupConnectFirestoreEnv(t)

	firestorePingCalled, cleanup := setupMockFirestoreSuccess()

	defer cleanup()

	client, err := Connect(t.Context())
	require.NoError(t, err)
	require.NotNil(t, client)
	assert.True(t, client.IsFirestore())
	assert.Equal(t, "firestore_db", client.Database().Name())
	assert.Equal(t, 1, *firestorePingCalled)
}

// TestConnect_Firestore_PingFailure tests connection failure when Firestore ping fails.
func TestConnect_Firestore_PingFailure(t *testing.T) {
	setupConnectFirestoreEnv(t)

	exitCalled, cleanupExit := setupExitCapture()

	defer cleanupExit()

	cleanup := setupMockFirestoreFail(errFirestorePingFailure, nil)
	defer cleanup()

	client, err := Connect(t.Context())
	require.Error(t, err)
	assert.ErrorContains(t, err, "failed to ping mongodb")
	assert.Nil(t, client)
	assert.True(t, *exitCalled)
}

// TestConnect_Firestore_ProbeFailure tests connection failure when probe fails under Firestore.
func TestConnect_Firestore_ProbeFailure(t *testing.T) {
	setupConnectFirestoreEnv(t)

	exitCalled, cleanupExit := setupExitCapture()

	defer cleanupExit()

	cleanup := setupMockFirestoreFail(nil, errFirestoreProbeFailure)
	defer cleanup()

	client, err := Connect(t.Context())
	require.Error(t, err)
	assert.ErrorContains(t, err, "failed to probe mongodb")
	assert.Nil(t, client)
	assert.True(t, *exitCalled)
}

func setupConnectFirestoreEnv(t *testing.T) {
	t.Helper()
	t.Setenv(envMongoHost, "demo-app.firestore.goog")
	t.Setenv(envMongoPort, "27017")
	t.Setenv(envMongoUsername, testConnUser)
	t.Setenv(envMongoPassword, testConnPass)
	t.Setenv(envMongoDatabase, "firestore_db")
}

func setupMockFirestoreSuccess() (*int, func()) {
	var firestorePingCalled int

	cleanupPing := SetMockPing(func(context.Context, *mongo.Client) error {
		return nil
	})
	cleanupFirestore := SetMockPingFirestore(func(context.Context, *mongo.Client, string) error {
		firestorePingCalled++
		return nil
	})
	cleanupProbe := SetMockProbe(func(context.Context, *Client, string) error {
		return nil
	})

	return &firestorePingCalled, func() {
		cleanupPing()
		cleanupFirestore()
		cleanupProbe()
	}
}

func setupMockFirestoreFail(pingErr, probeErr error) func() {
	cleanupPing := SetMockPingFirestore(func(context.Context, *mongo.Client, string) error {
		return pingErr
	})
	cleanupProbe := SetMockProbe(func(context.Context, *Client, string) error {
		return probeErr
	})

	return func() {
		cleanupPing()
		cleanupProbe()
	}
}
