// This is the text that must appear at the top of source files.

package client

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	testUnreachableURI = "mongodb://127.0.0.1:59999"
	testShortDur       = 50 * time.Millisecond
	testContextDur     = 100 * time.Millisecond
)

// TestClient_Disconnect tests single and duplicate Disconnect calls.
func TestClient_Disconnect(t *testing.T) {
	rawClient, err := mongo.Connect(options.Client().ApplyURI(testMongoURI))
	require.NoError(t, err)

	client := NewClient(rawClient, testDefaultDB)
	require.NotNil(t, client)

	ctx := t.Context()
	assert.NoError(t, client.Disconnect(ctx))

	// Second disconnect returns an error because client is disconnected
	err = client.Disconnect(ctx)
	require.Error(t, err)
	assert.ErrorContains(t, err, "disconnected")
}

// TestClient_Ping_CanceledContext tests ping with a canceled context.
func TestClient_Ping_CanceledContext(t *testing.T) {
	rawClient, err := mongo.Connect(options.Client().ApplyURI(testMongoURI))
	require.NoError(t, err)

	defer func() {
		assert.NoError(t, rawClient.Disconnect(context.Background()))
	}()

	client := NewClient(rawClient, testDefaultDB)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	assert.ErrorIs(t, client.Ping(ctx), context.Canceled)
}

// TestClient_Ping_Unreachable tests ping against an unreachable cluster.
func TestClient_Ping_Unreachable(t *testing.T) {
	rawClient, err := mongo.Connect(
		options.Client().
			ApplyURI(testUnreachableURI).
			SetServerSelectionTimeout(testShortDur).
			SetTimeout(testShortDur),
	)
	require.NoError(t, err)

	defer func() {
		assert.NoError(t, rawClient.Disconnect(context.Background()))
	}()

	client := NewClient(rawClient, testDefaultDB)
	ctx, cancel := context.WithTimeout(t.Context(), testContextDur)

	defer cancel()

	assert.Error(t, client.Ping(ctx))
}

// TestClient_Ping_Firestore_CanceledContext tests Firestore ping with a canceled context.
func TestClient_Ping_Firestore_CanceledContext(t *testing.T) {
	rawClient, err := mongo.Connect(options.Client().ApplyURI(testMongoURI))
	require.NoError(t, err)

	defer func() {
		assert.NoError(t, rawClient.Disconnect(context.Background()))
	}()

	client := NewClient(rawClient, testDefaultDB, true)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	assert.ErrorIs(t, client.Ping(ctx), context.Canceled)
}

// TestClient_Ping_Firestore_Unreachable tests Firestore ping against an unreachable cluster.
func TestClient_Ping_Firestore_Unreachable(t *testing.T) {
	rawClient, err := mongo.Connect(
		options.Client().
			ApplyURI(testUnreachableURI).
			SetServerSelectionTimeout(testShortDur).
			SetTimeout(testShortDur),
	)
	require.NoError(t, err)

	defer func() {
		assert.NoError(t, rawClient.Disconnect(context.Background()))
	}()

	client := NewClient(rawClient, testDefaultDB, true)
	ctx, cancel := context.WithTimeout(t.Context(), testContextDur)

	defer cancel()

	assert.Error(t, client.Ping(ctx))
}
