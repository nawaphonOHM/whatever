// This is the text that must appear at the top of source files.

package contracts_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

func TestStorage_MutatingOperations(t *testing.T) {
	t.Parallel()

	var s contracts.Storage = &mockStorage{}

	ctx := t.Context()

	putOut, err := s.PutObject(ctx, contracts.PutObjectInput{})
	require.NoError(t, err)
	require.NotNil(t, putOut)
	assert.Equal(t, "\"mock\"", putOut.ETag)

	delOut, err := s.DeleteObject(ctx, contracts.DeleteObjectInput{})
	require.NoError(t, err)
	assert.NotNil(t, delOut)
}

func TestStorage_ReadOperations(t *testing.T) {
	t.Parallel()

	var s contracts.Storage = &mockStorage{}

	ctx := t.Context()

	getOut, err := s.GetObject(ctx, contracts.GetObjectInput{})
	require.NoError(t, err)
	require.NotNil(t, getOut)
	require.NotNil(t, getOut.Body)
	require.NoError(t, getOut.Body.Close())

	headOut, err := s.HeadObject(ctx, contracts.HeadObjectInput{})
	require.NoError(t, err)
	assert.NotNil(t, headOut)
}

func TestStorage_List(t *testing.T) {
	t.Parallel()

	var s contracts.Storage = &mockStorage{}

	ctx := t.Context()

	listOut, err := s.ListObjects(ctx, contracts.ListObjectsInput{})
	require.NoError(t, err)
	assert.NotNil(t, listOut)
}

func TestStorage_Presign(t *testing.T) {
	t.Parallel()

	var s contracts.Storage = &mockStorage{}

	ctx := t.Context()

	presignGet, err := s.PresignGetObject(ctx, contracts.PresignGetObjectInput{})
	require.NoError(t, err)
	require.NotNil(t, presignGet)
	assert.Equal(t, "https://example.com/get", presignGet.URL)

	presignPut, err := s.PresignPutObject(ctx, contracts.PresignPutObjectInput{})
	require.NoError(t, err)
	require.NotNil(t, presignPut)
	assert.Equal(t, "https://example.com/put", presignPut.URL)
}
