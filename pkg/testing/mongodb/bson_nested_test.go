// This is the text that must appear at the top of source files.

package mongodb_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/nawaphonOHM/whatever/v3/pkg/testing/mongodb"
)

const (
	// The testFieldKey identifies the BSON field holding a nil value.
	testFieldKey = "field"
	// The testScoreVal is the nested numeric value used in the round-trip test.
	testScoreVal = int32(100)
)

// TestNestedBSONConstructionAndSerialization verifies serialization of nested empty documents,
// arrays, nil values, and round-trip conversion with Marshal and Unmarshal.
func TestNestedBSONConstructionAndSerialization(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		value    any
		expected any
	}{
		{name: "nested empty document", key: "nested", value: mongodb.NewD(), expected: bson.D{}},
		{name: "nested empty array", key: "items", value: mongodb.NewA(), expected: bson.A{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			doc := mongodb.NewD(mongodb.NewE(test.key, test.value))
			encoded, err := mongodb.Marshal(doc)
			require.NoError(t, err)

			driverExpected, err := bson.Marshal(bson.D{{Key: test.key, Value: test.expected}})
			require.NoError(t, err)
			assert.Equal(t, driverExpected, encoded)

			var decoded mongodb.M

			err = mongodb.Unmarshal(encoded, &decoded)
			require.NoError(t, err)
			assert.Contains(t, decoded, test.key)
		})
	}

	t.Run("nil element value", func(t *testing.T) {
		doc := mongodb.NewD(mongodb.NewE(testFieldKey, nil))
		encoded, err := mongodb.Marshal(doc)
		require.NoError(t, err)

		driverExpected, err := bson.Marshal(bson.D{{Key: testFieldKey, Value: nil}})
		require.NoError(t, err)
		assert.Equal(t, driverExpected, encoded)

		var decoded mongodb.M

		err = mongodb.Unmarshal(encoded, &decoded)
		require.NoError(t, err)
		assert.Contains(t, decoded, testFieldKey)
		assert.Nil(t, decoded[testFieldKey])
	})

	t.Run("complex construction roundtrip with testing serialization", func(t *testing.T) {
		complexDoc := mongodb.NewD(
			mongodb.NewE("name", "test-item"),
			mongodb.NewE("tags", mongodb.NewA("tag1", "tag2")),
			mongodb.NewE("metadata", mongodb.NewD(mongodb.NewE("score", testScoreVal))),
			mongodb.NewE("subdoc", mongodb.NewD(mongodb.NewE("active", true))),
		)

		encoded, err := mongodb.Marshal(complexDoc)
		require.NoError(t, err)
		require.NotEmpty(t, encoded)

		var decodedDoc mongodb.D

		err = mongodb.Unmarshal(encoded, &decodedDoc)
		require.NoError(t, err)
		assert.Equal(t, complexDoc, decodedDoc)

		var driverDoc bson.D

		err = bson.Unmarshal(encoded, &driverDoc)
		require.NoError(t, err)
		assert.Equal(t, complexDoc, driverDoc)

		var decodedMap mongodb.M

		err = mongodb.Unmarshal(encoded, &decodedMap)
		require.NoError(t, err)
		assert.Equal(t, "test-item", decodedMap["name"])
	})
}
