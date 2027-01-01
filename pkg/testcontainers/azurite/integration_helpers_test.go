// This is the text that must appear at the top of source files.

//go:build testcontainers

package azurite_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/storage"
)

type (
	// The resource names identify the bucket and object used by a test.
	s3ResourceNames struct {
		bucket string
		key    string
	}
)

const (
	// The container timeout bounds startup and operations in integration tests.
	containerTimeout = 2 * time.Minute
)

// newAzuriteStorageClient creates the test bucket and a storage client for it.
func newAzuriteStorageClient(
	t *testing.T,
	ctx context.Context,
	endpoint string,
	names s3ResourceNames,
) (*storage.Client, func()) {
	// Create the bucket before connecting with the default probe enabled.
	t.Helper()

	cfg := newAzuriteStorageConfig(endpoint, names)
	httpClient := &http.Client{Timeout: s3GatewayRequestLimit}
	bootstrap := connectAzuriteStorageWithoutProbe(t, ctx, cfg, httpClient)
	_, err := bootstrap.RawClient().CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(names.bucket)})
	require.NoError(t, err)

	markBucketDeleted := registerS3BucketCleanup(t, ctx, bootstrap.RawClient(), names.bucket)

	return connectAzuriteStorage(t, ctx, cfg, httpClient), markBucketDeleted
}

// newAzuriteStorageConfig configures storage to use the S3 gateway.
func newAzuriteStorageConfig(endpoint string, names s3ResourceNames) *storage.Config {
	cfg := storage.DefaultConfig()

	cfg.Bucket = names.bucket
	cfg.Region = s3ProxyRegion
	cfg.AccessKeyID = s3ProxyIdentity
	cfg.SecretAccessKey = s3ProxyCredential
	cfg.Endpoint = endpoint
	cfg.UsePathStyle = true
	cfg.Insecure = true

	return cfg
}

// connectAzuriteStorage connects and probes the test bucket.
func connectAzuriteStorage(
	t *testing.T,
	ctx context.Context,
	cfg *storage.Config,
	httpClient *http.Client,
) *storage.Client {
	// The bucket already exists, so the default probe should succeed.
	t.Helper()

	client, err := storage.ConnectWithConfig(ctx, cfg, storage.WithHTTPClient(httpClient))
	require.NoError(t, err)

	return client
}

// connectAzuriteStorageWithoutProbe connects before the test bucket exists.
func connectAzuriteStorageWithoutProbe(
	t *testing.T,
	ctx context.Context,
	cfg *storage.Config,
	httpClient *http.Client,
) *storage.Client {
	// Bootstrap the client before creating the bucket.
	t.Helper()

	client, err := storage.ConnectWithConfig(
		ctx,
		cfg,
		storage.WithSkipProbe(true),
		storage.WithHTTPClient(httpClient),
	)
	require.NoError(t, err)

	return client
}

// newS3ResourceNames creates a distinct bucket and object name for a test.
func newS3ResourceNames() s3ResourceNames {
	return s3ResourceNames{
		bucket: fmt.Sprintf("azurite-s3-lifecycle-%d", time.Now().UnixNano()),
		key:    "lifecycle-test.txt",
	}
}
