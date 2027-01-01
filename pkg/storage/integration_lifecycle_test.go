//go:build testcontainers

// This is the text that must appear at the top of source files.

package storage_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/storage"
)

type (
	// localStackLifecycleObject holds the expected contents and metadata for a round trip.
	localStackLifecycleObject struct {
		metadata map[string]string
		key      string
		payload  []byte
	}
)

func TestLocalStackObjectLifecycle(t *testing.T) {
	requireSharedLocalStack(t)

	object := newLocalStackLifecycleObject(t)
	putLocalStackLifecycleObject(t, object)
	assertLocalStackObjectExists(t, object)
	assertLocalStackObjectHead(t, object)
	assertLocalStackObjectContents(t, object)
	deleteLocalStackLifecycleObject(t, object)
	assertLocalStackObjectAbsent(t, object)
}

// newLocalStackLifecycleObject prepares an isolated key and its expected metadata.
func newLocalStackLifecycleObject(t *testing.T) localStackLifecycleObject {
	t.Helper()

	return localStackLifecycleObject{
		key:      localStackObjectKey(t, "lifecycle"),
		payload:  []byte(`{"message":"LocalStack integration"}`),
		metadata: map[string]string{"source": "integration", "purpose": "lifecycle"},
	}
}

// putLocalStackLifecycleObject uploads the fixture and schedules its removal.
func putLocalStackLifecycleObject(t *testing.T, object localStackLifecycleObject) {
	t.Helper()

	_, err := sharedStorage.PutObject(t.Context(), storage.PutObjectInput{
		Key:         object.key,
		Body:        bytes.NewReader(object.payload),
		ContentType: "application/json",
		Metadata:    object.metadata,
	})
	require.NoError(t, err)
	cleanupLocalStackObject(t, object.key)
}

// assertLocalStackObjectExists checks that the uploaded key can be found.
func assertLocalStackObjectExists(t *testing.T, object localStackLifecycleObject) {
	t.Helper()

	exists, err := sharedStorage.Exists(t.Context(), "", object.key)
	require.NoError(t, err)
	require.True(t, exists)
}

// assertLocalStackObjectHead checks the metadata returned without downloading the body.
func assertLocalStackObjectHead(t *testing.T, object localStackLifecycleObject) {
	t.Helper()

	head, err := sharedStorage.HeadObject(t.Context(), storage.HeadObjectInput{Key: object.key})
	require.NoError(t, err)
	require.Equal(t, int64(len(object.payload)), head.ContentLength)
	require.Equal(t, "application/json", head.ContentType)
	require.Equal(t, object.metadata, head.Metadata)
	require.NotEmpty(t, head.ETag)
}

// assertLocalStackObjectContents checks the downloaded body and metadata.
func assertLocalStackObjectContents(t *testing.T, expected localStackLifecycleObject) {
	t.Helper()

	object, err := sharedStorage.GetObject(t.Context(), storage.GetObjectInput{Key: expected.key})
	require.NoError(t, err)

	got := readAndCloseLocalStackObjectBody(t, object.Body)
	require.Equal(t, expected.payload, got)
	require.Equal(t, int64(len(expected.payload)), object.ContentLength)
	require.Equal(t, "application/json", object.ContentType)
	require.Equal(t, expected.metadata, object.Metadata)
}

// deleteLocalStackLifecycleObject removes the uploaded fixture.
func deleteLocalStackLifecycleObject(t *testing.T, object localStackLifecycleObject) {
	t.Helper()

	_, err := sharedStorage.DeleteObject(t.Context(), storage.DeleteObjectInput{Key: object.key})
	require.NoError(t, err)
}

// assertLocalStackObjectAbsent checks that the deleted key is no longer present.
func assertLocalStackObjectAbsent(t *testing.T, object localStackLifecycleObject) {
	t.Helper()

	exists, err := sharedStorage.Exists(t.Context(), "", object.key)
	require.NoError(t, err)
	require.False(t, exists)
}
