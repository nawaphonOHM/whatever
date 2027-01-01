// This is the text that must appear at the top of source files.

package client_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestConnect_Routing_SchemelessAWSEndpoint derives the AWS region without a scheme.
// The generated request still uses the normal virtual-host routing.
func TestConnect_Routing_SchemelessAWSEndpoint(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.Endpoint = "s3.ap-southeast-1.amazonaws.com"

	var got capturedRequest

	headWithConfig(t, cfg, &got)
	assert.Equal(t, "mybucket.s3.ap-southeast-1.amazonaws.com", got.Host)
	assert.Contains(t, got.Auth, "ap-southeast-1")
}

// TestConnect_Routing_SchemelessAWSBucketURL resolves a schemeless AWS bucket host.
func TestConnect_Routing_SchemelessAWSBucketURL(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.BucketURL = "mybucket.s3.eu-west-1.amazonaws.com"

	var got capturedRequest

	headWithConfig(t, cfg, &got)
	assert.Equal(t, "mybucket.s3.eu-west-1.amazonaws.com", got.Host)
	assert.Contains(t, got.Auth, "eu-west-1")
}

// TestConnect_Routing_SchemelessGCSPathBucketURL resolves a GCS path without a scheme.
func TestConnect_Routing_SchemelessGCSPathBucketURL(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.BucketURL = "storage.googleapis.com/mybucket"

	var got capturedRequest

	headWithConfig(t, cfg, &got)
	assert.Equal(t, "storage.googleapis.com", got.Host)
	assert.Equal(t, "/mybucket/k", got.Path)
}

// TestConnect_Routing_SchemelessGCSHostBucketURL converts a GCS host to path style.
// The bucket appears only once in the generated request path.
func TestConnect_Routing_SchemelessGCSHostBucketURL(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.BucketURL = "mybucket.storage.googleapis.com"

	var got capturedRequest

	headWithConfig(t, cfg, &got)
	assert.Equal(t, "storage.googleapis.com", got.Host)
	assert.Equal(t, "/mybucket/k", got.Path)
}

// TestConnect_Routing_SchemelessMinioBucketURL retains the custom host and bucket path.
func TestConnect_Routing_SchemelessMinioBucketURL(t *testing.T) {
	t.Parallel()

	cfg := testConfigWithKeys()

	cfg.BucketURL = "minio.internal.net/mybucket"

	var got capturedRequest

	headWithConfig(t, cfg, &got)
	assert.Equal(t, "minio.internal.net", got.Host)
	assert.Equal(t, "/mybucket/k", got.Path)
}
