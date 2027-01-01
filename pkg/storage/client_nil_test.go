// This is the text that must appear at the top of source files.

package storage_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/storage"
)

func TestPublicStorage_ConnectWithConfig_NilConfig(t *testing.T) {
	t.Parallel()

	c, err := storage.ConnectWithConfig(t.Context(), nil)
	require.Error(t, err)
	assert.Nil(t, c)
	assert.ErrorIs(t, err, storage.ErrNilConfig)
}

func TestPublicStorage_NilClient_CRUD(t *testing.T) {
	t.Parallel()

	var client *storage.Client

	ctx := t.Context()

	_, errPut := client.PutObject(ctx, storage.PutObjectInput{})
	assert.ErrorIs(t, errPut, storage.ErrNilClient)

	_, errGet := client.GetObject(ctx, storage.GetObjectInput{})
	assert.ErrorIs(t, errGet, storage.ErrNilClient)

	_, errDel := client.DeleteObject(ctx, storage.DeleteObjectInput{})
	assert.ErrorIs(t, errDel, storage.ErrNilClient)
}

func TestPublicStorage_NilClient_Inspection(t *testing.T) {
	t.Parallel()

	var client *storage.Client

	ctx := t.Context()

	_, errHead := client.HeadObject(ctx, storage.HeadObjectInput{})
	assert.ErrorIs(t, errHead, storage.ErrNilClient)

	_, errList := client.ListObjects(ctx, storage.ListObjectsInput{})
	assert.ErrorIs(t, errList, storage.ErrNilClient)

	exists, errExists := client.Exists(ctx, testBucket, testKey)
	assert.False(t, exists)
	assert.ErrorIs(t, errExists, storage.ErrNilClient)
}

func TestPublicStorage_NilClient_Presign(t *testing.T) {
	t.Parallel()

	var c *storage.Client

	ctx := t.Context()

	_, errPresignGet := c.PresignGetObject(ctx, storage.PresignGetObjectInput{})
	assert.ErrorIs(t, errPresignGet, storage.ErrNilClient)

	_, errPresignPut := c.PresignPutObject(ctx, storage.PresignPutObjectInput{})
	assert.ErrorIs(t, errPresignPut, storage.ErrNilClient)
}

func TestPublicStorage_NilClient_Accessors(t *testing.T) {
	t.Parallel()

	var c *storage.Client

	assert.ErrorIs(t, c.Ping(t.Context()), storage.ErrNilClient)
	assert.Equal(t, storage.Provider(""), c.Provider())
	assert.Empty(t, c.DefaultBucket())
	assert.Nil(t, c.RawClient())
	assert.Nil(t, c.PresignClient())
}
