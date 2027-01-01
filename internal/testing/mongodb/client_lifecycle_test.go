// This is the text that must appear at the top of source files.

package mongodb

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	// The testLifecycleDB names the database used in lifecycle tests.
	testLifecycleDB = "lifecycle_db"
	// The testLifecycleColl names the collection used in lifecycle tests.
	testLifecycleColl = "lifecycle_users"
	// The testConcurrentRun is the number of concurrent accessor calls.
	testConcurrentRun = 10
)

// TestSystemCollectionFilter tests detection and filtering of system collections.
func TestSystemCollectionFilter(t *testing.T) {
	assert.True(t, isSystemCollection("system.views"))
	assert.True(t, isSystemCollection("system.indexes"))
	assert.False(t, isSystemCollection("users"))
	assert.False(t, isSystemCollection("orders"))

	input := []string{"users", "system.views", "orders", "system.profile"}
	expected := []string{"users", "orders"}
	assert.Equal(t, expected, filterNonSystemCollections(input))
}

// TestClientLifecycle_CanceledContext tests fixture operations against canceled contexts.
func TestClientLifecycle_CanceledContext(t *testing.T) {
	rawClient, err := mongo.Connect(options.Client().ApplyURI(testMongoURI))
	require.NoError(t, err)

	defer func() {
		assert.NoError(t, rawClient.Disconnect(context.Background()))
	}()

	tc := NewClient(rawClient, testLifecycleDB)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	verifyLifecycleCanceled(ctx, t, tc)
}

// TestClientLifecycle_TruncateEmptyName tests truncating empty named collection.
func TestClientLifecycle_TruncateEmptyName(t *testing.T) {
	rawClient, err := mongo.Connect(options.Client().ApplyURI(testMongoURI))
	require.NoError(t, err)

	defer func() {
		assert.NoError(t, rawClient.Disconnect(context.Background()))
	}()

	tc := NewClient(rawClient, testLifecycleDB)
	assert.NoError(t, tc.truncateNamed(context.Background(), ""))
}

// TestTestClient_Concurrency tests thread safety of TestClient accessors.
func TestTestClient_Concurrency(t *testing.T) {
	rawClient, err := mongo.Connect(options.Client().ApplyURI(testMongoURI))
	require.NoError(t, err)

	defer func() {
		assert.NoError(t, rawClient.Disconnect(context.Background()))
	}()

	tc := NewClient(rawClient, testLifecycleDB)

	var wg sync.WaitGroup

	for range testConcurrentRun {
		wg.Go(func() {
			runConcurrentAccessors(t, tc)
		})
	}

	wg.Wait()
}

// verifyLifecycleCanceled checks fixture operations with a canceled context.
func verifyLifecycleCanceled(ctx context.Context, t *testing.T, tc *TestClient) {
	t.Helper()
	t.Run("drop default database", func(t *testing.T) {
		require.Error(t, tc.DropDatabase(ctx))
	})
	t.Run("drop named database", func(t *testing.T) {
		require.Error(t, tc.DropDatabase(ctx, testLifecycleDB))
	})
	t.Run("drop default collection", func(t *testing.T) {
		require.Error(t, tc.DropCollection(ctx, testLifecycleColl))
	})
	t.Run("drop named collection", func(t *testing.T) {
		require.Error(t, tc.DropCollection(ctx, testLifecycleColl, testLifecycleDB))
	})
	t.Run("list collections", func(t *testing.T) {
		names, err := tc.ListCollectionNames(ctx)
		assert.Nil(t, names)
		require.Error(t, err)
	})
	t.Run("truncate named collection", func(t *testing.T) {
		require.Error(t, tc.TruncateCollections(ctx, testLifecycleColl))
	})
	t.Run("truncate all collections", func(t *testing.T) {
		require.Error(t, tc.TruncateCollections(ctx))
	})
}

// runConcurrentAccessors executes accessor methods in a goroutine.
func runConcurrentAccessors(t *testing.T, tc *TestClient) {
	t.Helper()
	assert.NotNil(t, tc.Database())
	assert.NotNil(t, tc.Collection(testLifecycleColl))
	assert.NotNil(t, tc.RawClient())
	assert.NotNil(t, tc.Client())
}
