//go:build testcontainers

// This is the text that must appear at the top of source files.

package storage_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/storage"
)

const (
	// listingMaxKeys exercises delimiter listings with a limited result count.
	listingMaxKeys = 3
)

func TestLocalStackListObjects(t *testing.T) {
	requireSharedLocalStack(t)

	ctx := t.Context()
	prefix := localStackObjectKey(t, "listing/")
	keys := localStackListingKeys(prefix)
	putLocalStackListingObjects(t, ctx, keys)
	assertLocalStackPrefixListing(t, ctx, prefix, keys)
	assertLocalStackNestedListing(t, ctx, prefix)
	assertLocalStackDelimitedListing(t, ctx, prefix)
}

// localStackListingKeys includes both root and nested objects under the test prefix.
func localStackListingKeys(prefix string) []string {
	return []string{prefix + "root-a.txt", prefix + "root-b.txt", prefix + "nested/a.txt", prefix + "nested/b.txt"}
}

// putLocalStackListingObjects uploads and registers cleanup for each listing fixture.
func putLocalStackListingObjects(t *testing.T, ctx context.Context, keys []string) {
	t.Helper()

	for _, key := range keys {
		_, err := sharedStorage.PutObject(ctx, storage.PutObjectInput{
			Key: key, Body: strings.NewReader("listing payload"),
		})
		require.NoError(t, err)
		cleanupLocalStackObject(t, key)
	}
}

// assertLocalStackPrefixListing verifies every object under the test prefix.
func assertLocalStackPrefixListing(t *testing.T, ctx context.Context, prefix string, keys []string) {
	t.Helper()

	listed, err := sharedStorage.ListObjects(ctx, storage.ListObjectsInput{Prefix: prefix})
	require.NoError(t, err)
	require.Len(t, listed.Objects, len(keys))

	listedKeys := make(map[string]struct{}, len(listed.Objects))
	for i := range listed.Objects {
		listedKeys[listed.Objects[i].Key] = struct{}{}
	}

	for _, key := range keys {
		require.Contains(t, listedKeys, key)
	}
}

// assertLocalStackNestedListing verifies the nested prefix without a delimiter.
func assertLocalStackNestedListing(t *testing.T, ctx context.Context, prefix string) {
	t.Helper()

	nested, err := sharedStorage.ListObjects(ctx, storage.ListObjectsInput{Prefix: prefix + "nested/"})
	require.NoError(t, err)
	require.Len(t, nested.Objects, 2)
	require.Empty(t, nested.Prefixes)
}

// assertLocalStackDelimitedListing checks common prefixes and the result limit.
func assertLocalStackDelimitedListing(t *testing.T, ctx context.Context, prefix string) {
	t.Helper()

	delimited, err := sharedStorage.ListObjects(ctx, storage.ListObjectsInput{
		Prefix: prefix, Delimiter: "/", MaxKeys: listingMaxKeys,
	})
	require.NoError(t, err)
	require.Equal(t, listingMaxKeys, len(delimited.Objects)+len(delimited.Prefixes))
	require.Contains(t, delimited.Prefixes, prefix+"nested/")
}
