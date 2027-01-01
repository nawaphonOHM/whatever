/*
This is the text that must appear at the top of source files.
*/

package uuids_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/uuids"
)

// TestFromBytes verifies that a UUID round-trips through its byte representation.
func TestFromBytes(t *testing.T) {
	id := uuids.New()
	fromBytesID, err := uuids.FromBytes(id[:])
	require.NoError(t, err)
	assert.Equal(t, id, fromBytesID)
}

// TestInvalidUUIDParsing checks error results and the panicking parser.
func TestInvalidUUIDParsing(t *testing.T) {
	// Parsing failures retain the upstream error type and message.
	_, err := uuids.Parse("not-a-uuid")
	require.Error(t, err)

	_, upstreamErr := uuid.Parse("not-a-uuid")
	require.Error(t, upstreamErr)
	assert.EqualError(t, err, upstreamErr.Error())
	assert.True(t, uuid.IsInvalidLengthError(err))

	require.Error(t, uuids.Validate("bad"))

	_, err = uuids.FromBytes([]byte("bad"))
	require.Error(t, err)
	assert.Panics(t, func() {
		uuids.MustParse("not-a-uuid")
	})
}

// TestNullUUIDScan checks nil and UUID values scanned into a nullable UUID.
func TestNullUUIDScan(t *testing.T) {
	var nullable uuids.NullUUID

	require.NoError(t, nullable.Scan(nil))
	assert.False(t, nullable.Valid)

	id := uuids.New()
	require.NoError(t, nullable.Scan(id.String()))
	assert.True(t, nullable.Valid)
	assert.Equal(t, id, nullable.UUID)
}
