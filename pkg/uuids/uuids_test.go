package uuids_test

import (
	"reflect"
	"testing"
	"time"

	guuid "github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/uuids"
)

const (
	versionFour        guuid.Version = 4
	versionSeven       guuid.Version = 7
	timestampByteCount               = 6
	bitsPerByte                      = 8
)

func verifyUpstream(id uuids.UUID) guuid.UUID {
	return id
}

func verifyPkg(id guuid.UUID) uuids.UUID {
	return id
}

func TestUUIDTypeAliasInteroperability(t *testing.T) {
	upstreamID := guuid.New()
	pkgID := verifyPkg(upstreamID)
	assert.Equal(t, upstreamID, pkgID)

	upstreamID2 := verifyUpstream(pkgID)
	assert.Equal(t, pkgID, upstreamID2)
	assert.Equal(t, reflect.TypeFor[guuid.UUID](), reflect.TypeFor[uuids.UUID]())
}

func TestNilAndMax(t *testing.T) {
	assert.Equal(t, guuid.Nil, uuids.Nil)
	assert.Equal(t, guuid.Max, uuids.Max)
}

func TestNew(t *testing.T) {
	newID := uuids.New()
	assert.Equal(t, versionFour, newID.Version())
	assert.Equal(t, guuid.RFC4122, newID.Variant())
}

func TestNewRandom(t *testing.T) {
	newID := uuids.New()
	randomID, err := uuids.NewRandom()
	require.NoError(t, err)
	assert.Equal(t, versionFour, randomID.Version())
	assert.Equal(t, guuid.RFC4122, randomID.Variant())
	assert.NotEqual(t, newID, randomID)
}

func TestNewTimeOrdered(t *testing.T) {
	beforeMilli := time.Now().UnixMilli()
	id, err := uuids.NewTimeOrdered()
	afterMilli := time.Now().UnixMilli()
	require.NoError(t, err)
	assertTimeOrderedLayout(t, id, beforeMilli, afterMilli)
	assertTimeOrderedDistinct(t, id)
	assertTimeOrderedRoundTrip(t, id)
}

func assertTimeOrderedLayout(t *testing.T, id uuids.UUID, beforeMilli, afterMilli int64) {
	assert.Equal(t, versionSeven, id.Version())
	assert.Equal(t, guuid.RFC4122, id.Variant())
	timestamp := timeOrderedTimestamp(id)
	assert.GreaterOrEqual(t, timestamp, uint64(beforeMilli))
	assert.LessOrEqual(t, timestamp, uint64(afterMilli))
}

func timeOrderedTimestamp(id uuids.UUID) uint64 {
	var timestamp uint64
	for _, value := range id[:timestampByteCount] {
		timestamp = timestamp<<bitsPerByte | uint64(value)
	}
	return timestamp
}

func assertTimeOrderedDistinct(t *testing.T, id uuids.UUID) {
	otherID, err := uuids.NewTimeOrdered()
	require.NoError(t, err)
	assert.NotEqual(t, id, otherID)
}

func assertTimeOrderedRoundTrip(t *testing.T, id uuids.UUID) {
	parsedID, err := uuids.Parse(id.String())
	require.NoError(t, err)
	assert.Equal(t, id, parsedID)
}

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

func TestNewStringAndValidate(t *testing.T) {
	newString := uuids.NewString()
	require.NoError(t, uuids.Validate(newString))
}
