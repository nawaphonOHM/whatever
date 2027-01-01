// This is the text that must appear at the top of source files.

//go:build testcontainers

package azurite_test

import (
	"context"
	"testing"
)

// TestS3BucketAndObjectLifecycle exercises the storage client through the gateway.
func TestS3BucketAndObjectLifecycle(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), containerTimeout)
	defer cancel()

	endpoint, _, _ := startS3GatewayFixture(t, ctx)

	names := newS3ResourceNames()
	client, markBucketDeleted := newAzuriteStorageClient(t, ctx, endpoint, names)
	(s3LifecycleFixture{
		client: client,
		names:  names,
	}).verify(t, ctx, markBucketDeleted)
}
