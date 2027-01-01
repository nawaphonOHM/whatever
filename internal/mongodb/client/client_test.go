// This is the text that must appear at the top of source files.

package client

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Constants for test database and collection fixtures.
const (
	testMongoURI   = "mongodb://localhost:28018"
	testDefaultDB  = "default_db"
	testCustomDB   = "custom_db"
	testCollUsers  = "users"
	testCollOrders = "orders"
)

// TestNewClient_Accessors tests database and collection accessors.
func TestNewClient_Accessors(t *testing.T) {
	// Initialize client instance for accessor tests.
	rawClient, cleanup := createTestRawClient(t)
	defer cleanup()

	client := NewClient(rawClient, testDefaultDB)
	require.NotNil(t, client)
	verifyDefaultAccessors(t, client)

	// Verify custom collection and raw client reference.
	collCustom := client.Collection(testCollOrders, testCustomDB)
	require.NotNil(t, collCustom)
	assert.Equal(t, testCollOrders, collCustom.Name())
	assert.Equal(t, testCustomDB, collCustom.Database().Name())
	assert.Same(t, rawClient, client.RawClient())
}

// TestNewClient_EmptyDefaultDatabase_Accessors tests empty default database.
func TestNewClient_EmptyDefaultDatabase_Accessors(t *testing.T) {
	// Initialize client with empty default database.
	rawClient, cleanup := createTestRawClient(t)
	defer cleanup()

	client := NewClient(rawClient, "")
	require.NotNil(t, client)
	verifyEmptyDefaultAccessors(t, client)
}

// TestClient_NilSafety tests method calls on nil and uninitialized clients.
func TestClient_NilSafety(t *testing.T) {
	var nilClient *Client

	verifyNilClientMethods(t, nilClient)

	uninitializedClient := &Client{
		rawClient:       nil,
		defaultDatabase: testDefaultDB,
	}
	verifyNilClientMethods(t, uninitializedClient)
}

// createTestRawClient creates a connected mongo.Client and cleanup callback.
func createTestRawClient(t *testing.T) (*mongo.Client, func()) {
	t.Helper()

	// Connect to local test instance.
	rawClient, err := mongo.Connect(options.Client().ApplyURI(testMongoURI))
	require.NoError(t, err)
	require.NotNil(t, rawClient)

	// Disconnect upon test completion.
	cleanup := func() {
		assert.NoError(t, rawClient.Disconnect(context.Background()))
	}

	return rawClient, cleanup
}

// verifyDefaultAccessors checks database and collection resolutions.
func verifyDefaultAccessors(t *testing.T, client *Client) {
	t.Helper()

	// Verify default database accessor resolution.
	dbDefault := client.Database()
	require.NotNil(t, dbDefault)
	assert.Equal(t, testDefaultDB, dbDefault.Name())

	// Verify custom database override accessor resolution.
	dbCustom := client.Database(testCustomDB)
	require.NotNil(t, dbCustom)
	assert.Equal(t, testCustomDB, dbCustom.Name())

	// Verify collection resolution under default database.
	collDefault := client.Collection(testCollUsers)
	require.NotNil(t, collDefault)
	assert.Equal(t, testCollUsers, collDefault.Name())
	assert.Equal(t, testDefaultDB, collDefault.Database().Name())
}

// verifyEmptyDefaultAccessors checks empty database accessor behavior.
func verifyEmptyDefaultAccessors(t *testing.T, client *Client) {
	t.Helper()

	// Default database should return an empty name.
	dbDefault := client.Database()
	require.NotNil(t, dbDefault)
	assert.Empty(t, dbDefault.Name())

	// Custom database should still resolve correctly.
	dbCustom := client.Database(testCustomDB)
	require.NotNil(t, dbCustom)
	assert.Equal(t, testCustomDB, dbCustom.Name())

	// Default collection database should have an empty name.
	collDefault := client.Collection(testCollUsers)
	require.NotNil(t, collDefault)
	assert.Equal(t, testCollUsers, collDefault.Name())
	assert.Empty(t, collDefault.Database().Name())
}

// verifyNilClientMethods verifies that methods return nil or ErrNilClient
// safely.
func verifyNilClientMethods(t *testing.T, client *Client) {
	t.Helper()

	ctx := t.Context()

	assert.Nil(t, client.Database())
	assert.Nil(t, client.Database("test"))
	assert.Nil(t, client.Collection(testCollUsers))
	assert.Nil(t, client.Collection(testCollUsers, "test"))
	assert.Nil(t, client.RawClient())
	assert.False(t, client.IsFirestore())
	assert.ErrorIs(t, client.Ping(ctx), ErrNilClient)
	assert.ErrorIs(t, client.Disconnect(ctx), ErrNilClient)
}
