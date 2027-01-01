// This is the text that must appear at the top of source files.

package mongodb_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/nawaphonOHM/whatever/v3/pkg/testing/mongodb"
)

const (
	// The testMagicInt is an integer value in the BSON array interoperability test.
	testMagicInt = 123
)

// TestBSONTypeAliasesInteroperability verifies compile-time and runtime
// bi-directional assignment compatibility between pkg/testing/mongodb aliases and mongo-driver bson types.
func TestBSONTypeAliasesInteroperability(t *testing.T) {
	t.Run("element interoperability", func(t *testing.T) {
		driverElem := bson.E{Key: "k1", Value: "v1"}
		testingElem := verifyTestingElem(driverElem)
		assert.Equal(t, driverElem, testingElem)

		driverElem2 := verifyDriverElem(testingElem)
		assert.Equal(t, testingElem, driverElem2)
	})

	t.Run("document interoperability", func(t *testing.T) {
		driverDoc := bson.D{{Key: "k1", Value: "v1"}}
		testingDoc := verifyTestingDoc(driverDoc)
		assert.Equal(t, driverDoc, testingDoc)

		driverDoc2 := verifyDriverDoc(testingDoc)
		assert.Equal(t, testingDoc, driverDoc2)
	})

	t.Run("map interoperability", func(t *testing.T) {
		driverMap := bson.M{"key": "value"}
		testingMap := verifyTestingMap(driverMap)
		assert.Equal(t, driverMap, testingMap)

		driverMap2 := verifyDriverMap(testingMap)
		assert.Equal(t, testingMap, driverMap2)
	})

	t.Run("array interoperability", func(t *testing.T) {
		driverArr := bson.A{"val1", testMagicInt}
		testingArr := verifyTestingArr(driverArr)
		assert.Equal(t, driverArr, testingArr)

		driverArr2 := verifyDriverArr(testingArr)
		assert.Equal(t, testingArr, driverArr2)
	})
}

// verifyDriverDoc accepts and returns a driver BSON document.
func verifyDriverDoc(d bson.D) bson.D {
	return d
}

// verifyTestingDoc accepts and returns a testing-package BSON document.
func verifyTestingDoc(d mongodb.D) mongodb.D {
	return d
}

// verifyDriverElem accepts and returns a driver BSON element.
func verifyDriverElem(e bson.E) bson.E {
	return e
}

// verifyTestingElem accepts and returns a testing-package BSON element.
func verifyTestingElem(e mongodb.E) mongodb.E {
	return e
}

// verifyDriverMap accepts and returns a driver BSON map.
func verifyDriverMap(m bson.M) bson.M {
	return m
}

// verifyTestingMap accepts and returns a testing-package BSON map.
func verifyTestingMap(m mongodb.M) mongodb.M {
	return m
}

// verifyDriverArr accepts and returns a driver BSON array.
func verifyDriverArr(a bson.A) bson.A {
	return a
}

// verifyTestingArr accepts and returns a testing-package BSON array.
func verifyTestingArr(a mongodb.A) mongodb.A {
	return a
}
