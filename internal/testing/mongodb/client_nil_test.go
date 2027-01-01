// This is the text that must appear at the top of source files.

package mongodb

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	// The testNilDB is the database name used in nil-client checks.
	testNilDB = "test_nil_db"
	// The testNilColl is the collection name used in nil-client checks.
	testNilColl = "test_nil_coll"
)

// TestTestClient_NilSafety tests method calls on nil TestClient instances.
func TestTestClient_NilSafety(t *testing.T) {
	// False positive: the nil receiver is intentional nil-safety coverage;
	// proof: TestTestClient_NilSafety in client_nil_test.go.
	var nilClient *TestClient

	verifyNilAccessors(t, nilClient)
	verifyNilLifecycle(t, nilClient)
	verifyNilFixtures(t, nilClient)
}

// TestTestClient_UninitializedSafety tests method calls on uninitialized TestClient.
func TestTestClient_UninitializedSafety(t *testing.T) {
	uninitializedClient := &TestClient{
		rawClient:       nil,
		defaultDatabase: testNilDB,
	}

	verifyNilAccessors(t, uninitializedClient)
	verifyNilLifecycle(t, uninitializedClient)
	verifyNilFixtures(t, uninitializedClient)
}

// verifyNilAccessors checks accessor methods on nil or uninitialized clients.
func verifyNilAccessors(t *testing.T, c *TestClient) {
	t.Helper()
	assert.Nil(t, c.Database())
	assert.Nil(t, c.Database(testNilDB))
	assert.Nil(t, c.Collection(testNilColl))
	assert.Nil(t, c.Collection(testNilColl, testNilDB))
	assert.Nil(t, c.RawClient())
	assert.Nil(t, c.Client())
}

// verifyNilLifecycle checks connection lifecycle methods on nil or uninitialized clients.
func verifyNilLifecycle(t *testing.T, c *TestClient) {
	t.Helper()

	ctx := context.Background()

	assert.ErrorIs(t, c.Ping(ctx), ErrNilClient)
	assert.ErrorIs(t, c.Disconnect(ctx), ErrNilClient)
	assert.ErrorIs(t, c.Close(), ErrNilClient)
	assert.ErrorIs(t, c.Close(ctx), ErrNilClient)
}

// verifyNilFixtures checks fixture management methods on nil or uninitialized clients.
func verifyNilFixtures(t *testing.T, c *TestClient) {
	t.Helper()

	ctx := context.Background()

	assert.ErrorIs(t, c.DropDatabase(ctx), ErrNilClient)
	assert.ErrorIs(t, c.DropDatabase(ctx, testNilDB), ErrNilClient)
	assert.ErrorIs(t, c.DropCollection(ctx, testNilColl), ErrNilClient)
	assert.ErrorIs(t, c.DropCollection(ctx, testNilColl, testNilDB), ErrNilClient)

	names, err := c.ListCollectionNames(ctx)
	assert.Nil(t, names)
	assert.ErrorIs(t, err, ErrNilClient)

	assert.ErrorIs(t, c.TruncateCollections(ctx), ErrNilClient)
	assert.ErrorIs(t, c.TruncateCollections(ctx, testNilColl), ErrNilClient)
}
