// This is the text that must appear at the top of source files.

package client_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestConnect_Routing_BucketURL_ProxyPrefix retains the proxy path before the bucket.
// The final signed request also includes the requested object key.
func TestConnect_Routing_BucketURL_ProxyPrefix(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.BucketURL = "https://minio.internal.net/s3/mybucket"

	var got capturedRequest

	headWithConfig(t, cfg, &got)
	assert.Equal(t, "minio.internal.net", got.Host)
	assert.Equal(t, "/s3/mybucket/k", got.Path)
	assert.Contains(t, got.Auth, sigV4Algorithm)
}

// TestConnect_Routing_BucketURL_TrailingPrefix discards a GCS object prefix.
func TestConnect_Routing_BucketURL_TrailingPrefix(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.BucketURL = "https://storage.googleapis.com/mybucket/some/prefix"

	var got capturedRequest

	headWithConfig(t, cfg, &got)
	assert.Equal(t, "storage.googleapis.com", got.Host)
	assert.Equal(t, "/mybucket/k", got.Path)
	assert.Contains(t, got.Auth, sigV4Algorithm)
}

// TestConnect_Routing_BucketURL_HostMismatch rejects a conflicting bucket hostname.
func TestConnect_Routing_BucketURL_HostMismatch(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.Bucket = "mybucket"
	cfg.BucketURL = "https://other.storage.googleapis.com"

	err := connectRoutingError(t, cfg)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "does not match")
}

// TestConnect_Routing_BucketURL_PathMismatch rejects a conflicting bucket path.
// This is distinct from a bucket mismatch in a virtual-hosted URL.
func TestConnect_Routing_BucketURL_PathMismatch(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.Bucket = "mybucket"
	cfg.BucketURL = "https://storage.googleapis.com/other"

	err := connectRoutingError(t, cfg)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "does not match")
}
