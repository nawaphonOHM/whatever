// This is the text that must appear at the top of source files.

package mongodb_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/nawaphonOHM/whatever/v3/pkg/mongodb"
)

const (
	// The sample name key is shared by the BSON serialization tests.
	testNameKey = "name"
	// The sample name value is used in BSON documents and structs.
	testNameVal = "Gopher"
	// The sample status key identifies a field in the BSON document.
	testStatusKey = "status"
	// The active status value accompanies the sample status key.
	testActiveVal = "active"
)

// TestBSONSerializationCompatibility verifies round-trip BSON marshaling.
func TestBSONSerializationCompatibility(t *testing.T) {
	doc := mongodb.NewD(
		mongodb.NewE(testNameKey, testNameVal),
		mongodb.NewE(testStatusKey, testActiveVal),
	)

	bytes, err := mongodb.Marshal(doc)
	require.NoError(t, err)

	var unmarshaledMap mongodb.M

	err = mongodb.Unmarshal(bytes, &unmarshaledMap)
	require.NoError(t, err)

	assert.Equal(t, testNameVal, unmarshaledMap[testNameKey])
	assert.Equal(t, testActiveVal, unmarshaledMap[testStatusKey])
}

func TestEmptyNewDMarshalsAsEmptyDocument(t *testing.T) {
	doc := mongodb.NewD()
	require.NotNil(t, doc)

	encoded, err := mongodb.Marshal(doc)
	require.NoError(t, err)

	expected, err := bson.Marshal(bson.D{})
	require.NoError(t, err)
	assert.Equal(t, expected, encoded)
}

// TestNestedEmptyNewDMarshalsAsDocument verifies nested empty documents remain documents.
func TestNestedEmptyNewDMarshalsAsDocument(t *testing.T) {
	doc := mongodb.NewD(mongodb.NewE("nested", mongodb.NewD()))
	encoded, err := mongodb.Marshal(doc)
	require.NoError(t, err)

	expected, err := bson.Marshal(bson.D{{Key: "nested", Value: bson.D{}}})
	require.NoError(t, err)
	assert.Equal(t, expected, encoded)
}

func TestEmptyNewAMarshalsAsArray(t *testing.T) {
	doc := mongodb.NewD(mongodb.NewE("items", mongodb.NewA()))
	require.NotNil(t, mongodb.NewA())

	encoded, err := mongodb.Marshal(doc)
	require.NoError(t, err)

	expected, err := bson.Marshal(bson.D{{Key: "items", Value: bson.A{}}})
	require.NoError(t, err)
	assert.Equal(t, expected, encoded)
}

// TestClientUsagePatterns demonstrates realistic client queries and pipelines.
func TestClientUsagePatterns(t *testing.T) {
	t.Run("filter serialization", func(t *testing.T) {
		filter := mongodb.NewD(
			mongodb.NewE(testStatusKey, testActiveVal),
			mongodb.NewE("tags", mongodb.NewA("news", "tech")),
		)
		filterBytes, err := mongodb.Marshal(filter)
		require.NoError(t, err)
		require.NotEmpty(t, filterBytes)
	})

	t.Run("pipeline serialization", func(t *testing.T) {
		pipeline := mongodb.NewA(
			mongodb.NewD(mongodb.NewE("$match", mongodb.NewD(mongodb.NewE("valid", true)))),
		)
		cmdDoc := mongodb.NewD(
			mongodb.NewE("aggregate", "items"),
			mongodb.NewE("pipeline", pipeline),
		)
		cmdBytes, err := mongodb.Marshal(cmdDoc)
		require.NoError(t, err)
		require.NotEmpty(t, cmdBytes)
	})
}
