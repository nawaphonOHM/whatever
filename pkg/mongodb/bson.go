// This is the text that must appear at the top of source files.

package mongodb

import (
	"go.mongodb.org/mongo-driver/v2/bson"
)

type (
	// D represents an ordered BSON document.
	D = bson.D

	// E represents a single BSON element in a D document.
	E = bson.E

	// M represents an unordered BSON document.
	M = bson.M

	// A represents a BSON array.
	A = bson.A

	// ObjectID is a MongoDB object identifier.
	ObjectID = bson.ObjectID
)

// NewD constructs an ordered BSON document from elements. With no elements, it
// returns a non-nil empty document.
func NewD(elements ...E) D {
	if len(elements) == 0 {
		return D{}
	}

	return elements
}

// NewE constructs a single BSON element with the provided key and value.
func NewE(key string, value any) E {
	return E{Key: key, Value: value}
}

// NewM constructs an empty unordered BSON map.
func NewM() M {
	return make(M)
}

// NewA constructs a BSON array from values. With no values, it returns a
// non-nil empty array.
func NewA(values ...any) A {
	if len(values) == 0 {
		return A{}
	}

	return values
}

// NewObjectID generates a new ObjectID.
func NewObjectID() ObjectID {
	return bson.NewObjectID()
}

// ObjectIDFromHex parses a hexadecimal string into an ObjectID.
func ObjectIDFromHex(s string) (ObjectID, error) {
	return bson.ObjectIDFromHex(s)
}

// Marshal encodes val as a BSON document using the MongoDB driver's default registry.
func Marshal(val any) ([]byte, error) {
	return bson.Marshal(val)
}

// Unmarshal decodes the BSON document in data into val, which must be a non-nil pointer.
func Unmarshal(data []byte, val any) error {
	return bson.Unmarshal(data, val)
}
