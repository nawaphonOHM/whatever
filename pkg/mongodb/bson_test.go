// This is the text that must appear at the top of source files.

package mongodb_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/nawaphonOHM/whatever/v3/pkg/mongodb"
)

// TestBSONTypeAliasesInteroperability verifies compile-time and runtime
// assignment compatibility between pkg/mongodb aliases and mongo-driver bson types.
func TestBSONTypeAliasesInteroperability(t *testing.T) {
	driverElem := bson.E{Key: "k1", Value: "v1"}
	pkgElem := verifyPkgElem(driverElem)
	assert.Equal(t, driverElem, pkgElem)

	driverElem2 := verifyDriverElem(pkgElem)
	assert.Equal(t, pkgElem, driverElem2)

	driverDoc := bson.D{{Key: "k1", Value: "v1"}}
	pkgDoc := verifyPkgDoc(driverDoc)
	assert.Equal(t, driverDoc, pkgDoc)

	driverDoc2 := verifyDriverDoc(pkgDoc)
	assert.Equal(t, pkgDoc, driverDoc2)
}

// TestObjectIDInteroperability verifies identifiers are assignable in both directions.
func TestObjectIDInteroperability(t *testing.T) {
	driverID := bson.NewObjectID()
	pkgID := verifyPkgObjectID(driverID)
	assert.Equal(t, driverID, pkgID)

	driverID2 := verifyDriverObjectID(pkgID)
	assert.Equal(t, pkgID, driverID2)
}

// TestObjectIDHelpers checks generation, hexadecimal parsing, and invalid input.
func TestObjectIDHelpers(t *testing.T) {
	id := mongodb.NewObjectID()
	assert.False(t, id.IsZero())

	parsedID, err := mongodb.ObjectIDFromHex(id.Hex())
	require.NoError(t, err)
	assert.Equal(t, id, parsedID)

	_, err = mongodb.ObjectIDFromHex("not-an-object-id")
	require.Error(t, err)
}

// TestNewE verifies construction of BSON elements with various key and value types.
func TestNewE(t *testing.T) {
	t.Run("string and nil values", func(t *testing.T) {
		elem1 := mongodb.NewE("username", "john_doe")
		assert.Equal(t, "username", elem1.Key)
		assert.Equal(t, "john_doe", elem1.Value)

		elem2 := mongodb.NewE("deleted_at", nil)
		assert.Equal(t, "deleted_at", elem2.Key)
		assert.Nil(t, elem2.Value)
	})

	t.Run("empty key and nested doc", func(t *testing.T) {
		elem3 := mongodb.NewE("", "empty-key-val")
		assert.Empty(t, elem3.Key)
		assert.Equal(t, "empty-key-val", elem3.Value)

		nestedDoc := mongodb.NewD(mongodb.NewE("status", "active"))
		elem4 := mongodb.NewE("filter", nestedDoc)
		assert.Equal(t, "filter", elem4.Key)
		assert.Equal(t, nestedDoc, elem4.Value)
	})
}

// TestNewD verifies construction of ordered BSON documents and key ordering.
func TestNewD(t *testing.T) {
	t.Run("empty elements", func(t *testing.T) {
		doc := mongodb.NewD()
		assert.NotNil(t, doc)
		assert.Empty(t, doc)
	})

	t.Run("multiple elements preserve order", func(t *testing.T) {
		e0 := mongodb.NewE("first", 0)
		e1 := mongodb.NewE("second", 1)
		e2 := mongodb.NewE("third", 2)

		doc := mongodb.NewD(e0, e1, e2)
		require.NotNil(t, doc)
		assert.Equal(t, "first", doc[0].Key)
		assert.Equal(t, 0, doc[0].Value)
		assert.Equal(t, "second", doc[1].Key)
		assert.Equal(t, 1, doc[1].Value)
		assert.Equal(t, "third", doc[2].Key)
		assert.Equal(t, 2, doc[2].Value)
	})
}

// verifyDriverDoc accepts the driver's document type to check alias compatibility.
func verifyDriverDoc(d bson.D) bson.D {
	return d
}

// verifyPkgDoc accepts the public document alias to check driver compatibility.
func verifyPkgDoc(d mongodb.D) mongodb.D {
	return d
}

// verifyDriverElem accepts the driver's element type to check alias compatibility.
func verifyDriverElem(e bson.E) bson.E {
	return e
}

// verifyPkgElem accepts the public element alias to check driver compatibility.
func verifyPkgElem(e mongodb.E) mongodb.E {
	return e
}

// verifyDriverObjectID accepts the driver's identifier type for compatibility checks.
func verifyDriverObjectID(id bson.ObjectID) bson.ObjectID {
	return id
}

// verifyPkgObjectID accepts the public identifier alias for compatibility checks.
func verifyPkgObjectID(id mongodb.ObjectID) mongodb.ObjectID {
	return id
}
