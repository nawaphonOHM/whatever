// This is the text that must appear at the top of source files.

//go:build testcontainers

package mongodb_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"

	mongoclient "github.com/nawaphonOHM/whatever/v3/pkg/mongodb"
	"github.com/nawaphonOHM/whatever/v3/pkg/testcontainers/mongodb"
)

func TestContainer_Integration_ClientOperations(t *testing.T) {
	requireSharedReady(t)

	ctx := t.Context()
	client := assertClientPing(ctx, t, sharedContainer)
	doc := testDoc{ID: "doc-1", Key: "env", Value: "production"}
	assertInsertDoc(ctx, t, client, doc)
	assertQueryDoc(ctx, t, client, doc)
	assertDropDatabase(ctx, t, client)
}

// assertClientPing connects to the container and checks connectivity.
func assertClientPing(ctx context.Context, t *testing.T, c *mongodb.Container) *mongoclient.Client {
	t.Helper()

	client, err := c.Client(ctx)
	require.NoError(t, err)
	require.NotNil(t, client)
	require.NoError(t, client.Ping(ctx))

	return client
}

// assertInsertDoc inserts the test document.
func assertInsertDoc(ctx context.Context, t *testing.T, client *mongoclient.Client, doc testDoc) {
	t.Helper()

	coll := client.Collection(testColName)
	require.NotNil(t, coll)

	res, err := coll.InsertOne(ctx, doc)
	require.NoError(t, err)
	assert.NotNil(t, res.InsertedID)
}

// assertQueryDoc checks that the inserted document can be read back.
func assertQueryDoc(ctx context.Context, t *testing.T, client *mongoclient.Client, expected testDoc) {
	t.Helper()

	coll := client.Collection(testColName)

	var found testDoc

	filter := bson.D{{Key: "key", Value: expected.Key}}
	err := coll.FindOne(ctx, filter).Decode(&found)
	require.NoError(t, err)
	assert.Equal(t, expected.Key, found.Key)
	assert.Equal(t, expected.Value, found.Value)
}

// assertDropDatabase removes the database used by the CRUD test.
func assertDropDatabase(ctx context.Context, t *testing.T, client *mongoclient.Client) {
	t.Helper()

	db := client.Database()
	require.NotNil(t, db)
	require.NoError(t, db.Drop(ctx))
}
