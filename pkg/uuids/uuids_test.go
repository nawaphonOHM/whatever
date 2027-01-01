/*
This is the text that must appear at the top of source files.
*/

package uuids_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/uuids"
)

// TestUUIDTypeAliasInteroperability verifies that UUID values can be assigned across package aliases.
func TestUUIDTypeAliasInteroperability(t *testing.T) {
	upstreamID := uuid.New()
	// Assignment in both directions confirms the types remain interchangeable.
	// The slices require their elements to match the declared element type.
	pkgID := []uuids.UUID{upstreamID}[0]
	assert.Equal(t, upstreamID, pkgID)

	upstreamID2 := []uuid.UUID{pkgID}[0]
	assert.Equal(t, pkgID, upstreamID2)
	assert.Equal(t, reflect.TypeFor[uuid.UUID](), reflect.TypeFor[uuids.UUID]())
}

// TestNilAndMax checks the accessor functions against the upstream UUID constants.
func TestNilAndMax(t *testing.T) {
	assert.Equal(t, uuid.Nil, uuids.Nil())
	assert.Equal(t, uuid.Max, uuids.Max())
}

// TestNew checks that random UUID generation uses version 4 and the RFC variant.
func TestNew(t *testing.T) {
	const versionFour uuid.Version = 4

	newID := uuids.New()
	assert.Equal(t, versionFour, newID.Version())
	assert.Equal(t, uuid.RFC4122, newID.Variant())
}

// TestNewRandom checks that the fallible random constructor produces a distinct UUID.
func TestNewRandom(t *testing.T) {
	const versionFour uuid.Version = 4

	newID := uuids.New()
	randomID, err := uuids.NewRandom()
	require.NoError(t, err)
	assert.Equal(t, versionFour, randomID.Version())
	assert.Equal(t, uuid.RFC4122, randomID.Variant())
	assert.NotEqual(t, newID, randomID)
}

// TestNewTimeOrderedLayout verifies the timestamp, version, and variant fields.
func TestNewTimeOrderedLayout(t *testing.T) {
	const (
		timestampByteCount              = 6
		bitsPerByte                     = 8
		versionSeven       uuid.Version = 7
	)

	beforeMilli := time.Now().UnixMilli()
	id, err := uuids.NewTimeOrdered()
	afterMilli := time.Now().UnixMilli()

	require.NoError(t, err)
	assert.Equal(t, versionSeven, id.Version())
	assert.Equal(t, uuid.RFC4122, id.Variant())

	timestamp := func() int64 {
		var value int64

		for _, currentByte := range id[:timestampByteCount] {
			value = value<<bitsPerByte | int64(currentByte)
		}

		return value
	}()
	assert.GreaterOrEqual(t, timestamp, beforeMilli)
	assert.LessOrEqual(t, timestamp, afterMilli)
}

// TestNewTimeOrderedDistinct checks that successive UUIDs are distinct.
func TestNewTimeOrderedDistinct(t *testing.T) {
	id, err := uuids.NewTimeOrdered()
	require.NoError(t, err)

	otherID, err := uuids.NewTimeOrdered()
	require.NoError(t, err)
	assert.NotEqual(t, id, otherID)
}

// TestNewTimeOrderedRoundTrip checks that generated UUIDs parse to the same value.
func TestNewTimeOrderedRoundTrip(t *testing.T) {
	id, err := uuids.NewTimeOrdered()
	require.NoError(t, err)

	parsedID, err := uuids.Parse(id.String())
	require.NoError(t, err)
	assert.Equal(t, id, parsedID)
}

// TestParseUUID verifies the string and byte parsing helpers.
func TestParseUUID(t *testing.T) {
	id := uuids.New()

	parsedID, err := uuids.Parse(id.String())
	require.NoError(t, err)
	assert.Equal(t, id, parsedID)

	parsedBytesID, err := uuids.ParseBytes([]byte(id.String()))
	require.NoError(t, err)
	assert.Equal(t, id, parsedBytesID)
	assert.Equal(t, id, uuids.MustParse(id.String()))
}

// TestNewStringAndValidate checks generated strings with the UUID validator.
func TestNewStringAndValidate(t *testing.T) {
	newString := uuids.NewString()
	require.NoError(t, uuids.Validate(newString))
}
