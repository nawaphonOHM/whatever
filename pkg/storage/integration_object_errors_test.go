//go:build testcontainers

// This is the text that must appear at the top of source files.

package storage_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/storage"
)

type (
	// localStackMissingObject describes expected errors for a missing key or bucket.
	localStackMissingObject struct {
		getHeadErr error
		existsErr  error
		bucket     string
		key        string
	}
)

func TestLocalStackMissingObjectErrors(t *testing.T) {
	requireSharedLocalStack(t)

	missing := localStackMissingObject{key: localStackObjectKey(t, "missing"), getHeadErr: storage.ErrObjectNotFound}
	assertLocalStackObjectMissing(t, missing)
}

func TestLocalStackMissingBucketErrors(t *testing.T) {
	requireSharedLocalStack(t)

	missing := localStackMissingObject{
		bucket: "whatever-missing-integration-bucket", key: localStackObjectKey(t, "missing-bucket"),
		getHeadErr: storage.ErrBucketNotFound, existsErr: storage.ErrBucketNotFound,
	}
	assertLocalStackObjectMissing(t, missing)
}

// assertLocalStackObjectMissing checks missing-object behavior across read operations.
func assertLocalStackObjectMissing(t *testing.T, missing localStackMissingObject) {
	t.Helper()
	assertMissingLocalStackGet(t, missing)
	assertMissingLocalStackHead(t, missing)
	assertMissingLocalStackExists(t, missing)
}

// assertMissingLocalStackGet verifies the error returned by GetObject.
func assertMissingLocalStackGet(t *testing.T, missing localStackMissingObject) {
	t.Helper()

	_, err := sharedStorage.GetObject(t.Context(), storage.GetObjectInput{
		Bucket: missing.bucket, Key: missing.key,
	})
	require.ErrorIs(t, err, missing.getHeadErr)
}

// assertMissingLocalStackHead verifies the error returned by HeadObject.
func assertMissingLocalStackHead(t *testing.T, missing localStackMissingObject) {
	t.Helper()

	_, err := sharedStorage.HeadObject(t.Context(), storage.HeadObjectInput{
		Bucket: missing.bucket, Key: missing.key,
	})
	require.ErrorIs(t, err, missing.getHeadErr)
}

// assertMissingLocalStackExists distinguishes an absent key from an absent bucket.
func assertMissingLocalStackExists(t *testing.T, missing localStackMissingObject) {
	t.Helper()

	exists, err := sharedStorage.Exists(t.Context(), missing.bucket, missing.key)
	require.False(t, exists)

	if missing.existsErr != nil {
		require.ErrorIs(t, err, missing.existsErr)

		return
	}

	require.NoError(t, err)
}
