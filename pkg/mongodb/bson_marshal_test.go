package mongodb_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/nawaphonOHM/whatever/v3/pkg/mongodb"
)

const unsupportedTopLevelValue = 42

var invalidBSONBytes = []byte{0x01, 0x02, 0x03}

type marshalRoundTripDocument struct {
	Name string           `bson:"name"`
	ID   mongodb.ObjectID `bson:"_id"`
}

func newNameDocument() mongodb.D {
	return mongodb.NewD(mongodb.NewE(testNameKey, testNameVal))
}

func TestMarshalAndUnmarshalStructRoundTrip(t *testing.T) {
	want := marshalRoundTripDocument{
		ID:   mongodb.NewObjectID(),
		Name: testNameVal,
	}

	data, err := mongodb.Marshal(want)
	require.NoError(t, err)

	var got marshalRoundTripDocument
	require.NoError(t, mongodb.Unmarshal(data, &got))
	assert.Equal(t, want, got)
}

func TestMarshalMatchesDriverBytes(t *testing.T) {
	doc := mongodb.NewD(
		mongodb.NewE(testNameKey, testNameVal),
		mongodb.NewE("active", true),
	)

	got, err := mongodb.Marshal(doc)
	require.NoError(t, err)
	want, err := bson.Marshal(doc)
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestUnmarshalIntoMAndD(t *testing.T) {
	doc := mongodb.NewD(
		mongodb.NewE(testNameKey, testNameVal),
		mongodb.NewE(testStatusKey, testActiveVal),
	)
	data, err := mongodb.Marshal(doc)
	require.NoError(t, err)

	var gotMap mongodb.M
	require.NoError(t, mongodb.Unmarshal(data, &gotMap))
	assert.Equal(t, mongodb.M{testNameKey: testNameVal, testStatusKey: testActiveVal}, gotMap)

	var gotDocument mongodb.D
	require.NoError(t, mongodb.Unmarshal(data, &gotDocument))
	assert.Equal(t, doc, gotDocument)
}

func TestMarshalAndUnmarshalErrors(t *testing.T) {
	t.Run("invalid BSON", func(t *testing.T) {
		var got mongodb.M
		assert.Error(t, mongodb.Unmarshal(invalidBSONBytes, &got))
	})

	t.Run("non-pointer target", func(t *testing.T) {
		data, err := mongodb.Marshal(newNameDocument())
		require.NoError(t, err)
		assert.Error(t, mongodb.Unmarshal(data, marshalRoundTripDocument{}))
	})

	t.Run("nil target", func(t *testing.T) {
		data, err := mongodb.Marshal(newNameDocument())
		require.NoError(t, err)
		assert.Error(t, mongodb.Unmarshal(data, nil))
	})

	t.Run("unsupported top-level value", func(t *testing.T) {
		_, err := mongodb.Marshal(unsupportedTopLevelValue)
		assert.Error(t, err)
	})
}
