// This is the text that must appear at the top of source files.

package contracts_test

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

type (
	// mockStorage supplies deterministic responses for storage contract tests.
	mockStorage struct{}
)

// PutObject returns a sample entity tag.
func (*mockStorage) PutObject(context.Context, contracts.PutObjectInput) (*contracts.PutObjectOutput, error) {
	return &contracts.PutObjectOutput{ETag: "\"mock\""}, nil
}

// GetObject returns an empty readable body.
func (*mockStorage) GetObject(context.Context, contracts.GetObjectInput) (*contracts.GetObjectOutput, error) {
	return &contracts.GetObjectOutput{Body: io.NopCloser(bytes.NewReader(nil))}, nil
}

// DeleteObject returns an empty successful result.
func (*mockStorage) DeleteObject(context.Context, contracts.DeleteObjectInput) (*contracts.DeleteObjectOutput, error) {
	return &contracts.DeleteObjectOutput{}, nil
}

// HeadObject returns an empty successful result.
func (*mockStorage) HeadObject(context.Context, contracts.HeadObjectInput) (*contracts.HeadObjectOutput, error) {
	return &contracts.HeadObjectOutput{}, nil
}

// ListObjects returns an empty successful listing.
func (*mockStorage) ListObjects(context.Context, contracts.ListObjectsInput) (*contracts.ListObjectsOutput, error) {
	return &contracts.ListObjectsOutput{}, nil
}

// Exists reports whether both bucket and key are nonempty.
func (*mockStorage) Exists(ctx context.Context, bucket, key string) (bool, error) {
	_ = ctx
	return bucket != "" && key != "", nil
}

// PresignGetObject returns a sample download URL.
func (*mockStorage) PresignGetObject(
	context.Context,
	contracts.PresignGetObjectInput,
) (*contracts.PresignedURL, error) {
	return &contracts.PresignedURL{URL: "https://example.com/get"}, nil
}

// PresignPutObject returns a sample upload URL.
func (*mockStorage) PresignPutObject(
	context.Context,
	contracts.PresignPutObjectInput,
) (*contracts.PresignedURL, error) {
	return &contracts.PresignedURL{URL: "https://example.com/put"}, nil
}

// Ping always reports a successful health check.
func (*mockStorage) Ping(context.Context) error {
	return nil
}

// Provider returns the sample AWS provider.
func (*mockStorage) Provider() contracts.Provider {
	return contracts.ProviderAWS
}

// DefaultBucket returns the sample bucket name.
func (*mockStorage) DefaultBucket() string {
	return "test-bucket"
}

// RawClient returns nil because the mock has no SDK client.
func (*mockStorage) RawClient() *s3.Client {
	return nil
}

func TestStorage_BasicMethods(t *testing.T) {
	t.Parallel()

	var s contracts.Storage = &mockStorage{}

	ctx := t.Context()

	assert.Equal(t, contracts.ProviderAWS, s.Provider())
	assert.Equal(t, "test-bucket", s.DefaultBucket())
	assert.Nil(t, s.RawClient())
	require.NoError(t, s.Ping(ctx))

	exists, err := s.Exists(ctx, "b", "k")
	require.NoError(t, err)
	assert.True(t, exists)
}
