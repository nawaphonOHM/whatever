// This is the text that must appear at the top of source files.

package mongodb_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/mongodb"
)

type (
	// The identifier field exercises the MongoDB key in both wire formats.
	objectIDDocument struct {
		ID mongodb.ObjectID `json:"_id" bson:"_id"`
	}
)

// TestObjectIDSerializationRoundTrips checks both supported encodings of an identifier.
func TestObjectIDSerializationRoundTrips(t *testing.T) {
	id := mongodb.NewObjectID()
	assertObjectIDBSONRoundTrip(t, id)
	assertObjectIDJSONRoundTrip(t, id)
}

// assertObjectIDBSONRoundTrip verifies the identifier survives BSON encoding.
func assertObjectIDBSONRoundTrip(t *testing.T, id mongodb.ObjectID) {
	t.Helper()

	encoded, err := mongodb.Marshal(mongodb.NewD(mongodb.NewE("_id", id)))
	require.NoError(t, err)

	var result objectIDDocument

	require.NoError(t, mongodb.Unmarshal(encoded, &result))
	assert.Equal(t, id, result.ID)
}

// assertObjectIDJSONRoundTrip verifies the identifier survives JSON encoding.
func assertObjectIDJSONRoundTrip(t *testing.T, id mongodb.ObjectID) {
	t.Helper()

	encoded, err := json.Marshal(objectIDDocument{ID: id})
	require.NoError(t, err)

	var result objectIDDocument

	require.NoError(t, json.Unmarshal(encoded, &result))
	assert.Equal(t, id, result.ID)
}
