// This is the text that must appear at the top of source files.

package client_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestConnect_Routing_VHostBucketURLWithPrefixAWS derives the region from the host.
// The object prefix in the bucket URL must not alter the endpoint host.
func TestConnect_Routing_VHostBucketURLWithPrefixAWS(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.BucketURL = "https://mybucket.s3.eu-west-1.amazonaws.com/folder/sub"

	var got capturedRequest

	headWithConfig(t, cfg, &got)
	assert.Equal(t, "mybucket.s3.eu-west-1.amazonaws.com", got.Host)
	assert.Contains(t, got.Auth, "eu-west-1")
}

// TestConnect_Routing_VHostBucketURLWithPrefixGCS converts the bucket to a path.
func TestConnect_Routing_VHostBucketURLWithPrefixGCS(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.BucketURL = "https://mybucket.storage.googleapis.com/folder/"

	var got capturedRequest

	headWithConfig(t, cfg, &got)
	assert.Equal(t, "storage.googleapis.com", got.Host)
	assert.Equal(t, "/mybucket/k", got.Path)
}

// TestConnect_Routing_CustomEndpointHostMatchesBucket retains a matching service host.
// A service name matching the bucket is not necessarily a bucket subdomain.
func TestConnect_Routing_CustomEndpointHostMatchesBucket(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.Bucket = "minio"
	cfg.Endpoint = "https://minio.default.svc.cluster.local:9000"

	var got capturedRequest

	headWithConfig(t, cfg, &got)
	assert.Equal(t, "minio.default.svc.cluster.local:9000", got.Host)
	assert.Equal(t, "/minio/k", got.Path)
}

// TestConnect_Routing_CustomEndpointProxyPathMatchesBucket retains the proxy path.
func TestConnect_Routing_CustomEndpointProxyPathMatchesBucket(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.Bucket = "data"
	cfg.Endpoint = "https://proxy.company.com/data/s3"

	var got capturedRequest

	headWithConfig(t, cfg, &got)
	assert.Equal(t, "proxy.company.com", got.Host)
	assert.Equal(t, "/data/s3/data/k", got.Path)
}

// TestConnect_Routing_AmbiguousHostAndPathBucket handles a bucket in both locations.
// The custom host and its existing proxy path remain intact.
func TestConnect_Routing_AmbiguousHostAndPathBucket(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.Bucket = "data"
	cfg.BucketURL = "https://data.company.com/data"

	var got capturedRequest

	headWithConfig(t, cfg, &got)
	assert.Equal(t, "data.company.com", got.Host)
	assert.Equal(t, "/data/k", got.Path)
}

// TestConnect_Routing_GCSEndpointWithBucketHost converts the GCS host to path style.
func TestConnect_Routing_GCSEndpointWithBucketHost(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.Bucket = "mybucket"
	cfg.Endpoint = "https://mybucket.storage.googleapis.com"

	var got capturedRequest

	headWithConfig(t, cfg, &got)
	assert.Equal(t, "storage.googleapis.com", got.Host)
	assert.Equal(t, "/mybucket/k", got.Path)
}

// TestConnect_Routing_AWSWebsiteBucketURL resolves the website host to the S3 API.
// Website endpoints are not used directly for signed object operations.
func TestConnect_Routing_AWSWebsiteBucketURL(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.BucketURL = "https://mybucket.s3-website-us-east-1.amazonaws.com"

	var got capturedRequest

	headWithConfig(t, cfg, &got)
	assert.Equal(t, "mybucket.s3.us-east-1.amazonaws.com", got.Host)
	assert.Contains(t, got.Auth, "us-east-1")
}

// TestConnect_Routing_CustomVHostMinioBucketURL uses path style for a custom host.
func TestConnect_Routing_CustomVHostMinioBucketURL(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.Bucket = "mybucket"
	cfg.BucketURL = "https://mybucket.minio.internal.net"

	var got capturedRequest

	headWithConfig(t, cfg, &got)
	assert.Equal(t, "minio.internal.net", got.Host)
	assert.Equal(t, "/mybucket/k", got.Path)
}
