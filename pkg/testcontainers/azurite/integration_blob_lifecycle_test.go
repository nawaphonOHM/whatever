// This is the text that must appear at the top of source files.

//go:build testcontainers

package azurite_test

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/storage"
)

type (
	// The fixture holds the resources used by the object lifecycle test.
	s3LifecycleFixture struct {
		client *storage.Client
		names  s3ResourceNames
	}
)

// verify exercises object upload, download, and deletion followed by bucket deletion.
func (fx s3LifecycleFixture) verify(t *testing.T, ctx context.Context, markBucketDeleted func()) {
	t.Helper()

	want := []byte("Azurite S3 gateway integration test payload")
	fx.upload(t, ctx, want)
	fx.assertContents(t, ctx, want)
	fx.deleteObject(t, ctx)
	fx.deleteBucket(t, ctx, markBucketDeleted)
}

// upload writes the object and registers fallback cleanup.
func (fx s3LifecycleFixture) upload(t *testing.T, ctx context.Context, content []byte) {
	t.Helper()
	registerS3ObjectCleanup(t, ctx, fx.client, fx.names)

	_, err := fx.client.PutObject(ctx, storage.PutObjectInput{
		Bucket: fx.names.bucket,
		Key:    fx.names.key,
		Body:   bytes.NewReader(content),
	})
	require.NoError(t, err)
}

// assertContents downloads the object and checks its contents.
func (fx s3LifecycleFixture) assertContents(t *testing.T, ctx context.Context, want []byte) {
	t.Helper()

	download, err := fx.client.GetObject(ctx, storage.GetObjectInput{Bucket: fx.names.bucket, Key: fx.names.key})
	require.NoError(t, err)

	got, readErr := io.ReadAll(download.Body)
	closeErr := download.Body.Close()

	require.NoError(t, readErr)
	require.NoError(t, closeErr)
	require.Equal(t, want, got)
}

// deleteObject removes the object and verifies that it no longer exists.
func (fx s3LifecycleFixture) deleteObject(t *testing.T, ctx context.Context) {
	t.Helper()

	_, err := fx.client.DeleteObject(ctx, storage.DeleteObjectInput{Bucket: fx.names.bucket, Key: fx.names.key})
	require.NoError(t, err)

	exists, err := fx.client.Exists(ctx, fx.names.bucket, fx.names.key)
	require.NoError(t, err)
	require.False(t, exists)
}

// deleteBucket removes the bucket and verifies it is unavailable.
func (fx s3LifecycleFixture) deleteBucket(t *testing.T, ctx context.Context, markBucketDeleted func()) {
	t.Helper()

	_, err := fx.client.RawClient().DeleteBucket(ctx, &s3.DeleteBucketInput{Bucket: aws.String(fx.names.bucket)})
	require.NoError(t, err)
	markBucketDeleted()

	_, err = fx.client.RawClient().HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(fx.names.bucket)})
	require.Error(t, err)
}
