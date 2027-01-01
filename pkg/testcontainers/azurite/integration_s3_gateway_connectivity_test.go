// This is the text that must appear at the top of source files.

//go:build testcontainers

package azurite_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/require"
)

// TestS3GatewayCreatesBucketInAzurite verifies authenticated gateway access.
func TestS3GatewayCreatesBucketInAzurite(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), containerTimeout)
	defer cancel()

	endpoint, client, _ := startS3GatewayFixture(t, ctx)
	require.NotEmpty(t, endpoint)

	bucket := fmt.Sprintf("azurite-s3-gateway-%d", time.Now().UnixNano())
	_, err := client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(bucket)})
	require.NoErrorf(t, err, "authenticated S3 bucket creation must reach Azurite through S3Proxy")
	registerS3BucketCleanup(t, ctx, client, bucket)
}

// TestS3GatewayRequestsFailWhenAzuriteIsUnavailable verifies backend failure propagation.
func TestS3GatewayRequestsFailWhenAzuriteIsUnavailable(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), containerTimeout)
	defer cancel()

	_, client, stopAzurite := startS3GatewayFixture(t, ctx)
	require.NoError(t, stopAzurite(ctx))

	bucket := fmt.Sprintf("azurite-s3-outage-%d", time.Now().UnixNano())

	// Retain cleanup if an unexpected success creates a bucket despite the outage.
	_, err := client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(bucket)})
	if err == nil {
		registerS3BucketCleanup(t, ctx, client, bucket)
	}

	require.Errorf(t, err, "S3Proxy must fail bucket creation when its Azurite backend is unavailable")
}

// registerS3BucketCleanup registers fallback deletion and returns a completion marker.
func registerS3BucketCleanup(t *testing.T, parent context.Context, client *s3.Client, bucket string) func() {
	t.Helper()

	bucketDeleted := false
	t.Cleanup(func() {
		if bucketDeleted {
			return
		}

		// Cleanup must still run after the test context is canceled.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), s3GatewayCleanupLimit)

		defer cancel()

		_, err := client.DeleteBucket(ctx, &s3.DeleteBucketInput{Bucket: aws.String(bucket)})
		if err != nil {
			t.Errorf("delete S3 gateway test bucket: %v", err)
		}
	})

	return func() {
		bucketDeleted = true
	}
}
