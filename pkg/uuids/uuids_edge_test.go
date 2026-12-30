package uuids_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/uuids"
)

func TestFromBytes(t *testing.T) {
	id := uuids.New()
	fromBytesID, err := uuids.FromBytes(id[:])
	require.NoError(t, err)
	assert.Equal(t, id, fromBytesID)
}

func TestInvalidUUIDParsing(t *testing.T) {
	_, err := uuids.Parse("not-a-uuid")
	assert.Error(t, err)
	assert.Error(t, uuids.Validate("bad"))
	_, err = uuids.FromBytes([]byte("bad"))
	assert.Error(t, err)
	assert.Panics(t, func() {
		uuids.MustParse("not-a-uuid")
	})
}

func TestNullUUIDScan(t *testing.T) {
	var nullable uuids.NullUUID
	require.NoError(t, nullable.Scan(nil))
	assert.False(t, nullable.Valid)

	id := uuids.New()
	require.NoError(t, nullable.Scan(id.String()))
	assert.True(t, nullable.Valid)
	assert.Equal(t, id, nullable.UUID)
}
